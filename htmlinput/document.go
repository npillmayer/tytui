// Package htmlinput loads a styled HTML DOM and extracts paragraph-like subtrees.
// Extraction resolves a CSS subset and retains transformed byte provenance.
package htmlinput

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/andybalholm/cascadia"
	dcss "github.com/aymerick/douceur/css"
	"github.com/aymerick/douceur/parser"
	typestyle "github.com/npillmayer/typography/style"
	"github.com/npillmayer/uax/bidi"
	dom "github.com/npillmayer/w3c-dom"
	"github.com/npillmayer/w3c-dom/style"
	domcss "github.com/npillmayer/w3c-dom/style/css"
	"github.com/npillmayer/w3c-dom/style/cssom"
	"github.com/npillmayer/w3c-dom/style/cssom/douceuradapter"
	domdisplay "github.com/npillmayer/w3c-dom/style/display"
	"github.com/npillmayer/w3c-dom/styledtree"
	"golang.org/x/net/html"
)

// Node identifies a DOM node in document preorder. IDs are document-local.
// Path counts all siblings, including text nodes, and is a locator, not XPath.
// Treat a published Document and its nodes as read-only.
type Node struct {
	ID, Parent, Depth int
	Path, Name, Text  string
	Type              html.NodeType
	Attributes        []html.Attribute
	Children          []int
	styled            *styledtree.StyNode
}

type Document struct {
	OriginalHTML string
	Name, ID     string // ID is the SHA-256 of the original HTML bytes.
	Nodes        []Node
	Warnings     []string
}

// Span maps extracted UTF-8 bytes to decoded bytes in one DOM text node.
// These are not offsets into the original HTML (entities and tags change them).
type Span struct {
	Start, End         uint64
	NodeID             int
	NodePath           string
	NodeStart, NodeEnd uint64
	Kind               string // Empty: identity; collapsed: many-to-one; omitted: zero output bytes.
}

// Extraction is detached provenance suitable for retaining with a frozen result.
type Extraction struct {
	OriginalHTML             string
	DocumentName, DocumentID string
	SelectedID               int
	SelectedPath             string
	Text                     string
	Spans                    []Span
	Styles                   []typestyle.Span
	Direction                bidi.Direction
	Isolates                 []Isolate
}

func (e *Extraction) Clone() *Extraction {
	if e == nil {
		return nil
	}
	copy := *e
	copy.Spans = append([]Span(nil), e.Spans...)
	copy.Styles = append([]typestyle.Span(nil), e.Styles...)
	copy.Isolates = append([]Isolate(nil), e.Isolates...)
	return &copy
}

// LoadFile loads only this local file; linked stylesheets and resources are not fetched.
func LoadFile(path string) (*Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("HTML input must be a regular file")
	}
	return Parse(path, f)
}

func Parse(name string, r io.Reader) (*Document, error) {
	return ParseWithCSS(name, r, "")
}

// ParseWithCSS registers additional author CSS after embedded stylesheets.
// Linked stylesheets are still not fetched.
func ParseWithCSS(name string, r io.Reader, additionalCSS string) (*Document, error) {
	if r == nil {
		return nil, fmt.Errorf("HTML reader is nil")
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("HTML must be UTF-8")
	}
	h, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	doc := &Document{OriginalHTML: string(data), Name: name, ID: fmt.Sprintf("%x", sha256.Sum256(data))}
	defaults := style.InitializeDefaultPropertyValues(nil)
	css := cssom.NewCSSOM(nil)
	validate := func(declarations []*dcss.Declaration) error {
		for _, decl := range declarations {
			// Checked DOM values must fail before the permissive cascade drops
			// an invalid declaration and substitutes an initial/inherited value.
			// Inspect the original value tokens: douceur may leave !important
			// followed by a comment in Value. Display intentionally retains
			// the application's tested permissive CSS fallback behavior.
			_, diagnostics := cssom.InspectInlineStyle(decl.Property + ":" + decl.Value)
			for _, diagnostic := range diagnostics {
				if errors.Is(diagnostic.Err, style.ErrInvalidValue) {
					return diagnostic
				}
			}
			properties, err := style.SplitCompoundProperty(decl.Property, style.Property(decl.Value))
			if err != nil {
				properties = []style.KeyValue{{Key: decl.Property, Value: style.Property(decl.Value)}}
			}
			for _, p := range properties {
				if _, ok := defaults.Property(p.Key); !ok {
					return fmt.Errorf("CSS property %q is not supported by the DOM inspection subset", p.Key)
				}
			}
		}
		return nil
	}
	// Extract through the upstream error-returning API; never style partial results.
	extracted, err := douceuradapter.ExtractStyleElementsWithError(h)
	if err != nil {
		return nil, fmt.Errorf("embedded CSS: %w", err)
	}
	if additionalCSS != "" {
		sheet, err := parser.Parse(additionalCSS)
		if err != nil {
			return nil, fmt.Errorf("additional CSS: %w", err)
		}
		extracted = append(extracted, douceuradapter.Wrap(sheet))
	}
	for _, sheet := range extracted {
		for _, adapted := range sheet.Rules() {
			rule := adapted.(douceuradapter.Rule)
			if rule.Kind != dcss.QualifiedRule {
				return nil, fmt.Errorf("CSS at-rules are not supported by the DOM inspection subset")
			}
			if _, err := cascadia.Compile(rule.Prelude); err != nil {
				return nil, fmt.Errorf("CSS selector: %w", err)
			}
			if err := validate(rule.Declarations); err != nil {
				return nil, err
			}
		}
		if err := css.AddStylesForScope(nil, sheet, cssom.Author); err != nil {
			return nil, err
		}
	}
	// Retain inline validation and linked-resource warnings as application policy.
	var sheets func(*html.Node) error
	sheets = func(n *html.Node) error {
		for _, a := range n.Attr {
			if a.Key == "style" {
				// Douceur needs a delimiter to retain the final declaration value.
				// A block end handles both an omitted and an existing semicolon,
				// including empty lists and trailing comments. Style the original
				// attribute below; these braces are only for subset validation.
				declarations, err := parser.ParseDeclarations("{\n" + a.Val + "\n}")
				if err != nil {
					return fmt.Errorf("inline CSS: %w", err)
				}
				if err = validate(declarations); err != nil {
					return err
				}
			}
		}
		if n.Type == html.ElementNode && n.Data == "link" {
			doc.Warnings = append(doc.Warnings, "Linked resources are not loaded")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := sheets(c); err != nil {
				return err
			}
		}
		return nil
	}
	if err = sheets(h); err != nil {
		return nil, err
	}
	root, err := css.Style(h)
	if err != nil {
		return nil, fmt.Errorf("style DOM: %w", err)
	}
	wrapper, err := dom.NodeFromTreeNode(root)
	if err != nil {
		return nil, err
	}
	// Include text nodes in locators; Children() intentionally returns only elements.
	var visit func(*dom.W3CNode, int, int, string)
	visit = func(n *dom.W3CNode, parent, depth int, path string) {
		hn := n.HTMLNode()
		id := len(doc.Nodes)
		doc.Nodes = append(doc.Nodes, Node{ID: id, Parent: parent, Depth: depth, Path: path, Name: n.NodeName(), Text: n.NodeValue(), Type: hn.Type, Attributes: append([]html.Attribute(nil), hn.Attr...), styled: n.StyNode})
		if parent >= 0 {
			doc.Nodes[parent].Children = append(doc.Nodes[parent].Children, id)
		}
		i := 0
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			i++
			visit(c.(*dom.W3CNode), id, depth+1, fmt.Sprintf("%s/%s[%d]", path, c.NodeName(), i))
		}
	}
	visit(wrapper, -1, 0, "/#document")
	return doc, nil
}

// Property inspects upstream inheritance/default resolution, not computed layout.
func (d *Document) Property(id int, key string) (string, error) {
	if id < 0 || id >= len(d.Nodes) {
		return "", fmt.Errorf("unknown DOM node %d", id)
	}
	sn := d.Nodes[id].styled
	if sn.HTMLNode().Type == html.TextNode && sn.Parent() != nil {
		sn = sn.Parent().Payload
	}
	value, err := domcss.GetProperty(sn, key)
	if err != nil {
		return "", err
	}
	if value == style.NullStyle {
		return "", fmt.Errorf("no library value for %s", key)
	}
	return string(value), nil
}

// Display returns w3c-dom's normalized, cascade-resolved display for an element.
// It does not impose a layout profile or borrow a parent's value for text nodes.
// Property(id, "display") remains available for inspecting the original spelling.
// Upstream errors retain their identity and include the DOM locator.
func (d *Document) Display(id int) (domdisplay.Value, error) {
	if d == nil || id < 0 || id >= len(d.Nodes) {
		return domdisplay.Value{}, fmt.Errorf("unknown DOM node %d", id)
	}
	n := d.Nodes[id]
	if n.Type != html.ElementNode {
		return domdisplay.Value{}, fmt.Errorf("%s: display requires an element node", n.Path)
	}
	v, err := domcss.GetDisplay(n.styled)
	if err != nil {
		return domdisplay.Value{}, fmt.Errorf("%s: %w", n.Path, err)
	}
	return v, nil
}

var inlineTags = strings.Fields("a abbr b bdi cite code del dfn em i ins kbd mark q s samp small span strong sub sup time u var")
var rootTags = strings.Fields("p div li dt dd h1 h2 h3 h4 h5 h6 blockquote figcaption pre")

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func (d *Document) checkVisibility(id int) error {
	n := d.Nodes[id]
	if n.Type != html.ElementNode {
		return nil
	}
	for _, a := range n.Attributes {
		if a.Key == "hidden" {
			return fmt.Errorf("%s: hidden content is not supported", n.Path)
		}
	}
	display, err := d.Display(id)
	if err != nil {
		return err
	}
	visibility, _ := d.Property(id, "visibility")
	if display.Kind() == domdisplay.None || visibility == "hidden" || visibility == "collapse" {
		return fmt.Errorf("%s: hidden content is not supported", n.Path)
	}
	return nil
}

// Preview returns a bounded, whitespace-preserving descendant-text preview.
func (d *Document) Preview(id, limit int) string {
	var runes []rune
	var walk func(int)
	walk = func(i int) {
		for _, r := range d.Nodes[i].Text {
			if len(runes) > limit {
				return
			}
			runes = append(runes, r)
		}
		for _, c := range d.Nodes[i].Children {
			if len(runes) > limit {
				return
			}
			walk(c)
		}
	}
	walk(id)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return string(runes)
}
