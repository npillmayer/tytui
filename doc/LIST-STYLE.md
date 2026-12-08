# Connecting DOM list styles to box layout

Findings from the sibling-module inspection on 2026-12-07, after completion of
BOX-LIST-00 through BOX-LIST-05. PRs 1–3 are implemented: `pagelayout/content`
admits markerless items and inside/outside disc/circle/square markers, exercised
by the tytui PDF demo. The [PR 3 contract](#third-pr-inside-geometric-markers)
and implementation record below describe the generated leading-box path.
The [hardening review](#hardening-review-and-remaining-integration-gaps) records
the original defects and the fractional box-width issues addressed by the
[follow-up hardening](#follow-up-hardening-implementation).
The [core algorithm contract](../../css-box-layout/doc/CSS-Algo-Overview.md#unordered-list-contract)
and [typed API](../../css-box-layout/doc/Pass-Signatures.md#list-contract-signatures)
remain authoritative for CSS geometry and consumption.

Inside integration adds capabilities in khipu and typography, with source, request
and paint adaptation in pagelayout. No w3c-dom, css-box-layout or docrender
production changes were needed for this slice.

The older experimental bridge is `tytui/documentlayout`. Its
[display projection](../documentlayout/display.go) currently rejects list-item
display, and its [paragraph extractor](../documentlayout/extract.go) does not
handle generated marker leaves. The [PDF demo](../demo/pdf.go) now uses
`pagelayout/content`, whose [content profile](../../pagelayout/content/profile.go)
now admits static block-flow items with inside/outside geometric markers or `none`.
Use the latter as the reusable integration owner; adapt
the older experiment only when useful for verification. Keep w3c-dom and
css-box-layout independent; the adapter translates their contracts.

| Responsibility | Owner (inside and outside paths implemented) |
| --- | --- |
| CSS syntax, cascade, inheritance and HTML defaults | `w3c-dom` (already implemented) |
| Typed DOM projection, generated/source correspondence and result retention | `pagelayout/content` |
| Geometric marker sizing/paint from resolved source size/color; retained occurrence records | `pagelayout/content` (no font service required) |
| Adapt first-line minima and anchors between CSS core and paragraph assembly | `pagelayout/preparation/typography` |
| First-line minima and baseline-aligned generated inline material | `typography/glyphing/paragraph`, with lower-level breaking support in `khipu` where needed |
| Marker identity, normalization, box placement and structural consumption | `css-box-layout` (already implemented for its bounded profile) |
| Selected-marker traversal and output drawing | Existing `pagelayout/paint` and `docrender` adapters |
| Runnable examples, inspection and integration evidence | `tytui` |

## Marker production: geometric policy

Generated content need not be text. For the first visible-marker implementation,
use geometric drawings for the three supported symbols:

| Resolved type | Retained drawing |
| --- | --- |
| `disc` | Filled circle |
| `circle` | Circle outline |
| `square` | Filled square |
| `none` | No marker occurrence or drawing |

This policy is implemented for inside and outside markers. It requires no bullet coverage
or fallback font: the source item's font size determines dimensions and baseline
placement, while its resolved color stays separate from typesetter styles.
Shaping the corresponding characters would also be valid and could match a
typeface's design more closely, but would introduce font selection, coverage and
fallback decisions for these basic symbols.

CSS allows this choice. [CSS Counter Styles §6.3](https://www.w3.org/TR/css-counter-styles-3/#simple-symbolic)
defines corresponding characters for disc/circle/square while permitting a
browser-generated image or browser-selected font. Chromium paints these symbols
as [ellipses and rectangles](https://raw.githubusercontent.com/chromium/chromium/main/third_party/blink/renderer/core/paint/text_fragment_painter.cc)
and derives their dimensions and vertical placement from
[font metrics](https://raw.githubusercontent.com/chromium/chromium/main/third_party/blink/renderer/core/layout/list/list_marker.cc).
These are browser implementation choices, not a mandated pixel formula.
Text markers such as numbers or custom strings instead use font-based text;
[CSS `::marker`](https://drafts.csswg.org/css-lists-3/#marker-pseudo) permits separate
font and color styling. Custom marker content and pseudo-element styling remain
outside our initial profile.

Resolve the representation before line layout:

1. Marker preparation resolves the source item and creates metrics plus immutable
   drawing data. Freeze the shape, its local geometry/stroke and resolved color;
   keep paint outside typesetter styles. Cache only within the invocation.
2. The marker service supplies width, height, baseline and gap to CSS core. The
   paragraph backend uses the supplied minima or inline advance; it does not
   select a bullet font or draw the marker.
3. Retain the drawing alongside the accepted marker identity and placement.
   The renderer paints it once, without font lookup, shaping, metric queries or
   choosing a new size during export.

The [PR 2 contract](#second-pr-outside-geometric-markers) below specifies the initial
size, vertical offset, circle stroke thickness and following gap formulas.
Distinguish the metric box
from the ink shape within it; the ink must not be mistaken for the line ascent
or advance. Use one preparation policy for SVG and PDF rather than separate
renderer defaults. No Chromium-specific rounding or browser pixel parity is
required. Future numbered/custom markers can retain shaped glyphs at this same
boundary without changing CSS core's metric-only contract.

## 1. Project resolved DOM styles

`w3c-dom` already supplies [list shorthand expansion](../../w3c-dom/style/list_shorthand.go),
[inheritance/default resolution](../../w3c-dom/style/css/cascade.go), normalized
list-item display, and [HTML marker defaults](../../w3c-dom/style/defaults.go).
The content adapter can use `css.GetDisplay` and `css.GetProperty`; the older
tytui path exposes these through `htmlinput.Document.Display` and `Property`.

| Resolved DOM value | Box-layout input |
| --- | --- |
| `display.IsListItem()` | `Display.ListItem` |
| `none`, `disc`, `circle`, `square` | `ComputedStyle.List.Type` |
| `inside`, `outside` | `ComputedStyle.List.Position` |
| `list-style-image: none` | Validate the supported image-free profile |
| Effective source font size | `ComputedStyle.FontSizePx` |

Populate `Style.List` only on actual list items, selected by resolved display.
A `<ul>` carries inherited list-style values upstream but remains an ordinary
block in layout. Conversely, an ordinary element with supported list-item
display can be an item. `list-style:none` preserves the item principal box and
its edges; it does not mean `display:none`.

Reject unsupported marker types explicitly with source context. Upstream syntax
acceptance is broader than the core profile: the default `decimal` on `<ol>`,
custom counter names and string markers do not become supported merely because
the DOM can represent them. Do not pass raw `list-style` strings through
`RenderNode.Styles`; core requires typed values.

## 2. Admit list elements and supply indentation

Extend the reusable content adapter's [element checks](../../pagelayout/content/project.go)
and [CSS profile](../../pagelayout/content/profile.go) for list containers and
items, retaining the static, non-replaced block-flow item restriction. Visible
markers initially use the CSS core's LTR outer-flow profile; RTL marker placement
is unsupported, independently of bidi text support within paragraphs.
The content adapter rejects visible markers on items whose resolved source
direction is RTL, including inherited CSS/HTML direction and `dir=auto`. The
located `profile.list-marker` diagnostic reports the item, effective direction
and `layout.ErrUnsupportedList`. Markerless RTL items and mixed-direction text
within an LTR item remain supported.

Conventional indentation and vertical spacing should come from the HTML/UA or
application stylesheet and pass through ordinary margins and padding. Core
marker placement does not invent a gutter or reduce paragraph width. Preserve
original DOM ancestry while resolving inherited values and nested-list defaults.

## 3. Implement and bind marker measurement

Implement `MarkerMeasurer` to supply width, height, baseline and gap using the
source item's resolved font size and the geometric policy below. The implemented
em-based policy needs no font selection or font-metric service: keep its small
helper in `pagelayout/content`, with paragraph adaptation in
`pagelayout/preparation/typography`. Keep drawing information
outside core, associated with the marker identity and the invocation's source/style snapshot.
Use the existing checked unit conversion at the CSS-pixel/typography boundary.

Bind the service through the content adapter's layout and intrinsic calls, and
through structural fitting when used. Forward the first-line/inside-marker
requests through its neutral backend contracts. Fixed-layout paths need the same
binding if admitted. Markerless items require no marker service.

## 4. Connect the paragraph engine

Both paths are implemented:

- **Outside:** honor `FirstLineMinimum`, including an empty target paragraph,
  and return `FirstLineAnchor`. The marker contributes no inline advance.
- **Inside:** recognize `BoxMarker` as generated material, include its
  indivisible width-plus-gap advance and baseline metrics in layout and
  intrinsic measurement, and return `MarkerPlacement`. Preserve the soft break
  after the marker, its retained gap and legal marker-only first lines.
- **Source ownership:** use `Marker.Source` for the item's typography. The
  generated leaf's zero NodeID is not an ordinary source node. Do not fabricate
  HTML text ranges or treat the marker as a CSS inline-block interior.
- **Fragmentation:** carry pending/consumed marker IDs and exact checkpoint state
  through the paragraph adapter. Marker-only progress may advance `Step` without
  consuming source bytes; resumed paragraphs must not emit the marker again.

The current typography interfaces expose
[bottom-margin-edge atomic alignment](../../typography/glyphing/paragraph/atomic.go)
and [paragraph/run line heights](../../typography/glyphing/paragraph/lineheight.go).
`LayoutRequest.FirstLine` now supplies the outside first-line constraint.
`Input.Leading` supplies source-fixed inside geometry. VLists, Fragments and
unboxed VItems expose copied `GeneratedPlacements`, separate from text and atomics.

## 5. Retain and paint marker output

Extend content results and the paint/export pipeline to preserve
`LayoutResult.Markers`, resolve each `RelativeTo` content origin, and draw retained
marker output exactly once. Qualify build-local marker IDs by their source tree.
Include markers in proof bounds, selected fragments and captured drawing output.
This does not introduce document replay or extend paragraph replay version 5.

Rendering should consume frozen geometry and drawing resources without new
measurement or shaping. Publish paragraph, marker and box results together only
after a successful invocation. Core geometry tests do not establish rendered
glyph appearance or browser pixel parity.

## 6. Integration tests and implementation order

Add end-to-end HTML tests for default and nested unordered lists, inherited
overrides, `list-style:none`, outside alignment, inside wrapping, empty items,
unsupported values and changed-width continuation. Verify that marker-only
progress creates no source-byte consumption and that export uses retained output.

The implementation order is:

1. **Implemented:** typed projection and element admission, with `list-style:none` controls.
2. **Implemented:** outside marker measurement, first-line support and a rendered PDF proof.
3. **Implemented:** [inside generated items, intrinsic agreement, continuation and retained painting](#third-pr-inside-geometric-markers).

The [public core examples](../../css-box-layout/layout/list_example_test.go) and
[acceptance fixtures](../../css-box-layout/layout/testdata/lists/README.md) provide deterministic
geometry and consumption controls for these integration tests.

The PR 1 and PR 2 sections retain their original delivery scopes and verification
records. PR 3 supersedes their temporary rejection of visible inside markers.

## First PR: admit markerless unordered lists through the content adapter

Title: **content: project unordered-list styles and support markerless items**.
Primary repository: `pagelayout`. Status: implemented on 2026-12-07 in the local
checkouts; no commit or hosted PR created. The following records the PR 1 scope;
its visible-marker rejection is superseded by PR 2 for outside markers.

This delivers a complete, deliberately small path from HTML through layout for lists
whose effective marker type is `none`. This establishes CSS/source ownership
before introducing marker measurement, new paragraph capabilities or painting.
Default bulleted lists continue to fail explicitly until the next PR supplies
outside markers; they must never silently become markerless.

Example admitted by this PR (the rule applies to nested lists too):

```html
<style>
  ul { list-style: none; padding-left: 24px; }
  li { margin-bottom: 4px; }
</style>
<ul>
  <li>First item</li>
  <li>Second item<ul><li>Nested item</li></ul></li>
</ul>
```

Scope:

- Admit `<ul>` and `<li>`, and supported ordinary elements with resolved
  `display:list-item`. Require static, non-replaced block-flow items; keep inline
  and flow-root items outside the profile. Do not add ordered-list semantics.
- Admit `list-style` and its longhands through w3c-dom's declaration validation
  and expansion. Limit the vocabulary to none/disc/circle/square, inside/outside
  and image:none. Preserve existing authored-declaration audits and diagnostics;
  do not implement a second parser or cascade.
- Read effective longhands in the original styled tree. Populate explicit typed
  `ComputedStyle.List` only for actual items, including `none` with either
  position. A `<ul>` remains an ordinary block; a `<li>` styled as an ordinary
  block has no item role. Preserve effective font size and ordinary box edges.
- Gate visible effective marker types on material list items before publishing
  the content document. Report the source item and unsupported value. Valid
  inherited declarations on containers do not themselves create markers;
  suppressed subtrees keep the existing suppression behavior.
- Carry markerless item styles through normalization and copied inspection
  values without adding marker payloads, generated bytes or backend services.
  List indentation comes from the example stylesheet, not hard-coded layout.

Acceptance tests belong primarily in `pagelayout/content`:

| Case | Required evidence |
| --- | --- |
| Inline and stylesheet `list-style:none`, including nested `<ul>` | Successful load, preparation and layout; inherited values and original source ancestry retained |
| Equivalent ordinary blocks | Equal principal geometry and intrinsic widths, with the same authored margins/padding; zero marker occurrences |
| Empty item, inside/none and outside/none | Existing empty-block and margin behavior; no forced marker line or marker service |
| `<li style="display:block">` and `<div style="display:list-item;list-style:none">` | Item role follows resolved display, not tag name |
| Shorthand/longhand overrides, `!important`, initial/inherit/unset | Effective values follow w3c-dom; initial or nested defaults that restore a visible marker fail explicitly |
| Default disc, explicit circle/square, unsupported marker values or item displays | Located errors; no partial document and no silent substitution |
| Repeated execution, inspection mutation and closed preparation session | Detached source/style/paint and frozen output remain valid |

Use the existing deterministic backend for geometry controls and a focused real
typography integration for the admitted HTML. An equivalent tytui PDF-demo
fixture may exercise the library path; it should add no list algorithm or
parallel implementation. Existing source-byte and paint evidence must remain
unchanged by markerless list admission.

Implementation and evidence:

- [List projection](../../pagelayout/content/list.go) delegates shorthand, escape,
  inheritance and default handling to w3c-dom. Effective visible markers fail
  with `profile.list-marker`, the source item's path/value and
  `layout.ErrUnsupportedList`; authored unsupported declarations are still audited
  even when losing, nonmatching or suppressed.
- [Content regressions](../../pagelayout/content/list_test.go) cover cascade,
  role changes, routed source ancestry, nested defaults, empty items, signed
  margins, intrinsic/layout equivalence to ordinary blocks, source/paint retention
  and independent inspection copies. The typed list pointer is copied at
  projection, partition and public inspection boundaries.
- [Real-font regressions](../../pagelayout/preparation/typography/list_test.go)
  compare complete glyph proofs, geometry and intrinsic widths with ordinary
  blocks. Failed/repeated trials and session closure preserve retained output;
  layout/export performs no additional shaping or coverage work.
- [Demo fixture](../demo/testdata/markerless-list.html) and
  [integration test](../demo/lists_test.go) produce the same PDF bytes as equivalent
  ordinary blocks. Default/visible markers fail before any PDF bytes publish.
  See the [demo run instructions](../demo/README.md).
- Existing calls now use CSS core's current `StructuralFitOptions` and explicit
  marker argument to intrinsic measurement. Marker services remain unbound.
  Tytui wires the sibling `arithm` dependency and the current selected `schuko`
  version; no w3c-dom, css-box-layout, khipu, typography or renderer API changed.

Verification on 2026-12-07: full pagelayout `go test ./... -count=1` and
`go test -race ./... -count=1` pass, as do `go build ./...` and `go vet ./...`.
The stale template validation-stage expectation is resolved: the regression now
expects `--size:12px` to fail at stage `profile`, with additional custom-property
cases for inline, losing and nonmatching declarations. See the
[template validation boundary](../../pagelayout/doc/TEMPLATE-LOADING.md#supported-html-and-css-profile).
The tytui demo normal/race tests, build and vet passed during PR 1 verification.
The older `tytui/documentlayout` path is unchanged and was not part of this
verification gate.

The following PR supplies outside geometric markers, including their numeric
preparation policy, first-line minimum support and retained output. Inside
markers follow once generated-material and continuation semantics are covered.
Neither milestone requires a new page-selection policy or legacy compatibility
wiring.

## Second PR: outside geometric markers

Title: **content: lay out and retain outside geometric list markers**.
Status: implemented on 2026-12-07 in the local checkouts; no commit or hosted PR
created. The contract and acceptance scope below describe the implemented path.
This is one integration milestone with owning-module changes in `typography`,
`pagelayout` and `docrender`, plus tytui evidence. It does not open a hosted PR.

Deliver default and nested unordered lists with outside `disc`, `circle` and
`square` markers, through both whole-tree layout and the existing fitted-page
PDF path. Keep `none` working in either position. Visible `inside`, ordered/custom
markers, images, `::marker` styling, RTL outer layout and positioned items stay
explicitly unsupported. Paragraph bidi remains independent of marker placement.
Use the existing static block-flow profile, FirstFit and normal CSS line height;
no new pagination/search policy or legacy compatibility path is part of this PR.

### Initial sizing and paint policy

Use the **source item's** effective font size `F` in CSS pixels and resolved
`color`. Neither the first text span nor an anonymous paragraph owner supplies
these values. Font family and glyph coverage do not select a bullet. The
following experimental constants are retained independently of output format:

| Quantity | Implemented value |
| --- | --- |
| Ink diameter / square side `D` | `0.35 × F` |
| Following gap `G`, measured to the item's left border edge | `0.50 × F` |
| Marker metric box `(W, H, B)`; `B` is baseline from top | `(D, 0.50 × F, 0.50 × F)` |
| Ink center in marker-local coordinates | `(D / 2, B − 0.25 × F)` |
| Circle stroke thickness `S` | `0.06 × F` |
| Disc / square paint | Filled with the item's resolved color |
| Circle paint | Same color; stroke centerline radius `(D − S) / 2`, so outer ink diameter remains `D` |

For `F=20px`, metrics are `W=7, H=10, B=10, G=10`; ink occupies
`x=[0,7], y=[1.5,8.5]`, and the circle stroke is `1.2px`. The metric box includes
blank space down to the baseline. Its height is neither the ink diameter nor a
replacement for the paragraph's font strut. For an item without left edges and
a target baseline of `16px`, core places the metric box at `(-17,6)` relative to
the item's content origin; the ink is centered `5px` above that baseline.

These are our policy constants, not CSS requirements or browser parity claims.
Do not snap to device pixels or add a minimum pixel size. Validate finite positive
`F`, derived geometry and unit conversions; reject unrepresentable values with
item/source context. Keep color, stroke and local ink geometry in immutable
records outside typesetter styles. Normal paragraph font resolution is unchanged;
the marker itself requires no font lookup, shaping, fallback or font resource.

This refines the earlier ownership sketch: the first geometric policy uses only
resolved CSS values, so `content` can prepare it without extending the font or
group-preparer interfaces. Font-dependent text markers would be separate work.

### Ownership and implemented boundaries

| Boundary | Implementation |
| --- | --- |
| DOM and normalization | `content/list.go` admits outside visible types; w3c-dom still owns styles/defaults and CSS core owns occurrence allocation |
| Metric service | `content/marker.go` retains `MarkerInfo` from the source item; a pure per-tree service binds to layout, intrinsic and resumed fitting calls |
| Paragraph requests | `InlineLayoutRequest.FirstLine` / `GroupFitRequest.FirstLine` forward core minima; the typography bridge returns actual retained line anchors |
| Paragraph assembly | `paragraph.LayoutRequest.FirstLine` activates first-line minima, including an empty owner-strut line without fabricated text |
| Frozen content | `LayoutResult.Markers()` / `FitFragment.Markers()` return copied selected records, including atomic interiors |
| Empty-source shortcuts | `PreparedSnapshot.EmptyRange` refuses ranges containing visible occurrences |
| Drawing | `paint.Decorations.Marker` visits selected occurrences; `docrender/print` ellipse operations survive capture/rewrite/replay and PDF preflight |

The core's [outside contract](../../css-box-layout/doc/CSS-Algo-Overview.md#unordered-list-contract)
continues to own target selection, collapsed offsets, physical fit and consumption.
No w3c-dom, css-box-layout or khipu change was needed.

### Paragraph integration and continuation

`paragraph.LayoutRequest.FirstLine` supplies `FirstLineMinimum`, with an
`Active` flag and nonnegative `Above`/`Below` in DU. No CSS-core types enter typography. Keep it separate from source styles and the
paragraph-wide line-height policy. Validate and copy it at entry.

- Apply the minima to the first requested line during vlist assembly, after
  normal strut/run/atomic extents are known and before placement and height
  fitting. Use componentwise maxima; later lines keep their natural extents.
  An inactive request preserves existing behavior.
- Active empty input produces one glyph-free line using the normal owner strut
  enlarged by the minima, even when both minima are zero. Do not insert a bullet
  character, space, U+FFFC, fake source span or font style. Inactive empty input
  still produces no line. Existing frozen terminal material supports this; no
  khipu change or fabricated content-adapter offset is needed.
- Return `Top/Baseline/Bottom` from the assembled VList or selected Fragment,
  relative to the paragraph owner's content origin. Active requests forbid
  `AllowsMarginCollapse`; inactive requests return a zero anchor. Checked
  CSS-pixel/DU/big-point conversion must preserve the core's minimum guarantees,
  including fractional sizes. Minima round outward to integral DU; the adapter
  validates the converted anchor inequality. Do not estimate an anchor from font size alone.
- Forward the active state on each fit request. Core consumes an outside marker
  with the first selected target line and removes its requirement on continuation.
  A cut before that line leaves it pending. Preserve accepted prefix geometry
  during equal- and changed-width resumes; a suffix must not repeat the minimum
  or marker. Include this constraint in trial/reuse validation where relevant.
  An empty group may complete with zero consumed source bytes; core records its
  structural progress. Add no independent outside-marker-only breakpoint.

Do not reproduce target-search logic in pagelayout. Core descends through eligible
first children and stops at nested items, independent formatting contexts or
atomic barriers. Its item-content-start fallback reserves marker height without
inserting a paragraph into that barrier. Empty target paragraphs use the active
line path instead. Outside markers add **no inline advance or intrinsic width**;
they do not require new shaping or line-breaking material in khipu.

### Retained identity, placement and rendering

After normalization, retain a small neutral value record: qualified source item,
core marker ID, source reference, metrics, local shape/ink geometry and color.
This content record has no `docrender` types; the output adapter performs that conversion.
The qualified item plus marker ID identifies the occurrence across independent
trees/documents. An outside marker has no layout-node handle of its own; do not
pretend its ID is an ordinary `content.Box` or fabricate text provenance. Accessors
copy records; services and mutable loading/preparation state never enter output.

Supply a pure per-tree `MarkerMeasurer` over these records, checking the request's
identity and source font size. Share immutable data safely, keep callback scratch
local, and preserve the core's at-most-once measurement per invocation. Bind it
through `LayoutOptions.Markers`, intrinsic calls and `StructuralFitOptions.Markers`.
Outside intrinsic measurement should not call it; `none` requires no record or
service. Accepted atomic interiors retain their earlier marker facts on resume.

Freeze marker tables together with successful paragraph and box results. For fit
output retain **only markers consumed by that choice**, including accepted atomic
interiors, and publish nothing on failure. Container presence, zero source bytes
or `First/Last` alone cannot establish marker consumption. Independent paragraph
scopes exclude markers owned by the removed containing item, as core specifies.

Extend the existing paint walk with an explicit marker callback. Visit selected
markers in structural order during the contents phase, after ordinary block
decorations and before the associated item contents. Enter atomic interiors only
at their existing playback anchor. Resolve `MarkerGeometry.RelativeTo` through
the selected geometry and frame origin exactly once; draw only retained records,
never regenerate markers by walking source list styles during export. Preserve
negative outside X coordinates, include ink in proof bounds, and add no implicit
clipping. Missing marker handling must fail explicitly, not silently lose bullets.

The renderer prerequisite is a small general-purpose extension to
[`docrender/print`](../../docrender/print/op.go): filled and stroked ellipses with
explicit geometry/color, plus a descriptive marker paint role. Square uses the
existing rectangle operation. Specify stroke-centerline bounds and validate the
outer ink extent; the retained recipe above supplies the inset circle radius.
Carry these operations through batch validation, `WithColor`, capture, rewrite,
replay and the PDF target's complete-batch preflight. Do not bypass retained
capture with direct PDF painting or approximate a disc with a font glyph.
Background suppression must keep marker paint; the demo's explicit foreground
recolor option should include markers as well as glyphs.

PDF is the end-to-end proof target for this PR. A small SVG diagnostic can draw
the same retained shape values without another sizing policy; a complete neutral
SVG target is not required. No paragraph replay-format change or document replay
format is introduced; existing in-memory drawing capture/replay gains the new
operations.

### Implementation order and focused acceptance tests

1. **Typography prerequisite:** first-line assembly constraints, empty lines,
   retained anchors and prefix/resume tests. Preserve the inactive controls.
2. **Drawing prerequisite:** ellipse operations, PDF preflight and immutable
   capture/rewrite/replay tests, independent of CSS and paragraph fonts.
3. **Pagelayout integration:** source records, marker-service binding, request and
   result forwarding, selected-fragment retention, empty-range protection and
   paint callbacks. Enable visible outside types only when this complete path
   is wired; keep visible inside rejection located and explicit.
4. **Tytui evidence and docs:** a small default/nested list fixture using authored
   gutter padding, with disc/circle/square, an empty item, colored items and a
   wrapped item continuing through existing frames. Preserve PR 1's none controls.

| Owning module | Focused evidence |
| --- | --- |
| `pagelayout/content` | Defaults and inherited/overridden outside types; source-item size/color despite a differently styled first child; nested/routed identities; none and visible-inside controls; exact numeric policy at 20px and a fractional size; copied inspection and safe concurrent read-only measurement |
| `typography/glyphing/paragraph` | First-line maxima above/below natural strut, later lines unchanged; active zero minima; empty versus inactive empty; invalid dimensions; finite-height cut just before/at the enlarged line; no fabricated bytes, glyphs or paint; unchanged-width refit and changed-width suffix |
| `pagelayout/preparation/typography` | Pinned real font and mixed LTR/RTL inline text; unchanged glyph sequence, line breaks and intrinsics versus none; actual first baseline agreement; descendant first paragraph with collapsed/signed margins; barrier fallback; empty-item line and disabled collapse |
| `pagelayout` fitting/paint | Marker exactly once after a cut/resume, none on a rejected alternative; pending/consumed identity survives scope extraction; nested markers in accepted atomic interiors; empty bullet cannot be skipped; gutter sufficient/insufficient physical fit, including left overflow; target/service errors publish no partial results |
| `docrender` | Filled disc, stroked circle and square geometry, stroke bounds, color and unit conversion; copied operations, capture/replay order and recoloring; invalid/unsupported paint rejects the whole batch; retained marker-only drawing requires no font |
| `tytui/demo` | PDF includes all three shapes, correct item colors and no duplicate continuation bullet; deterministic retained-operation assertions and one inspected rendered proof; glyph/source/paint and markerless controls remain valid |

For the numeric fixture, assert expected geometry independently of the helper
under test. Compare nonempty direct target paragraphs with outside and none at
the same text width: only first-line height changes allowed by the explicit
minima and marker drawings should differ. Empty targets and barrier fallbacks
have their separately specified height behavior.
Also close preparation, discard trials, mutate returned inspection data and
disable shaper/metric services before rendering retained output again. Keep
borrowed immutable fonts alive for glyph rendering; markers retain none.

### Implementation evidence and verification

- [Typography constraints and continuation](../../typography/glyphing/paragraph/firstline_test.go)
  cover empty/active-zero input, enlarged line geometry, finite-height cut/refit,
  changed-width suffixes, invalid dimensions and unchanged frozen text.
- [Content records](../../pagelayout/content/marker_test.go) cover source-item
  size/color, defaults and overrides, exact sizing, concurrent metric reads and
  detached inspection. [Preparation tests](../../pagelayout/preparation/typography/marker_test.go)
  cover real-font equivalence, mixed bidi, fractional minima, descendant targets,
  barrier fallback, pending/consumed scopes, insufficient gutters and atomic interiors.
- [Retained painting](../../pagelayout/paint/typography/marker_test.go) survives
  session closure, rejects missing handlers before output and preserves callback
  failures. Docrender's print/PDF/adapter tests check ellipse geometry, stroke
  bounds, complete-batch rejection, copied color and capture/replay without fonts.
- [Demo tests](../demo/lists_test.go) preserve markerless PDF controls and check
  six markers across continued pages. [Rewrite tests](../demo/rewrite_test.go)
  preserve markers during background suppression and recolor them with glyphs.
- The [fixture](../demo/testdata/outside-list.html) and
  [small template](../demo/testdata/outside-list-template.html) produce three pages.
  All three rasterized pages were visually inspected: one bullet on the first
  long-item line, none on its continuation, a separate empty-item bullet, green
  circle, red square and correctly indented nested circle. Run instructions are
  in [demo/README.md](../demo/README.md).

Verified on 2026-12-07 against the installed sibling checkouts, without a Go
overlay or temporary module file:

| Module / scope | Normal tests | Race tests | Build / vet |
| --- | --- | --- | --- |
| `typography ./...` | Pass | Pass | Pass |
| `pagelayout ./...` | Pass | Pass | Pass |
| `docrender ./...` | Pass | Pass | Pass |
| `tytui ./demo/...` | Pass | Pass | Pass |

Tests used `-count=1 -timeout=10m`, with `-race` for the race runs. All changed Go
files are gofmt-clean. The older document workbench was outside this verification
scope; it and paragraph replay are unchanged. These were the PR 2 results;
PR 3 results are recorded below.

## Third PR: inside geometric markers

Title: **content: integrate inside geometric markers through paragraph layout**.
Status: implemented on 2026-12-07. No commit or hosted PR was created.
The original delivery contract follows; completed APIs and verification are
recorded at the end of this section.

Deliver inside `disc`, `circle` and `square` through whole-tree layout, intrinsic
measurement and the existing fitted-page PDF path. Preserve outside and `none`
behavior. Use PR 2's source-item sizing and color policy and its retained drawing
operations. The main prerequisite is a small paragraph capability for a leading
generated box with zero source bytes; it belongs in khipu and typography.

Keep the current static block-flow, normal-whitespace and LTR outer-layout
profile. Mixed-direction paragraph text remains supported independently. Ordered
lists, custom marker strings/images, `::marker`, arbitrary generated-content
sequences, RTL outer layout and new page-selection policies are outside this PR.
The document fitting adapter continues to use FirstFit and its existing explicit
hyphenation policy. No changes to paragraph replay formats are needed.

### User-visible behavior and numeric control

```html
<style>
  body { font-size:20px; hyphens:none; }
  ul { list-style:disc inside; padding-left:24px; }
</style>
<ul>
  <li>One item that wraps onto another line.</li>
  <li style="list-style-type:circle; color:green"></li>
  <li style="list-style-type:square"><p>A block-first item.</p></li>
</ul>
```

The marker participates in the first paragraph's inline measure. Later lines
use the full paragraph width; there is no hanging indent or exclusion. An empty
item still has a marker line. Core inserts the inside leaf **before** mixed-child
normalization, so the block-first example has a marker-only anonymous paragraph
before `<p>`; the adapter must not relocate its marker into the descendant text.

At `F=20px`, reuse `W=7, H=10, B=10, G=10` and the existing local ink/stroke.
The indivisible inline advance is `A=W+G=17px`. With a line baseline of `16px`
and an LTR inline origin of zero, the metric rectangle is `(0,6,7,10)` and
following text starts at `17px` when it shares that line. The gap contributes
advance even when the line ends after the marker; it is never trailing space
to trim or stretch. The glyph-free marker line uses the normal owner strut,
enlarged by marker ascent `B` and descent `H-B` where necessary.

### Starting support and integration gaps

This table records the pre-PR-3 gaps, now addressed by the implementation below.

| Boundary | State before PR 3 | PR 3 responsibility |
| --- | --- | --- |
| DOM / CSS core | List resolution, generated inside leaves, metric requests, placement validation, intrinsic dispatch and consumption are implemented | Reuse the [inside contract](../../css-box-layout/layout/marker_inline.go) and [fitting rules](../../css-box-layout/layout/fit_marker.go); no new DOM parser or core list algorithm is anticipated |
| Content indexing / extraction | `indexTree` requires ordinary styles/source context; `extractGroup` rejects zero-NodeID leaves; group metadata drops core `InlineGroup.Markers` | Recognize `BoxMarker` explicitly, retain generated occurrence/source correspondence, and preserve text coordinates |
| Marker records | PR 2 prepares only outside occurrences, with drawing records keyed by source item and marker ID | Reuse the geometric recipe for either position; retain position and owning group where needed, registering the principal/leaf pair only once |
| Content requests | Layout/measurement/fit requests omit inside metrics and consumed-marker IDs | Forward `Markers` on all three paths and `ConsumedMarkers` on suffix measurement/fitting; copy retained values |
| Khipu material | `AtomicAnchor` requires a source U+FFFC; generated placement currently recognizes only the paragraph trailer | Add a narrow, source-less leading-box contract through preparation, breaking, intrinsic measurement, checkpoints and freezing |
| Typography assembly | Atomics use bottom-margin-edge alignment; there is no generated inline placement contract | Supply explicit baseline geometry and retain placements in VLists/Fragments without a fake atomic interior |
| Retained painting | Outside markers are visited by selected item container; paragraph-only scopes can omit that container | Associate inside drawing with the selected paragraph occurrence and visit it exactly once |
| Drawing backend | PR 2 already supplies `RoleMarker`, filled/stroked ellipses, rectangles and capture/replay | Reuse these operations; add end-to-end inside-marker evidence, not another sizing or drawing implementation |

See the concrete gaps in [content normalization](../../pagelayout/content/normalize.go),
[extraction](../../pagelayout/content/extract.go),
[khipu input](../../khipu/paragraph_input.go),
[generated placement](../../khipu/generated_placement.go) and
[paragraph atomics](../../typography/glyphing/paragraph/atomic.go).

### Paragraph contract: one leading generated box

Use a small generic leading-box input, separate from `styled.Text`. One occurrence
at paragraph start is sufficient for this PR; final exported names belong to the
owning modules. Required facts are a stable paragraph-local identity, fixed inline
advance, and typography's width/height/baseline geometry. The generated-box input
carries no CSS type, color, font resource or drawing callback; ordinary paragraph
font services stay unchanged.

For this geometric policy the dimensions are already known from immutable
`content.MarkerInfo`. Snapshot them with the occurrence during preparation and
validate later core-supplied metrics against those facts. They do not depend on
receiver width. This avoids reshaping or reconstructing a paragraph when core
requests intrinsic measurement, final layout or a suffix. A different marker
style requires a different preparation, not mutation of retained material.

- **Khipu:** represent an identified, non-discardable leading item in the prepared
  material. Its one advance includes the following gap. Allow a soft break after
  it, prohibit an empty line before it, and retain finite overfull output when
  it exceeds an empty line's measure. Use that same material and break policy for
  intrinsics. Give generated placement an explicit paragraph-start attachment;
  preserve text bidi resolution and the separately recognized trailer. Generic
  direction tests must not infer the attachment from the first/last text run.
- **Typography:** align the supplied baseline to the line baseline and include
  `B` / `H-B` in line extents. A generated-only paragraph is material, so empty-text
  suppression must not erase its line. Preserve actual placements when splitting,
  refitting and freezing fragments. Do not repurpose PR 2's first-line minimum as
  an inline advance, or encode the baseline through artificial signed margins.
- **Rendering boundary:** expose copied generated placements/identity separately
  from glyphs and true atomic interiors. Frozen traversal must advance over the
  generated item without asking a font to shape or paint it. Existing glyph
  ordering, paint spans and atomic entry order remain authoritative.

Keep text, processed byte ranges, source correspondence, isolates, features and
hyphenation ranges unchanged. Do not prepend a bullet, space or U+FFFC to make
the existing atomic API accept the marker. In particular, do not subtract a
synthetic byte prefix later to repair source offsets. A marker-only line has no
text coverage, but still has its generated identity and logical progress.

### Content projection and intrinsic sizing

`BoxMarker` has nil Style, zero NodeID/Text and no children. Handle it before
ordinary source validation, using `Marker.Source` and `Marker.Item`. The inside
leaf and principal metadata describe **one** occurrence with one core ID.
Unlike outside metadata, the inside occurrence does have a generated layout
leaf; it still has no ordinary `UsedValues`, `Geometry` or source text entry.
Preserve core provenance and cuts rather than exposing a new selectable source
boundary for the leaf.

Carry copied immediate occurrences from `InlineGroup.Markers` into the prepared
group. Keep the source item's size/color even when the group owner is anonymous,
routed or privately projected for a paragraph scope. Extraction recognizes the
leading leaf without appending text, atomic placeholders or paint spans. Normal
whitespace processing continues independently; do not insert an extra space
beside the explicit gap. Audit group validation, copying, events and `EmptyRange`
so marker-only input is neither rejected nor certified empty.
Map generated IDs back to qualified core marker identities separately from real
`AtomicOccurrence` IDs; a generated marker must never trigger `enterAtomic`.

For one leading marker with fixed advance `A` and ordinary breakable text:

```text
min-content = max(A, text min-content)
max-content = A + text max-content
```

These are useful controls, not adapter-side replacements for khipu measurement.
With two 24px words, a 4px word-space and this policy's `A=17px`, expect
`min=24, max=69`; outside/none give `24,52`. A marker-only group gives `17,17`.
After the marker-only prefix is accepted, the still-unconsumed two words give
`24,52`. General mixed atomic/discretionary cases must use khipu's exact suffix
measurement and existing policies.

Forward pending metrics and consumed IDs through ordinary intrinsic calls,
auto-width atomic interiors and continuation-based measurement. Never add the
advance again in CSS aggregation. Use the same checked primitive conversions
for layout and measurement, including sums and fractional values. Returned CSS
extents must contain `X+(W+G)` and `Y+H` in core's public coordinate domain; do not
clamp an overfull extent to the requested width or conceal conversion errors.
Intrinsic and published layout widths round outward to representable CSS values;
finite fitting quantizes receiving widths inward. Before publishing intrinsic
bounds, the pending marker's retained CSS advance supplies a minimum rounded
outward to DU. Take the maximum with khipu's bounds, without adding the advance
again. This preserves the marker-only bound through auto-width atomic conversion.
The follow-up hardening extends conservative bounds through CSS box edges and
general atomic bounds. Consumed
markers impose no such suffix minimum. Coordinates and physical primitives keep
their existing conversion, and actual sub-DU overflow remains a rejection.

### Continuation and scope rules

Reuse the existing checkpoint protocol. Typography already reports
`LogicalPosition{Offset, NextKnot}` and the pagelayout adapter maps `NextKnot` to
`ParagraphPosition.Step`. A generated item must advance a real material boundary:
a marker-only partial line leaves `Offset=0` and increases `NextKnot`/`Step`.
Do not invent a line-count cursor or infer consumption from text coverage.

1. A rejected or zero-progress choice consumes nothing. If a legal marker-only
   line fits, expose its prefix and exact checkpoint; following text can resume
   on another line/frame. Empty generated-only input completes with that line.
2. Report exactly the newly consumed source-order prefix in `Markers`; placement
   order may be physical. A complete choice consumes all pending occurrences.
   Cross-check the opaque checkpoint, pending metrics and `ConsumedMarkers`;
   reject missing, repeated, foreign or mismatched identities.
3. Equal-width retained refitting uses frozen geometry without services. A
   changed-width trial preserves the accepted generated item and searches only
   the suffix. Suffix intrinsic measurement excludes its advance. Preserve the
   same preparation identity and existing discretionary carry semantics.
4. Paragraph-only scope extraction retains an inside occurrence, even if its
   source item is outside the selected geometry. Block scopes and rebinding
   retain pending/consumed state. Accepted atomic interiors keep their frozen
   markers; pending interiors may be realized at a new width.
5. Keep existing physical fitting: a marker advance wider than the receiver can
   produce overfull complete diagnostic output, but does not certify a finite
   fit. Zero-byte or zero-height material still advances logically. No independent
   cut inside the marker or its gap is introduced.

### Retained rendering

Reuse `PlacedMarker`, core's separate marker table and `Decorations.Marker`.
Retain enough explicit position/group information to distinguish inside from
outside; a generated leaf is not a decorated container or an atomic interior.
All geometry and drawing records publish with the successful paragraph result.

Keep outside markers at the existing item contents phase. Dispatch a selected
inside prefix at its **paragraph occurrence's** contents phase, before that
paragraph's glyph/atomic playback. This works for marker-only paragraphs and
detached paragraph scopes where no item container is selected. Enter markers
inside atomics only when the existing atomic entry visits that interior.
Do not also visit the same marker through its principal metadata or generated
leaf. A broad generated-content event API is unnecessary for this leading-only
slice.

Convert the retained paragraph placement to core `MarkerPlacement` once. Core's
published `MarkerGeometry` remains the CSS placement authority; paint resolves
its `RelativeTo` (possibly zero for a detached scope), selected fragment and
frame origin exactly once. The docrender adapter offsets the retained local ink
and emits the existing shape operation. Preserve foreground recoloring and
background suppression. No font lookup, metric query, preparation, reshaping or
new marker-size decision occurs during rendering, capture or replay.

### Implementation order and focused tests

1. **Khipu prerequisite:** leading generated material, immutable identity,
   break/advance agreement, intrinsic measurement, checkpoints and frozen visual
   placement. Keep the existing source-atomic and paragraph-trailer contracts.
2. **Typography prerequisite:** baseline assembly, empty-text exception for real
   generated material, copied placements, fragment retention and renderer
   traversal. Test without CSS or a drawing backend.
3. **Content and preparation bridge:** source indexing/extraction, copied group
   occurrences, all request paths, source-qualified ID mapping and strict result
   validation. Retain the inside rejection until the complete path is wired.
4. **Painting and tytui evidence:** paragraph-associated dispatch, retained PDF
   output, then enable inside admission and update public profile documentation.
   Extend the existing demo; no parallel list implementation in tytui.

| Owner | Focused acceptance evidence |
| --- | --- |
| `khipu` | Indivisible marker-plus-gap; break after but no empty line before; gap retained at a line end; marker-only/zero-source and zero-advance cases; finite overflow; exact min/max controls; original source length and glyph clusters unchanged; FirstFit and supported Knuth–Plass searches, including a KP prefix resumed with FirstFit; unchanged trailer and atomic behavior |
| `khipu` / `typography` | Frozen generated identity in LTR/RTL paragraphs without changing text bidi levels; mixed Hebrew/Latin and isolates; no phantom text coverage; manual discretionary replacements preserve source positions and carry; invalid geometry/IDs fail without partial results |
| `typography/glyphing/paragraph` | Marker baseline and above/below contributions, including `B<H`; owner strut and run metrics still contribute; empty, marker-only and wrapped paragraphs; first-line height cuts, equal-width refit and changed-width suffix; copied placements survive discarded preparations/trials; consumed geometry cannot change |
| `pagelayout/content` | Defaults/overrides and position changes; nil-style/zero-NodeID generated leaves; metadata/leaf counted once; source-item size/color despite differing first span; nested/routed identities; block-first anonymous marker paragraph; byte/style/bidi/paint/source/event maps preserved; marker-only `EmptyRange` refusal; malformed correspondence fails with item context |
| `pagelayout/preparation/typography` | Numeric `17,17`, `24,69` and suffix `24,52` controls with deterministic metrics; pinned real-font layout and mixed-direction text; intrinsic/layout agreement including auto-width atomic interiors; exact newly consumed placements; independent paragraph scopes before/after consumption; retries, cancellation and closed-session output |
| `pagelayout/paint` / `docrender` | Exactly one shape for selected inside occurrences, none on rejected alternatives or resumed tails; paragraph-only and atomic-interior dispatch; no container/leaf double paint; correct fractional origin and baseline; missing handler/callback failure; retained capture/rewrite/replay, recoloring and background suppression without font services |
| `tytui/demo` | Inside disc/circle/square with source colors, nested lists, empty item, block-first item and a narrow marker-only prefix continued at another width; inspected PDF and deterministic operation/placement assertions; outside/none controls unchanged |

For source controls, compare equal-width glyph/source content where line choices
are equal, and assert expected changed breaks where the inside advance forces
wrapping. Unlike PR 2, unchanged line breaks are not a general requirement.
Also close preparation, discard trials and disable execution services before
painting retained output again. Keep immutable borrowed fonts alive for glyphs;
the marker drawing itself retains no font.

Verification gate for implementation: full normal/race suites, build and vet in
changed owning modules (`khipu`, `typography`, `pagelayout`, and `docrender` when
its integration tests change), plus `tytui/demo/...`. Exercise CSS-core list
conformance controls; place any discovered core defect and regression upstream.
Inspect every page of the inside-marker PDF proof. PR 2 verification does not
establish inside-marker support; use the PR 3 evidence below.

### PR 3 implementation record

- **Khipu:** `ParagraphInput.Leading` accepts a copied `LeadingBox` with a distinct
  `contracts.GeneratedID` and fixed advance. `KTGenerated`, `LeadingBoxMaterial`
  and `FrozenKhipu.Generated` retain zero-byte identity through intrinsic
  measurement, both breakers and checkpoints. Leading material attaches at
  paragraph inline-start. Generated-only empty input stays on one line even when
  its advance overflows; its final boundary goes through the paragraph trailer.
- **Typography:** `paragraph.Input.Leading` supplies width, height, baseline and
  gap. Owner struts and run metrics still contribute. Empty generated paragraphs
  retain their line. VLists/Fragments/VItems retain copied generated placements;
  splitting, equal-width refitting, unboxing and rendering require no new font
  services. The existing source reuse key also attests fixed generated geometry.
- **Pagelayout:** `MarkerInfo.Position`/`Group` and `GroupInfo.Markers` preserve the
  single principal/leaf occurrence and item typography. Neutral requests forward
  pending metrics and consumed IDs. The typography bridge checks them against
  its immutable input and opaque checkpoint; `NextKnot` maps directly to `Step`.
  Painting dispatches inside drawings at the selected paragraph occurrence,
  including detached scopes and accepted atomic interiors.
- **FirstFit integration fix:** after committing an earlier feasible checkpoint,
  reconsider unaccepted source against the new line. An oversized word's soft
  hyphen can now be used there instead of silently carrying the whole word into
  overflow. This generic fix and its regression live in khipu; aggregate carry
  bookkeeping made obsolete by reconsideration was removed.
- **Tytui:** [inside-list.html](../demo/testdata/inside-list.html) exercises all
  shapes, colors, nesting, empty/block-first items and continued text. The narrow
  [inside-prefix fixture](../demo/testdata/inside-prefix.html) uses a 17px frame
  followed by a wider frame to isolate zero-byte marker progress. It explicitly
  selects existing page-only loss weights through `PDFOptions.LossPolicy`; default
  scoring can prefer delaying a one-line split. No scoring algorithm changes. Drawing uses
  existing captured/recolored/replayed docrender shapes. Paragraph replay is
  unchanged; the old document workbench has not acquired list support.

Focused evidence includes [khipu leading material](../../khipu/leading_test.go),
[FirstFit reconsideration](../../khipu/linebreak/firstfit/reconsider_test.go),
[typography retention/bidi/manual/atomic tests](../../typography/glyphing/paragraph/leading_test.go),
[content source ownership](../../pagelayout/content/inside_marker_test.go),
[exact sizing/suffix controls](../../pagelayout/preparation/typography/inside_numeric_test.go),
[real fonts](../../pagelayout/preparation/typography/inside_marker_test.go),
[detached scope painting](../../pagelayout/paint/inside_scope_test.go),
[closed-session painting](../../pagelayout/paint/typography/inside_marker_test.go)
and [PDF controls](../demo/lists_test.go). At 20px, marker-only min/max is 17/17;
the styled synthetic words control is 24/69 before consumption and 24/52 afterward.
Source text, paint and bidi offsets remain unchanged.

Verified on 2026-12-07 against the installed sibling checkouts, without overlays
or temporary module files:

| Module / scope | Normal tests | Race tests | Build / vet |
| --- | --- | --- | --- |
| `khipu ./...` | Pass | Pass | Pass |
| `typography ./...` | Pass | Pass | Pass |
| `pagelayout ./...` | Pass | Pass | Pass |
| `docrender ./...` (unchanged drawing implementation) | Pass | Pass | Pass |
| `tytui ./demo/...` | Pass | Pass | Pass |
| `css-box-layout ./layout -run '(List\|Marker)'` (unchanged core) | Pass | Pass | — |

Tests used `-count=1 -timeout=10m`, adding `-race` for race runs. All changed Go
files are gofmt-clean. Pagelayout's preview-server tests ran with permission to
bind loopback ports. No old replay control or generated baseline was regenerated.

Rendered and inspected all four pages of the
[inside-list proof](../output/pdf/inside-list.pdf): seven geometric markers,
including the empty item, separate block-first marker line, source colors and
nested circle; continuation does not repeat the leading marker. Also inspected
the one-page [narrow-prefix proof](../output/pdf/inside-prefix.pdf): the sole disc
occupies the 17px frame and the eight source glyphs occur in the separate 130px
frame. Drawing and glyph playback use retained output after session closure.

The supported scope remains static LTR outer block flow with geometric
inside/outside markers. Mixed-direction paragraph text is covered independently.
Ordered/custom/image markers, `::marker`, arbitrary generated sequences and RTL
outer layout remain deferred. The old document workbench and paragraph replay
were outside this verification gate and are unchanged.

## Hardening PR: direction admission and fractional width bounds

Status: implemented and verified on 2026-12-07.

The PR 1–3 review found two correctness defects and stale upstream profile
documentation. Both fixes belong to pagelayout; no new marker, font or CSS-core
algorithm is introduced.

- **Direction admission:** `content.listStyle` checks the item's already-resolved
  text-style direction. Visible inside/outside markers on RTL items fail before
  preparation. The check does not reject markerless items, suppressed items,
  ordinary blocks or RTL runs/isolates within LTR items. Regressions cover HTML
  `dir`, CSS precedence, inheritance, `dir=auto`, routed items and all three shapes.
- **Fractional intrinsics:** an empty inside item at `20.3px` previously reported
  a max-content width of `17.255004883px` but required `17.255006790px` in retained
  CSS metrics, so fitting at its own intrinsic width failed. The bridge now
  includes the pending CSS advance as an outward DU minimum and publishes width
  bounds outward to float32 CSS. The same rule survives nested auto-width atoms.
- **Physical overflow:** nearest conversion could also hide less than one DU of
  actual horizontal overflow. Whole-layout and fitting width summaries now use
  the same outward conversion; no epsilon acceptance or overflow clamp is used.
- **Documentation:** pagelayout's content-loading specification now describes
  implemented inside markers and the effective-direction restriction, rather
  than claiming inside markers are rejected.

Focused regressions are in
[direction admission](../../pagelayout/content/list_direction_test.go),
[fractional bounds and continuation](../../pagelayout/preparation/typography/marker_fractional_test.go)
and [Tytui PDF admission](../demo/lists_test.go). They check min/max receivers,
two levels of auto-width atomic nesting, marker-only prefixes and unchanged
suffix bounds, real-font retained output after closure, structured errors and
the supported bidi/markerless controls. Existing integer sizing controls and
retained drawing paths remain intact.

Verified against the installed sibling checkouts, without overlays or temporary
module files:

| Module / scope | Normal tests | Race tests | Build / vet |
| --- | --- | --- | --- |
| `pagelayout ./...` | Pass | Pass | Pass |
| `typography ./...` | Pass | Pass | Pass |
| `khipu ./...` | Pass | Pass | Pass |
| `docrender ./...` | Pass | Pass | Pass |
| `tytui ./demo/...` | Pass | Pass | Pass |
| `css-box-layout ./layout -run '(List\|Marker)'` | Pass | Pass | — |

Full suites used `-count=1 -timeout=10m`; focused CSS-core checks used a 90-second
timeout. Race runs added `-race`. Pagelayout's preview tests ran with permission
to bind loopback ports. Changed Go files are gofmt-clean. No existing replay or
drawing control was regenerated. The older document workbench and paragraph
replay remain outside this list-integration verification scope.

## Hardening review and remaining integration gaps

Reviewed against the installed sibling checkouts on 2026-12-07. The targeted
hardening fixes satisfy their contracts. The review found two broader
width-boundary defects, now resolved by the follow-up below. The reproductions
in findings 1–2 record the behavior before that follow-up.

### Resolved findings

| Finding | Review result |
| --- | --- |
| Visible markers admitted on RTL source items | Resolved in `pagelayout/content`. Admission uses the resolved item direction, including CSS precedence, HTML inheritance and `dir=auto`; it preserves markerless RTL and bidi text within LTR items. |
| Fractional marker-only intrinsic width smaller than retained advance | Resolved for the tested edge-free paragraphs and nested auto-width atoms. The pending CSS advance supplies an outward DU minimum; consumed markers contribute no suffix minimum. |
| Sub-DU physical overflow accepted by a rounded summary | Resolved at the paragraph output boundary. Width bounds round outward, receiver constraints inward, while coordinates keep their existing conversion. Keep this strict rejection in subsequent fixes. |
| Content-loading documentation rejects implemented inside markers | Resolved in pagelayout's content-loading specification. |
| Source, paint and retained ownership | No regression found. Generated material remains zero-byte and separate from atomics; consumed markers do not repeat; retained glyph/marker output survives preparation closure. |

At that review, the first hardening tests covered empty/text items, two levels
of atomic nesting, real fonts and continuation, but their nested boxes had no
fractional edges. The follow-up below adds that missing coverage.

### 1. Auto-width box reconstruction can create false overflow

**Status: resolved. Owner: `css-box-layout/layout`.** A normal auto-width child
with fractional padding could exceed its receiver solely through float32
subtraction/addition. This also occurred without a list or typography backend.

Reproduction through the content/typography bridge, using the existing synthetic
test backend and a `100 × 1000px` finite receiver:

```html
<body style="hyphens:none;margin:0;font-size:20px">
  <div style="display:list-item;list-style:disc inside;padding:0.1px"></div>
</body>
```

Before the fix, finite fitting returned no choice. A diagnostic complete request retained a child
frame width of `100.000007629px`; the marker itself occupies only `17px` including
its gap. Integer `padding:1px` fitted. Replacing the list item with an ordinary
padded block containing `a` reproduced the failure at the same receiver.

A CSS-core-only probe also reproduced it with left/right padding
`float32(4915)/49152` (the resolved `0.1px` value) and a paragraph service reporting
just `1px` of occupied width. Thus the failure was independent of shaping,
generated material and pagelayout's outward paragraph summaries.

[Auto-width resolution](../../css-box-layout/layout/used_values.go) subtracted
grouped edges; [block geometry](../../css-box-layout/layout/layout.go) reconstructed
the frame with sequential additions. The resulting frame failed the strict
[physical bounds check](../../css-box-layout/layout/fit_geometry.go). The follow-up
makes used widths and reconstructed geometry agree in CSS core, preserving strict
finite fitting without an epsilon or clamping actual paragraph overflow.

### 2. Atomic intrinsic adaptation can discard an outward bound

**Status: resolved. Owner:
`pagelayout/preparation/typography`, coordinated with CSS-core intrinsic tests.**
The bridge's `atomicIntrinsics` previously converted both incoming border-box bounds
and physical margins with nearest `cssToDU`. A conservative child bound could
therefore shrink before being returned as the enclosing paragraph's intrinsic
width. Outward conversion on the final result could not recover the lost bound.

Marker-free control with the synthetic backend:

```html
<body style="hyphens:none;margin:0;font-size:20.1px">
  <span style="display:inline-block"><div style="padding:0.1px">a</div></span>
</body>
```

Before the fix, the padded child measured `10.250000953674px`, but the enclosing root measured
`10.25px`. A diagnostic complete fit occupied `10.250000953674px`; a finite fit
at the root's own max-content width returned no choice. The next representable
float32 receiver fitted. This was an intrinsic-bound conversion issue, not missing
marker advance.

An empty inside-marker variant at `20.3px` with the same wrapper and padding
also failed: root max-content was `17.455017089844px`, while retained geometry
required `17.455018997192px`. This case additionally exercised the CSS edge
arithmetic from finding 1. The follow-up fixes [intrinsic aggregation](../../css-box-layout/layout/intrinsic.go)
and the [atomic bridge](../../pagelayout/preparation/typography/measure.go) together,
keeping conservative bounds distinct from physical primitive conversion. The
marker advance is not added again.

### Remaining coverage and deferred scope

| Area | Remaining work |
| --- | --- |
| Fractional box edges | Resolved in the follow-up: permanent owner-level regressions cover padding, borders, supported signed margins, nested auto-width atoms, markerless controls and strict physical-overflow rejection. |
| Source-event affinity | Temporary review probes passed: a marker-only prefix emits no text coverage or premature text-associated event; following text emits the event once; an otherwise empty item retains its structural event. A focused permanent pagelayout regression remains missing; this is coverage work, not a confirmed defect. No general generated-event API is needed. |
| Discretionary continuation | Existing leading-material tests exercise both breakers, but the combined leading-marker/atomic/manual-discretionary carry case uses FirstFit. Add a supported Knuth–Plass prefix followed by FirstFit continuation in the reusable paragraph engine's tests. Pagelayout's adapter still deliberately requires FirstFit. This is coverage work; no failure was observed. |
| Older document workbench | It still rejects lists. Reuse pagelayout if a TUI list experiment becomes useful; do not duplicate list algorithms in `tytui/documentlayout`. This does not block the current PDF experiment. |
| Deliberately deferred features | RTL marker placement, ordered/custom/image markers, `::marker` and arbitrary generated sequences remain outside the bounded profile. This review proposes no pagination or page-break work. |

### Follow-up PR scope (implemented)

**Preserve fractional box-width bounds through CSS layout and atomic adaptation.**

1. In CSS core, pin the auto-width/padding reproduction without any typography
   dependency, then make width resolution and frame reconstruction consistent.
   Cover borders, nesting and intrinsic measurement alongside the layout result.
2. In pagelayout's typography bridge, preserve incoming atomic intrinsic bounds
   through DU conversion. Test the marker-free `20.1px` case and the `20.3px`
   inside-marker case at their own min/max-content widths, including continuation
   after marker consumption. Keep signed physical margins and nearest primitive
   conversion separate from conservative bound handling.
3. Retain the current sub-DU-overflow regression, integer sizing controls and
   closed-session rendering tests. Add a tytui PDF integration case with
   fractional list-item edges. Run full normal/race suites and build/vet in the
   changed owners, plus the list integration gates recorded above.

Success means intrinsic widths are usable receivers for these admitted cases,
ordinary auto-width boxes fit their containing width, and actual overfull
material still fails finite fitting. Keep the current ownership and APIs; no
new marker service, replay format or TUI feature is required.

### Verification for this review

Fresh focused normal and race runs passed for the existing list/marker tests in
pagelayout (`content`, `preparation/typography`, `paint/typography`), CSS core
(`layout`) and `tytui/demo/...`. Leading/generated-material and retained drawing
checks were also rerun as recorded below. These are focused review checks, not a
repeat of the previous full-suite gate.

| Module / selected scope | `-run` filter | Normal / race |
| --- | --- | --- |
| `pagelayout`: `./content ./preparation/typography ./paint/typography` | `List\|Marker\|Inside\|IntrinsicWidthsRoundOutward\|FitEmptyAnchor` | Pass / pass |
| `css-box-layout`: `./layout` | `List\|Marker` | Pass / pass |
| `tytui`: `./demo/...` | `List\|Marker` | Pass / pass |
| `khipu`: `./...` | `Leading` | Pass / pass |
| `typography`: `./glyphing/paragraph ./layout` | `Leading\|Generated\|FirstLine` | Pass / pass; no matching tests in `layout` |
| `docrender`: `./adapter/pagelayout` | `Marker` | Pass / pass |

Each used `-count=1 -timeout=90s`, adding `-race` for the race run. Local links,
code-fence balance and whitespace in this documentation were checked.

Temporary Go-overlay probes reproduced findings 1–2 against unchanged production
code and passed the marker-only event checks. The failing probes are review
evidence; the subsequent implementation adds permanent regressions. The review
itself changed documentation only and did not regenerate controls or proofs.

## Follow-up hardening implementation

Implemented and verified on 2026-12-07 in `css-box-layout` and `pagelayout`.

CSS core now accumulates horizontal edge arithmetic in float64 before publishing
float32 CSS values. Available auto widths, including shrink-to-fit availability,
round inward. Border-box width uses one nearest conversion of the complete
content/padding/border sum. Intrinsic contributions, including signed child
margins, round outward. This removes contradictory subtraction/addition results
without an epsilon or a clamp on actual paragraph overflow.

One previous auto-margin test expected nearest rounding of `100 - 2 × 0.1px`.
Its content-width expectation now uses the largest representable value no greater
than the available space. It checks that inequality and its next representable
neighbor explicitly; auto margins remain zero. Integer controls are unchanged.
This may leave a subpixel representational remainder, rather than enlarging the
receiver or inventing a residual margin.

Pagelayout's typography bridge converts incoming atomic intrinsic border bounds
outward to DU. Signed margins keep checked nearest primitive conversion and are
added once. Realized atomic sizes, coordinates and marker primitives retain their
existing physical conversions. Pending markers still supply only their existing
minimum; accepted markers contribute nothing to suffix measurement. No public
API, shaping, paint or replay policy changes are involved.

Permanent evidence:

- [CSS width regressions](../../css-box-layout/layout/fractional_width_test.go)
  cover the font-independent `100px` reproduction, padding/borders, adjacent
  float32 receivers, nested blocks, intrinsic receivers, contained negative
  margins, escaping negative margins, conversion overflow and actual overfull
  output. Input trees and used values remain unchanged.
- [Bridge regressions](../../pagelayout/preparation/typography/width_bounds_test.go)
  cover the `20.1px` marker-free and `20.3px` marker cases, min/max receivers,
  fractional edges, two levels of auto-width atomic nesting, small positive
  bounds, signed primitive margins, and an atomic suffix after a marker-only
  prefix. Preparation is reused and frozen output survives closure.
- [PDF integration](../demo/list_fractional_test.go) exercises three inside
  shapes, an empty item, text and an auto-width atomic interior with fractional
  padding in a `100px` frame. It checks selected material and serialized shape
  operations after preparation has closed.

The new regressions were checked against the original production code before
installation: CSS enclosure/intrinsic bounds, bridge bounds/continuation and PDF
completion failed as expected. With the fixes, the focused owner suites and PDF
case pass. Existing sub-DU overflow, integer sizing, retained-font and drawing
controls are preserved; no baseline or proof was regenerated.

The remaining list-specific work is the coverage and deliberately deferred
scope above. Fractional width correctness no longer calls for a marker-specific
workaround or a second layout path in tytui.

Verification against the installed sibling checkouts, without overlays or
temporary module files:

| Module / scope | Normal tests | Race tests | Build / vet |
| --- | --- | --- | --- |
| `css-box-layout ./...` | Pass | Pass | Pass |
| `pagelayout ./...` | Pass | Pass | Pass |
| `typography ./...` | Pass | Pass | Pass |
| `khipu ./...` | Pass | Pass | Pass |
| `docrender ./...` | Pass | Pass | Pass |
| `tytui ./demo/...` | Pass | Pass | Pass |

Tests use `-count=1 -timeout=10m`, adding `-race` for race runs. Pagelayout's
preview tests ran with permission to bind loopback ports. Changed Go files are
gofmt-clean; documentation links and code fences were checked.

## Follow-up hardening review (2026-12-08)

The follow-up satisfies its scoped contracts. No new correctness defect was
found in the reviewed implementation and exercised cases. CSS core now preserves
the available-width inequality through fractional edge reconstruction, and the
typography bridge preserves incoming atomic bounds through DU conversion. The
permanent tests distinguish those bounds from physical primitives, cover strict
overflow rejection and retain source/marker continuation and closed-session PDF
output. An additional temporary CSS-core probe passed with nonzero left margins,
zero right margins, nested content origins, raw and resolved fractional edges,
and adjacent float32 receivers.

These are conservative width contracts, not a promise that every intrinsic
receiver fits arbitrary content. Signed margins, outside markers, overflowing
descendants of definite-width boxes and height still need physical fit checks.
Repeated outward conversion can widen a bound without changing frozen geometry.
The implementation adds no epsilon acceptance, rendering adjustment or second
layout path.

The documentation review corrected CSS-core godoc that described every
`IntrinsicWidths` value as a content width: the type also carries border-box
bounds. Public API docs, helper comments and the owner READMEs now distinguish
inward available widths, outward intrinsic bounds and nearest physical conversion.
The CSS README now links the implemented pagelayout bridge instead of describing
its wiring as future work. Tytui's READMEs state the visible-marker direction
restriction and link the fractional PDF regression. The earlier defect records
above now explicitly describe pre-fix behavior.

**Recommended next increment:** a small regression-only PR for the source-event
and discretionary-continuation gaps in the table above. Keep event affinity tests
in pagelayout and the mixed-breaker continuation test in the reusable paragraph
engine. Exercise marker-only progress, exact suffix/source coverage and immutable
output after closure. No new marker API or pagination behavior is needed.
The older TUI's list admission remains an optional experiment; RTL marker
placement and the other deferred marker forms remain separate scope decisions.

Fresh verification for this documentation review:

| Scope | Normal | Race |
| --- | --- | --- |
| `css-box-layout ./layout` | Pass | Pass |
| `pagelayout ./preparation/typography` | Pass | Pass |
| `tytui ./demo/... -run 'Fractional\|List\|Marker'` | Pass | Pass |

These runs used the installed checkouts, `-count=1 -timeout=90s`, and `-race`
for race checks. The extra coordinate probe ran separately through a temporary
Go overlay. The full normal/race/build/vet gate recorded in the implementation
section was not repeated for this documentation-only review. Production Go syntax
is unchanged; no fixture, replay control or proof was regenerated. Updated godoc
was rendered and checked; changed Go files are gofmt-clean, and edited Markdown
files passed local-link, code-fence and whitespace checks.
