# Styled paragraph extraction (step 5)

Later steps add real fonts and colored glyph proofs; see
[Multilingual proofs](MULTILINGUAL_PROOFS.md) for current rendering and fallback policies.

`Document.Extract` resolves inherited style values and processes whitespace before
constructing explicit half-open UTF-8 byte spans. `Extraction.StyledText` applies
these spans using assigned `Text.Style` results. The cords builder now preserves
length and styles (see TODO.md); extraction retains its explicit-span approach.
Styles are immutable values;
result snapshots clone source, style, and isolate slices.

Supported properties are family, size, weight, slant, color, language (HTML lang),
direction, white-space, and normal/isolate unicode-bidi. Relative sizes resolve
against each element's parent; rem uses the HTML root. CSS px is 0.75 big points,
CSS pt is one big point. Supported size units are px, pt, pc, in, mm, cm, q, em, rem, and percent,
plus standard size keywords. Initial medium is 16px. CSS inherit, initial, and
unset are supported. Basic bold/italic tags supply defaults. Invalid or
unsupported values on the selected subtree or its ancestors return errors.

The synthetic resolver uses size, language (with inferred script), and spacing.
With the synthetic backend, family, weight, slant, and color remain metadata.
OpenType font mappings are implemented; see OPENTYPE_INTEGRATION.md. The real-font
path itemizes Latin/Hebrew text and applies ordered explicit fallback. Glyph SVG
proofs render supported colors; synthetic output remains structural.
The explorer and result pane expose resolved spans and logical bidi runs.

## Whitespace and provenance

- Only normal is supported. Whitespace runs collapse to one space across
  text-node boundaries, and paragraph edges are trimmed.
- CRLF, CR, LF, tabs, form feeds, vertical tabs, NEL (U+0085), and Unicode line
  and paragraph separators (U+2028/U+2029) participate in this collapse. Blank
  lines do not create paragraphs or force line breaks. This is an explicit
  application policy, not a claim of browser-exact CSS whitespace processing.
- pre, pre-line, pre-wrap, break-spaces, and nowrap are rejected, including
  inherited modes and empty selected elements. They are never silently
  reinterpreted as normal.
- NBSP is never collapsed. HTML parsing decodes entities and normalizes literal
  CR/LF before extraction; no Unicode normalization is applied.

One selected DOM subtree or one plain-text pipeline invocation defines a
paragraph. Nested block elements and br/hr remain unsupported; a future forced
line break needs an explicit representation distinct from source newlines.
Whitespace normalization happens before styled spans, bidi construction,
font itemization, and shaping, with the same policy for both backends and breakers.

Source records have identity (empty Kind), collapsed, or omitted kinds. Several
nodes can contribute to the same collapsed output space. Omitted records retain
source byte intervals with zero output length. The first contributing whitespace
unit supplies the collapsed space's style. Style spans cover processed text;
DOM offsets still address decoded text nodes, never original HTML file offsets.

Plain input retains its original bytes in `Result.Input.Text`; the editor is not
rewritten. `Result.ParagraphText` and `Result.Text` hold the processed paragraph.
`Result.TextSpans` maps processed byte intervals to original input byte intervals,
including omitted edge whitespace. HTML uses its existing `Source.Spans` instead;
it is validated as already normalized, never normalized again over existing spans.
Frozen byte ranges, glyph scalar clusters, bidi runs, and font bindings refer to
the processed paragraph. The result pane shows that paragraph and its provenance.

Replaced content and hidden content remain unsupported. Khipu determines final
line-edge glue behavior; this subset does not implement preserved spaces,
tab stops, or blank-line layout. Encoding failures remain visible.

## Bidi and cascade boundaries

Base direction comes from inherited direction or HTML dir. dir=auto uses a first
strong character scan that excludes descendant dir=ltr/rtl/auto and bdi
subtrees. Ordinary descendants remain eligible; if none supplies a strong
character, the inherited direction is retained. Inline dir and bdi/unicode-bidi:isolate create zero-byte
LRI/RLI/PDI markup; source byte coordinates do not shift. Nested isolates with
distinct boundaries work; coincident nested opens/closes exceed the UAX callback
capacity and return errors. Overrides and embeddings are unsupported.

Embedded and inline declarations still use the sibling CSSOM. !important and
repeated properties within a declaration block are accepted and resolved upstream,
including inline/stylesheet precedence and shorthand/longhand conflicts. The sibling CSSOM now compares parsed
specificity tuples, then source order on ties; selector lists use only matching
branches. This fixes issue 5 in TODO.md without extending the supported selector
syntax or establishing full browser CSS conformance. Linked sheets and at-rules
remain unsupported. Raw property inspection and resolved extraction styles are shown
separately because relative values differ from computed values.

## Required upstream changes and validation

The sibling cords fix in styled/run_ops.go guards merges at text boundaries;
style_boundaries_test.go covers consecutive multibyte spans, whole-text styling,
and persistence. This fixes a panic reproduced by the paragraph fixture.
Cords now accepts valid empty style ranges as no-ops, preserving existing runs
without allocating new ones; empty_span_test.go covers the contract. This adapter
continues to emit only nonempty style spans.

In w3c-dom, CSSOM now skips a duplicate winning property without stopping all
remaining properties, and inline declarations take priority over stylesheet
selectors. cascade_selection_test.go covers these cases. The step 4 local-group
fix and local_declaration_test.go are also required. No dependency versions were
changed; local replacements use these sibling working trees.

Open `testdata/html/styles.html` in the F4 explorer for nested, RTL, and multiline-source
examples.

htmlinput/styles_test.go covers inheritance, relative units, whitespace,
multibyte maps, explicit spans, and bidi metadata. pipeline/styles_test.go checks
both breakers, frozen sizes, mixed bidi runs, collapsed newlines, empty extracted
paragraphs, and detached snapshots. Existing workbench tests cover selection,
text-edit detachment, and frozen history.
`paragraphtext/normalize_test.go` and `pipeline/newlines_test.go` cover CR/LF,
blank lines, multibyte offsets, NBSP, omitted whitespace, and frozen source text
under both breakers with synthetic and OpenType fonts.

Source text-style resolution now belongs to `w3c-dom/style/textstyle`
(DOM-CONT-01 / TY-CONT-01). `htmlinput.ResolvedStyles` keeps its public map of
`typography/style.Style`, selecting nodes and mapping detached DOM snapshots to
typography values. It explicitly converts scaled big points and direction enums.
Relative/root sizes, weights, checked foreground/currentcolor, CSS-wide keywords,
HTML lang/dir/bdi and emphasis defaults all use the shared resolver. Its structured
source errors retain their causes and gain the existing HTML node path here.
Line-height and hyphens are retained by the shared service but stay outside the
compatibility typography struct; document layout still imposes its own policies.

Absolute font-size magnitudes are parsed by w3c-dom's `dimen.ParseAbsolute`,
including checked fractional scaling. Tytui converts its scaled-big-point result
to khipu DU and enforces positive finite font sizes. Relative em/rem/percent,
keywords, parent/root computation, and inherited computed sizes now belong to
the shared DOM resolver.
Non-CSS bp/sp, unitless sizes, and unsupported relative units remain rejected.
Display decisions use `htmlinput.Document.Display`, delegating to w3c-dom's
`css.GetDisplay` for normalized values, HTML defaults and inherit/initial/unset.
Equivalent legacy/multi-keyword spellings are accepted. Descendant paragraph
content remains ordinary inline flow or contents; block/flow-root/atomic modes
remain excluded. The supported paragraph/inline tag allowlists are independent
eligibility constraints. Visibility checks propagate display resolution errors
with their DOM locator, including unsupported cascade rollback. Raw resolved
property spelling remains available through `Document.Property` for inspection.

Checked box/paint declaration values are inspected before cascade reduction,
including losing and nonmatching declarations. Invalid values now fail Parse
instead of silently becoming a default before Build can reject them. The DOM's
black initial foreground and automatic minimum-size defaults are reflected in
inspection and document policy. Display keeps its tested permissive fallback.
