# Whitespace: design and implementation plan

Status: **PRE-1–5 are implemented (2026-12-09)**: normal/pre source
processing, four-space tab expansion and exact mappings in `css-box-layout/text`;
fixed shaper-derived preserved spaces and no-wrap material in `khipu`, exposed
through typography paragraph input; scoped text overflow and separate allocation/content
bounds in CSS core fitting; detached preparation and final composition forwarding
in pagelayout. Public content loading and typography preparation now admit normal/pre,
with retained SVG/PDF evidence. Constrained dynamic content-height enumeration
remains normal-only. **TYPE-WS-01 remains
implemented (2026-12-08)** against unchanged WS-00 fixtures: source-backed LF,
blank-line assembly, bidi scopes, CSS isolate continuation and retained output.
The contract in section 3 is agreed;
the wider whitespace programme remains proposed. The agreed tab policy
(2026-12-09) is fixed expansion to four spaces; CSS tab-stop support is deferred.
The agreed `pre` target is unwrapped lines with visible horizontal text overflow;
its box-owned fitting permission, document forwarding and public admission are
implemented. Section 5 gives
the active five-PR sequence. This plan covers
pagelayout's source loading, immutable preparation,
finite fitting and page selection. Conceptual API names describe responsibilities,
not delivered interfaces. Section 7 lists the remaining decisions.

## 1. Objective and current boundary

Support CSS whitespace preservation without changing the source document,
restyling content in a receiving frame, or weakening exact continuation and
immutable-output contracts. A mode becomes supported only when extraction,
measurement, line breaking, assembly, fitting and frozen output agree.

The current boundary spans several packages:

| Component | Current behavior and limitation |
| --- | --- |
| `w3c-dom/style/textstyle` | Resolves all six whitespace keywords and the HTML `pre` hint before detachment. It describes policy; it does not transform text. Checked `tab-size` support is not required by the agreed fixed-expansion profile. |
| `pagelayout/content` | Audits authored/effective styles for `white-space:normal` and `pre`. Detached projection/extraction uses `text.PrepareInline`, normalized ancestry, fixed tab expansion and copied whitespace facts; owner-qualified overflow and separate bounds survive fitting and composition. Public loading admits the HTML pre hint and mixed normal/pre scopes; authored overflow controls remain rejected. |
| `css-box-layout` | Shares all six `text.WhiteSpace` values with mode-aware anonymous-box suppression. `text.PrepareInline` processes normal/pre and explicit four-space tab expansion with exact source maps; other processing modes fail. This does not provide preserved-space line layout. Finite structural fitting now supports explicit owner-qualified text overflow with separate allocation/content bounds; structural, atomic, marker and vertical checks remain strict. Build does not infer permission from CSS. Document forwarding and normal/pre admission are implemented in pagelayout. |
| `pagelayout/preparation/typography` | Independently admits normal/pre and validates exact-owner overflow permission during preflight. Its public path carries processed whitespace facts into neutral khipu policy, retains source/paint/atomic/events, and reports text bounds from frozen advances separately from allocation. |
| `typography` / `khipu` | Provide reusable shaping, measurement, line breaking, exact suffix fitting and freezing. Khipu retains LF as independent `KTHardBreak` knots through both breakers and freezing; typography supplies source-style blank-line struts and independent bidi scopes. Neutral `WhitespacePolicy` compiles preserved U+0020 to retained fixed advances and suppresses optional/discretionary boundaries. Typography carries it through assembly, coverage and continuation. Document projection and normal/pre admission are implemented. |

Active `<pre>` uses its HTML whitespace hint; an author `white-space:normal`
override removes preservation and text-overflow permission. Khipu retains leading,
repeated and terminal glyphless LF controls, with typography line-height and bidi
integration. Other whitespace modes remain rejected. The older tytui
`htmlinput`/`documentlayout` experiments retain their separate normal-only profiles;
the admitted route is pagelayout, exercised by `demo`.

This plan extends the content pipeline. The template catalog, frame geometry and
`pgtmpl serve` snapshot viewer do not perform content whitespace processing.
This document records tytui's cross-module integration design for that pipeline;
reusable behavior belongs in the owning libraries. Tytui needs no compatibility
updates.

## 2. Target profile and scope

The CSS mode semantics and current delivery scope are below. Our input profile
deliberately replaces CSS tab handling with the four-space rule following the table.

| Mode | Segment breaks | Spaces/tabs | Soft wrapping | Trailing spaces | Scope |
| --- | --- | --- | --- | --- | --- |
| `normal` | Collapse | Collapse | Yes | Remove | Existing baseline |
| `nowrap` | Collapse | Collapse | No | Remove | Planned no-wrap increment |
| `pre-line` | Preserve | Collapse | Yes | Remove | Optional increment; not required for `pre` |
| `pre` | Preserve | Preserve | No | Preserve | Implemented in PRE-5 |
| `pre-wrap` | Preserve | Preserve | Yes | CSS hanging rules | Deferred until further notice |
| `break-spaces` | Preserve | Preserve | Yes, including after preserved spaces | Retained for wrapping | Deferred until further notice |

**Segment breaks** are source-text newline sequences as defined by the document
language; for our decoded HTML input these are normally LF characters. They are
not paragraph boundaries or soft wraps introduced to fit a line. CSS decides
whether to collapse them as whitespace or preserve them as forced line breaks.

`pre-line` preserves source newlines while collapsing spaces/tabs and allowing
soft wrapping. `pre` additionally preserves spaces/tabs and disables soft
wrapping. They share the hard-break machinery, but implementing or admitting
`pre-line` is not a prerequisite for `pre`.

**Agreed tab policy (2026-12-09):** the intended route is Markdown → Hugo
preprocessing → HTML/CSS → TySE → PDF. Most tabs are expected to have been
expanded upstream. Replace every remaining U+0009 with exactly four U+0020
spaces during source processing, before bidi analysis and shaping. This applies
at any position, including after text and beside another tab; it does not advance
to a tab stop. In `pre`, all four spaces survive. Collapsing modes subsequently
apply their usual space-collapse rules, retaining current `normal` output.

This is an intentional application-profile departure from CSS, not a new CSS
default. `tab-size` does not control expansion; checked tab properties,
position-dependent tab metrics and tab-stop algorithms are deferred until further
notice. Existing property admission is unchanged by this planning decision.
Four spaces use the applicable source font/style; no monospace font or physical
column width is implied. Source maps retain the original one-byte tab occurrence.

**Agreed `pre` overflow policy (2026-12-09):** within an effective `pre` region,
only explicit line breaks end lines before EOF. Preserve indentation and trailing
spaces; suppress optional and discretionary wrapping even when a line is wider
than its containing box. Keep the actual line width and permit its horizontal
text overflow to be drawn. No automatic font shrinking or clipping is introduced.

The intended CSS effect is `white-space: pre; overflow: visible`, using
[CSS Overflow's visible behavior](https://www.w3.org/TR/css-overflow-3/#valdef-overflow-visible).
The allocated box width stays distinct from the extent of its contents. This
does not add the full CSS overflow property family, scrolling or clipping to the
loader. Section 4 specifies the limited, box-owned permission for finite fitting;
ordinary text, structural boxes and vertical fitting keep their existing checks.

This is a summary, not an algorithm. Use the
[CSS Text whitespace rules](https://www.w3.org/TR/css-text-3/#white-space-property),
[processing phases](https://www.w3.org/TR/css-text-3/#white-space-rules) and
[line-breaking details](https://www.w3.org/TR/css-text-3/#line-break-details)
to derive reviewed fixture expectations. Record the specification revision with
those fixtures. In particular, terminal breaks, hanging and atomic boundaries
need individual cases rather than inference from this table. The explicit tab
exception above takes precedence over CSS tab-sizing expectations.

Priority (2026-12-09): deliver `pre` through source processing, preserved spaces,
no-wrap operations and fixed tab expansion. `nowrap` can provide an early no-wrap gate;
`pre-line` is an optional smaller integration exercise, not a blocking delivery
gate. `pre-wrap`, `break-spaces` and their hanging/wrapping-space work packages
are postponed until explicitly resumed. Blank-line assembly and exact resumption
are already implemented below the CSS admission boundary.

Other profile limits remain: normal line height, current bidi/isolate support,
explicit none/manual hyphenation, supported block/inline/atomic structures and
current paint. `<br>`, general inline decorations, vertical writing, floats,
new wrapping properties and a browser UA stylesheet are separate extensions.
Enabling `<pre>` does not itself introduce monospace font selection or margins.

Current `normal` behavior is a regression baseline. Its collapsible character set
is the one in `css-box-layout/text.IsCollapsible`, not all Unicode whitespace.
Do not copy the broader separator normalization of a terminal experiment or use
`strings.Fields`. Any independently discovered standards correction to existing
normal processing needs explicit expectations and review.

## 3. Responsibilities and proposed data flow

| Owner | Required responsibility |
| --- | --- |
| `w3c-dom` | Retain existing whitespace/HTML semantics. No tab-property extension is needed for this profile; no font discovery or text transformation. |
| `css-box-layout/text` | Pure source-aware whitespace processing, with run modes, inline ancestry and atomic fences. Support the caller's explicit fixed tab expansion without redefining shared CSS defaults. Return processed bytes, complete mappings and line-policy facts. |
| `css-box-layout/layout` | Preserve mode-aware box generation and owner defaults. Distinguish allocated geometry from content bounds, and honor explicit box-owned horizontal text-overflow permission during paragraph selection and fragment composition. Keep vertical/structural bounds strict; hanging remains deferred. |
| `pagelayout/content` | Select the four-space input policy and initial `pre` overflow profile, build processing input from normalized provenance, project computed modes, preserve source identities, and publish copied neutral group data. Carry permission and bounds through final composition; maintain authored and effective profile checks. |
| `pagelayout/preparation/typography` | Translate detached CSS policy into neutral typography operations, convert units, validate the entire document before services, and map source coverage/events back from selected fragments. |
| `khipu` | Neutral wrapping, preserved-space and hard-break operations; common candidate metrics, intrinsic widths, both breakers, exact checkpoints and frozen advances. Expanded tabs arrive as ordinary spaces. No DOM or CSS-core imports. |
| `typography` | Carry those operations through paragraph preparation, shaping and bidi boundaries, line-height assembly and finite prefix selection. No tab-specific metric service or concrete font provider dependency. |
| `cords` / `uax` | Provide styled-paragraph construction and Unicode bidi resolution that preserve separator semantics and source coordinates. Typography coordinates their use; CSS adapters supply markup-derived isolate boundaries. |
| Root `pagelayout` | Preserve factual activation, span boundaries, progress, page rejection and deterministic search. Explicitly guard constrained exploration against newly admitted but unproven modes. |
| `extension`, `paint`, `paint/typography` | Preserve policy through exposed preparation/filling/extraction; inspect and paint selected frozen lines without text reconstruction or re-layout. |

The `cords` constructor now uses `bidi.Analyze`; consumers use
`Paragraph.BidiAnalysis()` and its original-input byte coordinates. Khipu
intersects shaping styles with `LogicalSegments()` and obtains independent
working levels from `Analysis.Line` for each selected line. Separators remain
source-bearing controls rather than shaping text. The obsolete `BidiLevels()`
accessor and retained markup callback are removed. CSS adapters close/reopen
external isolates at class-B boundaries without adding bytes; literal Unicode
controls follow uax scope semantics. No OpenType adapter or discovery change
is required; tests use pinned fonts.

### Source processing

PRE-1 implements `text.PrepareInline(InlineInput) (InlinePlan, error)`.
`InlineInput` contains decoded group `Source`, `Scopes` (parent indexes and
computed modes), `Runs` (source ranges and scope indexes), atomic U+FFFC offsets,
and an explicit tab policy. Scope zero retains owner defaults even for empty
input. Runs partition valid UTF-8 at scalar boundaries in structural order;
closed scopes cannot be reopened. Atomic interiors are separate input groups.
There are no DOM/style pointers, fonts, callbacks or mutable layout nodes.

`text.WhiteSpace` now owns the shared six-value mode domain; layout and direct
pagelayout/tytui consumers use it without compatibility aliases. The dependency
remains `layout` → `text`. Processing currently admits only normal/pre, regardless
of which modes construction recognizes. `NormalizeNormal` is a convenience entry
into this same engine, preserving current output and mapping conventions.

Run modes alone are insufficient: boundary wrapping can depend on the nearest
common ancestor. Preserve enough normalized source structure to derive that
policy before detachment; do not reconstruct ancestry from BoxID ordering.
Atomic interiors remain separate groups and routing boundaries remain fences.

`InlinePlan` owns its result slices and processed text. It retains copied scopes,
processed runs with first-contributor `InputRun`, `Preserve`/`Wrap` facts, projected
atomic offsets, and `WrapBoundary` permission at run/atomic joins. A disappearing
space or soft hyphen uses its containing scope; other joins use the nearest common
ancestor. Permission does not create Unicode opportunities, replace atomic-edge
Unicode rules, override LF or split shaping clusters. PRE-4 projects
these facts; existing document extraction does not yet project the new modes.

`Span.Kind` is empty for identity, `collapsed`, `omitted`, or `expanded` for a
one-tab/four-space association. Maps cover every decoded source byte. Identity
spans may cross run boundaries; callers intersect them with their original node
ranges. Non-identity spans are whole associations, not bytewise translations.
Collapsed output takes the first contributor's run while retaining all input
contributors in the span. No source character is invented for expanded output.

`ExpandTabsToFourSpaces` is explicit. The default `RejectPreservedTabs` keeps
normal collapse but rejects tabs in pre. Decoded CR, form feed, NEL, U+2028 and
U+2029 in pre are explicitly rejected for now; LF is retained. Normal's existing
CR/form-feed collapse and other-separator behavior remain unchanged. The processor
does not repeat HTML newline preprocessing or strip another initial `<pre>` LF.
`ProcessingError` retains source ranges where applicable and distinct wrapped
causes for malformed metadata, unsupported modes, tabs and separators; failures
publish a zero plan. See [the owning API guide](../../css-box-layout/text/README.md).

The processing result needs:

- Processed UTF-8 bytes and mappings for every contributing or omitted decoded
  source byte, including many-to-one transformations across nodes.
- Mode/policy ranges and resolved wrapping-boundary facts.
- Preserved LF bytes and their source/style context. Khipu derives explicit
  break items from these bytes; no duplicate input `Breaks` slice is required.
- Expansion mappings from each source tab to its four processed spaces, composed
  with any subsequent collapsing/omission. The spaces inherit the tab's source
  style and paint context. No tab occurrences or intervals enter typography.
- The source/style context needed to assemble a line even when it has no glyphs.

Collapse across adjacent nodes where required, including differently painted
runs. Preserve first-contributor styling for collapsed bytes and all contributors
in mappings. Do not trim each run independently. Separate preprocessing from
line-dependent trimming and deferred hanging. Keep `NormalizeNormal`
only if it remains a useful entry point into the same implementation; do not
maintain a parallel compatibility algorithm.

Extend `content.GroupInput` with detached whitespace data rather than encoding
policy in paint or overloading `AtomicOccurrence`/`GroupEvent`. Update every
copy, validation, extraction and inspection path together. An immutable prepared
group owns its copied plan; selected line edges belong to execution/frozen
results. Tab expansion happens once, independently of frame width. Prefer actual
U+0020 expansion so bidi, shaping and breaking share one processed text. Mapping
an expanded range back to its source must identify the original tab, not invent
four source bytes or consume the source occurrence four times.

### Typography operations

Keep elasticity, discardability and break eligibility independent. Fixed-width
glue alone is not sufficient to preserve indentation. PRE-2 adds
`ParagraphInput.Whitespace` / typography `Input.Whitespace`: checked
`khipu.WhitespacePolicy` ranges and optional join permissions, independent of
font/feature styles. Ranges and boundaries use processed paragraph UTF-8 bytes. Source-backed mandatory breaks follow the
agreed contract below; they do not require a separate force-override input API.
Neither no-wrap restrictions nor discretionary replacements may bypass them.
Never split an inseparable shaping cluster to honor a contradictory override.

Compile this policy during preparation: retained fixed-width spaces and prohibited
optional boundaries are ordinary prepared material to the breakers. The shaper
receives U+0020, not substitute characters. This is the intended semantic masking;
neither breaker needs CSS-mode branches. Keep source identity available for bidi,
coverage and metrics. In particular, relabeling glue as text must not accidentally
change trailing-space bidi treatment or which material shelters adjacent spaces
from trimming. Retained source glue now shelters adjacent spaces; zero-source
fill remains neutral. Preserved spaces always have `MinW == W == MaxW`,
calculated from summed shaper advances, with no nominal-width fallback. This
overrides resolver elasticity. Width may vary across fonts/sizes, but never
stretches or shrinks during fitting/freezing.
The document profile explicitly left-aligns every `pre` line, including RTL
(confirmed 2026-12-09). Short lines remain ragged-right and long lines can overflow
rightward. The adapter supplies zero left skip and zero paragraph-end fill,
plus a physical right skip with zero natural/minimum width and `fil` stretch.
It absorbs positive slack before finite interword glue, including normal inline
overrides. Layout and fitting/continuation share this owner policy. LF and EOF
termination have identical placement. Bidi glyph ordering remains
independent and unchanged. Fixed advances alone do not choose alignment; this
profile does not add CSS text-align or clipping support.

Explicit controls must survive even if a shaper emits no glyph. Conversely, do
not let a newline or tab become a visible missing-glyph box. Boundary processing,
bidi and shaping need a common source coordinate system; do not repair mismatches
by injecting characters. Preserve the existing style boundary and keep neutral
whitespace policy separate from font/feature and paint identity.

The agreed tab expansion requires no tab knot, font-dependent tab interval or
position-dependent candidate evaluator. Once source processing has substituted
the four spaces, use the same preservation, shaping and width rules as for
authored spaces. CSS-compliant [tab sizing](https://www.w3.org/TR/css-text-3/#tab-size-property)
is a separate deferred feature, not a prerequisite for `pre`.

For the deferred `pre-wrap`/`break-spaces` work, line results must distinguish
occupied/allocated width, fitting width and hanging extent where these differ.
Source whitespace need not have glyph ink. Carry
these facts to core fitting and paint; do not conceal overfull text by reporting
only the receiver width, or reject valid hanging solely because its advance
exceeds that width. The active `pre` policy already needs allocated geometry and
actual content bounds separately, but not CSS hanging semantics (section 4).

### Explicit line-break contract — implemented through typography

This contract settles source-backed breaks at the typography–khipu boundary.
A preserved newline becomes an explicit, source-bearing line-termination item
in khipu. It closes a line even when that line contains no glyphs. The khipu
representation and typography integration are implemented; this does not
enable a CSS whitespace mode.

#### Input and prepared representation

At paragraph input, retain each preserved HTML newline as LF (U+000A) in
`styled.Text`, with its existing style and paragraph-relative UTF-8 byte position.
CSS processing decides whether to collapse or preserve it before this boundary;
normal source newlines continue to collapse. HTML preprocessing and decoded
source mappings remain upstream responsibilities.

Khipu derives a typed control item during source analysis, independently of
glyph production. For source-backed breaks, the text already provides occurrence
identity; do not add a second `Breaks` slice carrying the same facts:

```text
Input:     "A\n\nB"
Prepared:  Text("A"), HardBreak([1,2)), HardBreak([2,3)), Text("B")
```

The implemented knot kind is `khipu.KTHardBreak`. Each item retains its
source range, has zero advance and no stretch/shrink, and is non-discardable.
Adjacent controls remain separate items. A break must not depend on attaching
a penalty to a preceding glyph-bearing knot, which might not exist. It is not
an atomic box, generated marker, paint attribute or page event.

#### Blank lines and EOF

Each explicit break closes the current line. Paragraph end closes remaining
material without inventing another empty line. With sufficient width, no other
material and no separate first-line minimum, the assembled line boxes are:

| Processed input | Assembled lines | Count |
| --- | --- | --- |
| `""` | None | 0 |
| `"A"` | `A` | 1 |
| `"\n"` | Blank | 1 |
| `"\nA"` | Blank, `A` | 2 |
| `"A\n"` | `A` | 1 |
| `"A\nB"` | `A`, `B` | 2 |
| `"A\n\nB"` | `A`, blank, `B` | 3 |
| `"\n\n"` | Blank, blank | 2 |
| `"A\n\n"` | `A`, blank | 2 |

A terminal control still terminates and is consumed by its line. It is not
dropped merely because EOF follows it. EOF/paragraph-fill bookkeeping must not
produce another assembled line. A soft wrap and an explicit break at the same
termination must not be counted twice: text exactly filling its measure followed
by one newline ends one line, without an extra blank line.

These are real line boxes even without ink. This distinction is consistent with
[CSS Inline Layout's phantom-line rules (18 December 2024)](https://www.w3.org/TR/2024/WD-css-inline-3-20241218/#phantom-line-boxes):
an otherwise empty line ending with a forced break is not suppressed as a phantom
line. The table is a contract for assembled output, not a count obtained by
splitting the source string or counting shaper emissions.

Typography supplies the paragraph strut and applicable source font/line-height
contributions, including the terminating control's source style. Do not borrow
the following visible character's style. The control requires no glyph coverage
lookup or missing-glyph diagnostic; font metrics needed for assembly remain
available through explicit services. No arbitrary minimum height is introduced.
If the assembly policy permits zero height, consuming a break still advances
logical material. Zero source-content advance does not imply zero target width,
zero skips or absent line geometry.

#### Breaking, source consumption and continuation

FirstFit, Knuth–Plass, intrinsic measurement and freezing must use the same
control interpretation. Mandatory controls cannot be bypassed by no-wrap policy
or a discretionary replacement. Forced lines may leave unused horizontal space;
a blank line cannot be infeasible solely because it has no stretchable material.

The break belongs to the line it terminates. Its processed source bytes are
included in that line's logical consumption exactly once. For `"A\n\nB"`, the
three lines consume `[0,2)`, `[2,3)` and `[3,4)` respectively. Original decoded
HTML ranges are recovered through the caller's existing processing maps.

Frozen output must identify explicit-break termination and retain the consumed
control's source range and line association, separately from glyph coverage.
Rendering draws no control glyph and uses retained geometry after preparation
has closed. Caller-owned source-event affinity must use these facts without
pretending the control produced glyph ink.

Selecting a complete line consumes its terminating break. Rejecting that line,
selecting no progress, or cancelling an uncommitted attempt consumes neither the
line nor the control. The existing knot-based checkpoint is continuation
authority: each consumed break advances it, including on a glyphless or valid
zero-height line. No separate break cursor or continuation protocol is needed.
After selecting the first line of `"A\n\nB"`, the next line still owns the second
break; accepting it later must neither repeat the first break nor skip the blank
line. Width changes may reflow only the unaccepted suffix and cannot change
accepted controls, source coverage or geometry.

#### Shaping and bidi ownership

Recognize controls before glyph coverage/fallback checks. A hard break separates
shaping spans; no ligature or inseparable shaped cluster may cross it. Keep the
control bytes in the common source coordinate system while omitting them from
glyph production. Preserve scalar, feature and byte origins across the gap;
neither synthetic characters nor silent source renumbering may repair it.

Bidi processing retains the separator's Unicode meaning. LF can delimit a
Unicode bidi paragraph within one DOM paragraph; a line break does not create
a DOM paragraph, page break or pagespan boundary. Do not universally rewrite
other Unicode separators to LF, since their bidi semantics can differ.
[CSS Writing Modes (30 July 2019)](https://www.w3.org/TR/2019/CR-css-writing-modes-4-20190730/#bidi-algo)
requires resolution over the appropriate bidi paragraphs and closure/reopening
of CSS-derived embeddings and isolates at their boundaries; literal Unicode
formatting controls retain their own Unicode behavior.

- CSS adapters retain inline ancestry and derive the required markup-boundary
  facts. Khipu does not reconstruct CSS ancestry.
- Typography coordinates paragraph construction and bidi resolution in the
  unchanged processed source coordinates, then supplies khipu with correct levels.
- `cords`/`uax` own the styled-paragraph and Unicode machinery. The current
  `ParagraphFromText` uses `bidi.Analyze` to resolve independent bidi scopes,
  without creating new layout paragraphs. Markup is evaluated only during
  construction and is not retained by the paragraph or frozen output.
- Khipu preserves controls through knotting, both breakers and freezing; it
  consumes the supplied bidi information without reinterpreting CSS policy.

Generated breaks such as `<br>` may later use the same internal termination
operation, with separately defined provenance. Their admission and input
representation, tabs, and other whitespace policies remain outside this settled
source-backed-break contract.

## 4. Pagelayout-specific invariants

### Positions, line assembly and page progress

Decoded source ranges, processed bytes, control occurrences and exact continuation
state remain distinct. A logical byte offset cannot resume layout by itself.
Leading, repeated and terminal breaks follow section 3: the terminating line
owns the control, and selection commits them together. Apply this also when a
frame ends beside a break or has no room for its next line. Preserve exact
checkpoints through a change in receiver width.

Distinguish empty text with no line, a break-produced blank line, preserved
space/tab content and atomic content. Use explicit line facts and owner defaults
for struts and margin-collapse permission. Do not count lines with `strings.Split`
or infer their existence from glyph count. Existing nonempty-whitespace assembly
is a starting point, not proof of all these cases.

Consumed source controls can constitute material progress without visible ink;
out-of-band events alone still cannot produce a page. A fitting failure or
cancelled enumeration consumes nothing. Preserve the existing progress rules for
zero-height material and prove that repeated empty choices cannot loop.

A preserved text newline is a line break, **not** `break-before:page` and not a
pagespan synchronization point. Existing forced page breaks and structural stops
retain their own provenance. Owning links on or beside omitted/preserved
whitespace need explicit coverage and affinity: activate only on actual placement,
not because a provisional trial passed their byte offset. Do not reorder channels.

### Horizontal overflow: allocated box and retained content

The initial document profile grants horizontal text-overflow permission to a
block owner with effective `white-space:pre`, including its anonymous inline
groups. Select this from resolved source style, not the HTML tag alone. An inline
`pre` span does not grant permission to its whole enclosing normal block. Nested
blocks own their own policy; the permission is not a blanket exception for their
borders, atomics, markers or unrelated descendants. General CSS overflow mapping
can extend this profile later.

Keep three facts distinct: the CSS allocated rectangle, the actual retained
content bounds, and the owning scope's permission. For a 400px content allocation
and a 520px line, retain both widths and report 120px of overflow. The code box
still occupies its prescribed width in surrounding layout. Include signed
positions and either horizontal edge in bounds. The agreed pre profile anchors
lines physically left; the general bounds contract still supports signed origins. Intrinsic measurement still reports the real unwrapped
content requirement, even though a definite or available-width block can accept
overflow. Do not cap intrinsic widths or hide content beyond the allocation.

Typography's existing `Trial.FitPrefixes` and `FitFragment` separate vertical
progress from horizontal overflow. Reuse this behavior. Khipu retains the real
line target, natural width and fit diagnostics; no artificial shrinking glue,
unbounded target width or new paragraph fitting protocol is needed.

PRE-3 implements CSS-core paragraph acceptance and fragment geometry checks;
PRE-4 implements pagelayout preparation and final composition forwarding. They
distinguish permitted text overflow from structural failure.
Carry copied, source-qualified permission and both geometry facts through
selection, continuation and composition. Aggregate the overflow for diagnostics
and paint without turning it back into a width rejection at an ancestor.
Checking only the first callback or overwriting its extent with the target width
would lose this distinction. Whole-scope `Complete` mode and deferred vertical
bounds are not substitutes: finite height and ordinary continuation still apply.

Finite/nonnegative extent validation, exact unit conversion, vertical fit and
unpermitted horizontal bounds remain strict. Overflow permission is not a
rounding tolerance or permission to place an oversized structural box. A line
taller than the available height still makes no progress. Existing normal and
standalone `nowrap` fitting policies remain unchanged.

Painting uses the frozen glyph positions and original transforms, allowing the
permitted content outside its allocated box. Preserve out-of-box source coverage
and paint spans; do not crop proofs to the allocation. Clipping is a later
rendering decision, independent of wrapping. No new pagination algorithm,
page-break policy, loss penalty or dynamic-height admission is part of this work.

### Preparation reuse and lifetime

Validate ranges, occurrences and supported policies for the whole document
before font/shaping work. Preserve all-or-nothing publication, reverse cleanup,
original error causes, copied inputs and matching preparation/session identities.
New errors need source ranges and the existing stage context, not parsed prose.

Reuse base preparation for measurement and fitting. At a new width, fit
unconsumed suffix lines afresh while retaining consumed atomics and
exact discretionary carry. A frozen fragment must contain its selected advances,
line facts, coverage and paint joins; rendering after session close cannot query
the transformer or shaper. Fixed tab expansion is never repeated on refitting.
Borrowed fonts retain their existing
lifetime requirement.

### Constrained pagination

The content-height enumerator currently admits a bounded flat ASCII family.
Its text check alone will not exclude preserved newlines or tabs, which are also
ASCII. Before opening any content profile gate, add an explicit effective
whitespace/policy guard to `constrainedEnumeration.validateMaterial`.

Recommended scope: support the new modes first in direct layout/fitting and
ordinary fixed-template pagination. Keep dynamic content-height exploration on
its proven normal profile until a separate extension updates ceiling coverage,
the independent scalar/exhaustive reference, final refitting, activation proofs
and work counts. Do not assume ASCII or a single source paragraph makes the old
enumeration proof sufficient. Rejection must occur before exploratory backend
work, with an unsupported-family error rather than a misleading `NoFit`.

## 5. Work packages and delivery gates

WS-00's explicit-line-break fixture slice, KHIPU-WS-01's source-backed LF
portion and TYPE-WS-01 are **complete (2026-12-08)**. PRE-1's normal/pre
processing/mappings, PRE-2 preserved-space/no-wrap typesetting and PRE-3 scoped
text-overflow fitting are **complete (2026-12-09)**, as is PRE-4 document
projection/composition forwarding and PRE-5 normal/pre admission and proofs.
Deferred-mode processing remains pending.
The explicit line-break design in section 3 is settled; the later work must
realize and verify it. Each package includes focused tests and affected API
documentation. Sibling changes are part of the relevant package, not an assumption
that they will appear independently.

### Active PR sequence for `pre` (2026-12-09)

**PRE-1–5 are implemented.** This sequence replaces the earlier three-part
outline by separating core overflow fitting from document integration and final
admission. The existing WS identifiers below remain responsibility/reference
labels. Dedicated CSS tab-property/positioning work remains deferred. Git,
commits and PR publication are handled by the user.

| PR | Main owners | Deliverable | Admission |
| --- | --- | --- | --- |
| PRE-1 — implemented | `css-box-layout/text`, direct mode-type consumers | Source processing, fixed tab expansion and exact mappings | Closed |
| PRE-2 — implemented | `khipu`, `typography` | Retained spaces and no-wrap prepared material | Closed |
| PRE-3 — implemented | `css-box-layout/layout` | Box-owned overflow permission and distinct allocation/content bounds | Closed |
| PRE-4 — implemented | `pagelayout/content`, `preparation/typography`, composition/extension paths | Detached projection and permission through the full fitting path | Closed |
| PRE-5 — implemented | `pagelayout` loader/preflight, paint/proofs and documentation | Admit normal/pre and demonstrate retained visible overflow | Normal/pre open; other modes closed |

#### PRE-1 — Process source text and retain correspondence

**Implemented (2026-12-09).** Maps to WS-00's active processing fixtures and
BOX-WS-01. The delivered contract is described in section 3 and the owning
`text` package guide. Reusable implementation and tests live in css-box-layout;
pagelayout adds an HTML-processing/profile integration test. Tytui's only code
change is the direct mode-constant migration. No loader/preparation gate opened.

Evidence: `TestPrepareInlineExactMappings`, `TestPrepareInlineMixedOwnership`,
`TestPrepareInlineForcedEdgesAndAtomics`, `TestPrepareInlineRejectsBeforePublication`
and `TestPrepareInlineDetachedAndConcurrent` pin text/maps, first-contributor
ownership, preservation/wrapping facts, ancestry, atomics, located errors and
independent results. Existing mode-aware box-generation tests use the shared type.
Pagelayout's source-processing regression proves literal CRLF and initial-LF
preprocessing happen once, preserving the remaining leading LF and exact tab/UTF-8
maps across inline nodes. PRE-5 renamed it `TestPreSourceProcessingThroughAdmission`
and added public extraction checks; its independent text/map controls and the
normal override remain unchanged.

Verification (2026-12-09): focused regressions and full installed
`go test ./... -count=1 -timeout=180s` and
`go test -race ./... -count=1 -timeout=300s` pass in `css-box-layout`, `pagelayout`
and `tytui`. All three also pass `go build ./...` and `go vet ./...` with existing
local dependency wiring. Staged changes were checked with Go overlays before
installation; installed files were baseline/content hash-verified and the full
suites ran without overlays. WS-00 fixtures, document SVG controls and replay
controls were not regenerated. Git was not used.

#### PRE-2 — Compile preserved spaces and no-wrap boundaries

**Implemented (2026-12-09).** Khipu owns the neutral `WhitespacePolicy` on
`ParagraphInput`; typography exposes the same contract on `paragraph.Input`.
Ordered, disjoint `WhitespaceRange` values independently set `PreserveSpaces`
and `NoWrap`. Uncovered bytes retain ordinary behavior. `WrapBoundary` permits
or prohibits optional wrapping at a caller-resolved join; permission restores
only an existing Unicode/atomic opportunity. All offsets are checked scalar
boundaries in processed paragraph UTF-8 bytes. Preparation consumes the slices;
retained material owns its compiled facts. No CSS types enter khipu.

Preserved U+0020 stays real source/shaper input. Summed shaper advances become
fixed `MinW == W == MaxW`, including zero advances, with no nominal metric
lookup or fallback. Space material remains `KTGlue` for bidi L1 and coverage;
non-discardable source glue now shelters adjacent spaces in the common trimming
classification. Zero-source fill stays neutral. Policy changes do not split
shaping runs/clusters; an indivisible whitespace cluster containing a preserved
space is retained and fixed as a whole. Long knot candidates split structurally
at cluster boundaries before the source-length limit, without permitting a break.

No-wrap masks optional Unicode/atomic boundaries after the original policy is
resolved, including punctuation and CJK. It suppresses manual replacements before
shaping and automatic discovery for entirely prohibited words. Mixed-word manual
measurement counts only eligible positions. Source soft hyphens remain available
for no-break shaping context and source consumption. LF, blank lines, terminal
EOF semantics and explicit source boundaries are unchanged.

Typography forwards the policy during preparation. Existing assembly retains
space-only source font metrics, full line heights and `SpaceCoverage`; LF stays
outside rendered coverage. Exact overflow, changed-width checkpoint continuation
and service-free equal-width refitting use the shared prepared/frozen paths.
Rendering still consumes retained geometry and separate paint. No loader,
document preflight, projection or overflow-permission gate changed.

Evidence: khipu's `TestPreservedSpacesBothBreakers`,
`TestPreservedSpacesAtomicAndMixedPermissions`,
`TestNoWrapFiltersIndividualDiscretionaries`,
`TestPreservedZeroAdvanceAndExactOverflow`, `TestWhitespacePolicyValidationAndPermissions`
and `TestRetainedSourceGlueSheltersSpaces` cover both breakers, repeated anchors
with non-nominal space advances, leading/trailing/space-only lines, zero advances,
one-DU overflow, mixed permissions, atomics, RTL, intrinsic widths and continuation.
`TestPreservedLongSpaceSequence` checks source spans beyond one knot's length
capacity; `TestWhitespacePolicyAfterAtomicOverrides` pins edge-policy precedence.
Typography's `TestPreservedExplicitBreakFixtures`,
`TestPreservedSpaceMetricsAndMixedRanges`,
`TestPreservedSpacesContinuationRefitAndCoverage` and
`TestPreservedRealFontRetainedRendering` add unchanged WS-00 fixtures, source
struts/coverage, retained prefix reuse and pinned-font Hebrew/L1/paint/lifetime proofs.

Verification (2026-12-09): full installed `go test ./... -count=1 -timeout=180s`
and `go test -race ./... -count=1 -timeout=300s` pass in `khipu`, `typography`,
`pagelayout`, `css-box-layout` and `tytui`. All five also pass `go build ./...`
and `go vet ./...`. These include the unchanged closed-admission, normal
whitespace, document proof and replay regressions. Go formatting is checked.
Sibling changes were tested with overlays before installation; original/staged
hashes were checked when installing, and full verification used the installed
files without overlays. No WS-00, SVG or replay control was regenerated. Git
was not used.

#### PRE-3 — Permit scoped text overflow in CSS core fitting

**Implemented (2026-12-09); admission stayed closed in this step and opened in PRE-5.**

`LayoutNode.AllowTextOverflow` is an explicit, default-false policy on an exact
normalized non-replaced block owner. It applies only to its direct inline group;
nested/anonymous block owners need their own setting. Build never infers it from
`white-space` or tags. `InlineRequest`/`ParagraphFitRequest` expose the policy.

Paragraph services report allocated `Extent` separately from optional signed
`TextBounds` (nil uses the allocation rectangle). Bounds include preserved-space
layout, not ink, and must be finite, nonnegative in size and inside allocated
height. Core copies the report before the callback resumes. A 400px allocation
can retain a 520px line without resizing its box; intrinsic requirements remain
520px. Permission never excuses oversized allocation, boxes, atomics or markers.

`ParagraphFragment` retains bounds and owner permission, including in completed
atomic interiors. Selected replay and block/paragraph continuation preserve them.
`FitAlternative.AllocationBounds()` and `ContentBounds()` provide detached,
receiver-relative rectangles, rounded outwards; content unions physical material
with actual text at either edge. `Extent()` continues to describe allocation
advance. Ancestors do not re-reject permitted text. Completion and deferred
vertical composition keep their existing separate meanings.

Focused core regressions cover signed left/right overflow, sub-DU excess,
owner isolation, anonymous paragraph scopes, nested edges/negative margins,
too-tall lines, unrelated wide siblings, oversized atomics/markers, true intrinsic
widths, rejection/retry, changed-width continuation, copied callback/replay state,
invalid bounds and concurrent fits. Existing document profile guards remain active.

Verification passed (2026-12-09) in `css-box-layout`, `pagelayout` and `tytui`:
`go test ./... -count=1 -timeout=300s`,
`go test -race ./... -count=1 -timeout=360s`, `go build ./...` and `go vet ./...`.
Document admission/profile regressions, retained proofs and replay controls passed
without regeneration. PRE-4 now carries this permission and both bounds through
document projection and composition; PRE-5 has opened normal/pre admission.

#### PRE-4 — Wire preparation and final composition with gates closed

**Implemented (2026-12-09); admission stayed closed in this step and opened in PRE-5.**

Content projects resolved whitespace modes and selects overflow permission from
exact normalized block-owner context, including anonymous blocks. Extraction
uses core `PrepareInline` with normalized inline ancestry and atomic identities.
`GroupInput.Whitespace` retains independent scopes/runs/join permissions; copy,
validation, preparation inspection and frozen output preserve them. Expanded tabs
map four output spaces to one decoded source byte. Processing errors retain the
responsible source range; paint stays separate from typesetter input.

The typography bridge maps these facts to `khipu.WhitespacePolicy` for paragraph
preparation. Height fitting reuses Trial/FitPrefixes and existing first-fit suffix
continuation. Permitted text reports frozen advance bounds separately from receiver
allocation, without font queries or reshaping. Generated markers and atomics keep
strict physical geometry. Whole-layout inspection, frozen fit results, extension
Fill and detached scopes retain both bounds and exact owner permission.

Final composition checks structural/atomic/marker and vertical bounds while
allowing only scoped horizontal text overflow. It restores each exact owner's
allocation and unpermitted text-width checks, including inside completed atomics;
`Complete` is not a fit certificate. Individual fragment bounds are rebuilt from
translated retained geometry and standalone margin envelopes before outward
rounding. Aggregate bounds use the composed margin geometry without adding those
standalone margins again. Preserved spaces and LF count
as source-event material; LF events use the terminating line's retained HardBreak
range without inventing glyph coverage. Constrained dynamic-height enumeration
rejects non-normal effective scopes/runs and overflow permission before exploration.

Focused regressions cover mixed/anonymous owner projection, expanded source maps,
LF event ownership, nested atomics, no-room/retry, changed-width continuation,
extension paragraph extraction, independent inspection, post-close composition
and real-font retained rendering with preparation services sealed. Public loader
and backend preflight guards stayed closed in PRE-4; PRE-5 now exercises these
fixtures through public loading, without a configurable bypass.

The composition review's two defects are fixed: completion followed by composition
cannot bypass a narrower owner's width, and fractional translation cannot make
individual fragment bounds smaller than their retained material.
`TestPRE4CompositionChecksExactOwnerAfterCompletion` compares finite acceptance
with completion/composition for exact fits, signed/sub-DU excess, pre permission,
strict allocation and normal/pre nested atomic owners.
`TestPRE4CompositionRebuildsFractionalBounds` checks direct/nested fractional
padding, signed text, negative margins, unchanged inputs and stable recomposition
after session closure. `TestCompositionRejectsCompletedLocalOverflowRealFont`
exercises the admitted normal-source path with a pinned font, including an atomic
interior and detached source/paint inspection with preparation services sealed.
These regressions originally kept admission closed; PRE-5 adds the complete pre
source-to-render proof.

Verification passed (2026-12-09) in `pagelayout`, `tytui` and `css-box-layout`:
`go test ./... -count=1 -timeout=300s`,
`go test -race ./... -count=1 -timeout=360s`, `go build ./...` and `go vet ./...`.
The focused PRE-4 tests also passed independently, including the composition
hardening regressions. No existing SVG/replay control was regenerated.
PRE-5 subsequently opened public `pre` admission and added reviewed visual controls;
deferred modes and dynamic content-height admission remain outside these changes.

#### PRE-5 — Admit `pre` and publish visual evidence

**Status: complete (2026-12-09).** Public `content.Load` and typography
`Preflight`/`PrepareGroup` now admit normal/pre together. No bypass or loader
option is needed. The earlier private preparation wrapper was removed, and
PRE-4 fixtures now use real admitted HTML. The document bridge still selects
FirstFit; PRE-2's owning-library regressions cover both breakers.

| Authored/effective case | Admitted behavior |
| --- | --- |
| HTML `pre` hint or explicit/inherited `white-space:pre` | Preserve LF and fixed shaper-derived spaces; expand each tab to four spaces; no optional/discretionary wrap. Physically left-align lines, including RTL, independently of LF/EOF. |
| Inside marker owned by pre | Suppress the generated gap's soft break via copied `LeadingBox.NoWrapAfter`; an inline normal override cannot reopen it. Source LF and strict marker bounds remain unchanged. |
| Inherited highlighting spans | Preserve text/ancestry and separate paint spans; no paint-driven shaping boundary. |
| Normal inline span in a pre block | Normal collapse/wrapping within that scope; owner remains pre. |
| Pre inline span in a normal block | Preserve that span, but do not grant the normal owner text-overflow permission. |
| Nested blocks/atomic interiors | Resolve each actual owner independently; normal descendants and all structural/atomic bounds remain strict. |
| `white-space:normal` overriding the HTML hint | Collapse normally and remove the owner's automatic overflow permission. |
| Other whitespace modes, `tab-size`, authored `overflow`, `overflow-x`, `overflow-y` | Located rejection, including `overflow:visible`; the application profile supplies visible text overflow without exposing CSS overflow control. |
| Constrained dynamic content-height enumeration | Still normal-only; reject pre owners and inline scopes before exploratory backend calls. |

Public-path regressions pin four-space source mappings, mixed scopes, blank-line
source events, terminal LF consumption, changed-width continuation, source ranges
on unsupported separators, strict normal-owner fitting, and an RTL isolate
continuing across LF. Intrinsic measurement and refitting share preparation;
retained proofs render after session closure with preparation services sealed.

Tytui's [pre fixture](../demo/testdata/pre/README.md) contains a highlighted listing
with indentation, tabs, leading/interior blank lines, trailing spaces and an
overlong line. The 650px and 180px allocations produce the same six lines and
retained glyph identities, positions and colors. `demo.RenderPreSVG` closes the
session before building outlines; the existing `demo.RenderPDF` path closes it
before capture. New SVG controls are checked against numeric geometry/source
assertions and PDF glyph records. Existing normal/replay controls are unchanged.
SVG viewports include overflow; PDF media stay explicitly finite at 800×340px
(600×255bp), with overflow beyond the narrow frame but inside the page. Both PDFs
were rendered with Poppler and visually inspected. No font is inferred from `pre`:
the fixture explicitly selects Gentium Plus, demonstrating fixed proportional
space advances rather than assumed monospace columns.

Verification passed (2026-12-09) with installed files, without overlays, in
`pagelayout`, `css-box-layout` and `tytui`: `go test ./... -count=1 -timeout=300s`,
`go test -race ./... -count=1 -timeout=360s`, `go build ./...` and `go vet ./...`.
Focused admission/continuation/proof tests also pass; changed Go files are
formatted. No new pagination, clipping or deferred-mode implementation is included.

PRE-5 review hardening (2026-12-09): generated-prefix wrapping and RTL alignment
are fixed in their owning layers. Khipu compiles copied `LeadingBox.NoWrapAfter`
into ordinary immutable material; typography forwards the neutral flag, and
pagelayout selects it from the actual owner. Intrinsic widths include an unbroken
prefix and consumed prefixes do not affect suffix minima. Default normal markers
still support zero-byte prefix progress. Mandatory LF always remains available.

The RTL correction is a document policy using existing khipu configuration:
pre owners use zero `ParFillSkip` and left skip, plus a stretchable physical right
skip. This prevents EOF fill from shifting RTL text when otherwise identical
LF-ended lines stay left, while keeping normal inline spans ragged-right too.
No renderer translation, reshaping or new general alignment API is involved.
Normal owners and khipu's default fill policy remain unchanged.

Regressions cover both breakers, generated-only/blank/source lines, first-run
whitespace overrides, intrinsic widths, strict marker bounds, exact source and
changed-width continuation. Pinned Noto Sans Hebrew exercises distinct RTL letters,
LF versus EOF, leading/interior blank lines, source-byte visual order, physical-left
origins, colors and suffix glyph equality after services close. Tytui compares
retained RTL SVG/PDF positions at fitting and overflowing widths. Existing LTR
SVG/replay controls were unchanged by this initial hardening; the mixed-mode
follow-up below adjusts only SVG line guides.

Hardening verification passed (2026-12-09) against the installed sibling
checkouts, without overlays, in `khipu`, `typography`, `pagelayout`,
`css-box-layout` and `tytui`: full `go test ./... -count=1 -timeout=300s` and
`go test -race ./... -count=1 -timeout=360s`, plus `go build ./...` and
`go vet ./...`. All changed Go files are formatted.

Mixed-mode alignment follow-up (2026-12-09): zeroing both side skips allowed
normal-whitespace spans inside pre owners to absorb spare width in their spaces.
Pagelayout now shares the existing physical right-skip policy between whole
layout and finite fitting/continuation. Preserved spaces remain fixed; normal
spans still collapse and wrap, and normal owners retain their previous policy.
Frozen line widths include realized right slack; text bounds contain only source
advances. No renderer alignment correction or new library API is introduced.

Pinned Latin/Hebrew regressions compare mixed-mode glyphs with all-pre natural
advances at 100px and 180px, for LF and EOF, whole layout and fitting, and a
changed-width suffix. They retain source/paint and accepted prefix geometry
after session closure, check separate allocation/text bounds, and verify normal
inline wrapping and fixed-pre overflow. The pre SVG controls' baseline guides
now include the physical right skip; their glyph paths, positions, paint and
viewports remain unchanged. Other controls and replay are unchanged.

Follow-up verification passed (2026-12-09), using installed sibling checkouts
without overlays, in `pagelayout`, `tytui`, `typography`, `khipu` and
`css-box-layout`: full `go test ./... -count=1 -timeout=300s` and
`go test -race ./... -count=1 -timeout=360s`, plus `go build ./...` and
`go vet ./...`. The new regressions first failed against the original policy;
the corrected policy and updated proof assertions pass. All changed Go files
are formatted.

PreProof coordinate follow-up (2026-12-09): tytui now translates retained local
text bounds into the receiving rectangle's coordinates, matching allocation,
glyph and line placement. Both diagnostic bounds use float64 CSS pixels;
outline/SVG coordinates use the same origin in big points. This preserves the
sum of fractional used origins and local offsets without another float32
narrowing. Source advances remain distinct from ink and right-skip slack.
Focused regressions cover padded and nested owners, signed margins, visible
overflow, blank lines, fractional placement and nonzero local text offsets.
The correction changes metadata only; existing SVG controls are unchanged.
Verification passed (2026-12-09) in tytui: the focused pre proof tests, full
`go test ./... -count=1 -timeout=300s` and
`go test -race ./... -count=1 -timeout=360s`, `go build ./...` and
`go vet ./...`. The origin regressions failed before the correction. No sibling
module changes or control regeneration were needed.

For every PR, run focused owner regressions, full normal/race suites and build/vet
in changed owning modules, plus affected dependent integration suites using local
replacements. PRE-5 verifies the complete CSS core → typography → pagelayout
path and tytui's existing normal/replay suites. No network font discovery, new
pagination features or implementation of deferred whitespace modes is required.

### WS-00 — Contract fixtures and decisions

Prerequisites: none.

**Status: explicit-break fixtures complete; broader whitespace decisions and
fixtures remain open.** WS-00 did not change admission; PRE-5 subsequently opened normal/pre.

Delivered evidence is kept with its owning package:

| Owner | Fixtures and executable checks |
| --- | --- |
| `pagelayout/content` | `testdata/whitespace/explicit-lines.html` and `expected.json`: nine agreed line-table inputs, UTF-8 bytes and adjacent controls from different inline nodes. `TestWhitespaceExplicitBreakInputs` checks decoded source/control positions; `TestWhitespaceNormalSourceMaps` checks actual normal-mode text and exact identity/collapsed/omitted mappings. `TestWhitespaceLoaderAdmitsPreOnly` now checks normal/pre admission, located rejection of deferred modes, the HTML pre hint and an explicit normal override. |
| `khipu` | `TestExplicitBreakSourceBoundaries`: neutral LF cases with explicit byte/scalar endpoints and mandatory penalties, including leading/repeated/terminal controls and no synthetic EOF entry. `TestPublicKnottingMandatoryBreakPolicy` now accepts LF independently of shaper output and still rejects unsupported non-LF cluster crossings. KHIPU-WS-01 below adds executable horizontal-layout/continuation checks against the unchanged WS-00 data. |
| `typography/glyphing/paragraph` | `testdata/whitespace/explicit-breaks.json`: reviewed target line consumption/control ranges and independent continuation attempts. `TestExplicitBreakContractFixtures` and `TestExplicitBreakContinuationFixtures` validate that data; `TestWhitespaceEmptyAndEOFBaseline` executes the already-supported empty/non-control cases with both breakers. |

The target fixtures cover blank lines, terminal consumption without an extra
EOF line, exact-width termination, multibyte offsets, accepting consecutive
controls separately, no-room/rejected/cancelled attempts, changed receiver width
and valid zero-height logical progress. Their font-free model separates a
five-unit visible advance from a ten-unit strut; zero height is explicit. They
are not pinned-font geometry or runtime output snapshots. The changed-width
suffix still fits both measures; different soft-wrap results remain a later gate.

Fixture validation alone is not proof that blank-line layout or continuation
works. KHIPU-WS-01 now compares these targets with actual frozen controls and
retained checkpoints for both breakers. TYPE-WS-01 now adds assembled line heights,
source-style metrics, bidi and lifetime checks. Byte offsets in fixture
ledgers describe observations, not resumption authority. Tests do not skip a
failing runtime assertion or substitute LF glyphs to claim support.

Verification (2026-12-08): full normal and race suites
(`go test ./... -count=1 -timeout=180s`, with and without `-race`),
`go build ./...` and `go vet ./...` pass in `pagelayout`, `typography` and
`khipu`. The exact staged additions were checked through Go's overlay support;
installed files were hash-verified. Only tests, fixtures and documentation changed.

Still to do for the broader WS-00 scope:

Settle the remaining blocking decisions in section 7. Extend the existing HTML
and neutral corpora with the other mode boundaries, tabs, separator processing,
mixed inline/atomic structures and horizontal overflow outcomes. Keep their
expected results independent of the implementation, font-free metric expectations
separate from pinned-font geometry, and current normal snapshots intact.

Acceptance: each requested mode has positive, boundary and rejection cases; the
delivery gates have named tests. Tests do not generate their own expectations.
This package does not broaden the loader profile.

### DOM-WS-01 — Checked source properties

**Status: deferred until further notice (2026-12-09).** Checked `tab-size`
grammar, computed values and inheritance are not needed for fixed expansion.
Revisit this package only if CSS tab sizing is explicitly resumed. Existing
whitespace properties and HTML `pre` hints remain in use.

### BOX-WS-01 — Pure processing and structural input

**Status: active normal/pre processing scope implemented by PRE-1 (2026-12-09).**
Section 3 describes the delivered `text.PrepareInline` contract and shared
`text.WhiteSpace` domain. Exact source maps, first-contributor ownership,
normal/pre mixtures, normalized ancestry, atomic fences and optional-boundary
permission are tested without fonts or mutable layout nodes. Existing
mode-dependent box suppression and owner inheritance retain their regressions.

Four-space tab expansion is caller-selected and happens once. The processor
preserves LF; unsupported preserved separators fail with original source ranges.
Normal processing remains the existing baseline. HTML preprocessing is checked
separately by the pagelayout integration test. There is no `layout.TabSize`, tab
interval or typography tab service. Extracting these richer inputs from actual
document groups is implemented in PRE-4; other processing modes stay explicitly
unsupported.

### KHIPU-WS-01 — Preservation and boundary operations

Prerequisite: WS-00's neutral control contract; coordinate with BOX-WS-01.

**Status: LF complete (2026-12-08); preserved fixed spaces and no-wrap
complete in PRE-2 (2026-12-09).** Other separator/generated-control semantics
remain open.
No loader or typography admission check changed.

- `KTHardBreak` carries the LF's original byte/scalar range, zero fixed width,
  a mandatory penalty and no discardable flag. It is independent of glyphs and
  atomics. Preparation excludes LF before khipu's style/font resolution and
  shaping, retaining original feature domains and scalar anchors on either side.
- A terminal source LF supplies the final boundary without generated fill or an
  extra EOF line. A later silent source run still has its own EOF boundary.
  Empty input retains khipu's established EOF bookkeeping; suppression of the
  empty assembled vlist stays in typography.
- FirstFit and Knuth–Plass retain every control. KP accepts short LF-terminated
  lines without requiring stretch or emergency fallback; genuinely overfull
  geometry retains existing policy. Intrinsic measurement honors the same
  mandatory partitions. Controls cannot be erased by atomic boundary overrides
  or crossed by a selected discretionary.
- `FrozenLine.HardBreak` retains the terminating source range, separate from
  glyph coverage. Each control also remains a `FrozenKnot`; `CopyText` returns
  false. Non-painting controls attach at paragraph inline-end. Existing exact
  knot checkpoints advance past each accepted LF, including blank lines;
  changed-width trials keep the accepted prefix geometry intact.

`khipu/testdata/whitespace/explicit-breaks.json` is an unchanged copy of the
reviewed WS-00 data. `TestHardBreakFixturesBothBreakers` executes horizontal line
counts, source/control ranges, glyph exclusion and intrinsic widths.
`TestHardBreakFixtureContinuations` checks the source ledger using actual
checkpoints and FirstFit suffix trials from either breaker's prefix. Additional
`TestHardBreak*` regressions cover feature origins, silent suffixes, supplied RTL
levels, adjacent atomics/zero advances, manual discretionaries, changed soft
wrapping, cancellation and atomic failure/retry. The prior RTL visual fixture
now includes the explicit zero-width LF knot; visible glyph order is unchanged.

These are khipu-level results. TYPE-WS-01 below adds fixture height budgets,
blank-line struts, control-source metrics, glyphing coverage fences and
bidi-scope/isolate construction. Khipu consumes paragraph analysis; it does not
reconstruct CSS ancestry.

Verification (2026-12-08): full `go test ./... -count=1 -timeout=180s`,
`go test -race ./... -count=1 -timeout=240s`, `go build ./...` and `go vet ./...`
pass in `khipu`, `typography` and `pagelayout`. This includes the normal source-map
and closed-loader-profile regressions. Staged changes were checked with Go's
overlay support and installed with baseline/content hash checks; WS-00 expected
data was not regenerated. Production changes are confined to khipu.

PRE-2 above completes the preserved-space/no-wrap portion through the same
shared preparation, discovery, trimming, measurement and freezing paths. Both
breakers agree on permitted boundaries without requiring identical optional
choices. Remaining work concerns deferred separators/modes and document
projection/admission, not LF or fixed preserved-space material.

### TYPE-WS-01 — Paragraph integration and blank lines

Prerequisite: KHIPU-WS-01's explicit-break portion.

**Status: complete (2026-12-08). Loader and preparation profiles stayed normal-only
in this step; PRE-5 subsequently admitted pre.**

- `glyphing` recognizes LF before nominal coverage or fallback, retains its
  mapped source face for metrics, and fences script/discretionary inheritance.
  Khipu keeps the source control out of shaping. Byte/scalar/feature origins are
  unchanged; no LF glyph or synthetic source character is introduced.
- `cords`/`uax` provide immutable aggregate analysis. Khipu and typography now use
  `BidiAnalysis()`, including per-line working levels in original input
  coordinates. LF separates Unicode bidi scopes within one layout paragraph;
  it does not create DOM paragraphs. Khipu retains its existing trailing-glue
  L1 policy; this step does not introduce broader separator admission or a new
  full-L1 implementation in khipu.
- `cords` removes `BidiLevels()` and its callback retention. Paragraphs snapshot
  their persistent Text handle; frozen results keep neither the caller's markup
  closure nor typography's working preparation alive.
- Migration exposed a uax neutral-context defect: an isolate at byte zero could
  pull the following outer space into LTR ordering inside an RTL paragraph.
  The owning parser now retains the enclosing sequence's context when reducing
  an isolate to a neutral. Upstream tests cover external/literal controls,
  later scopes and nesting; tytui's existing glyph-position expectations remain
  unchanged.
- CSS adapters in `pagelayout/preparation/typography` and `tytui/htmlinput` close
  and reopen external isolates at class-B boundaries. Blank/separator-only
  portions need no markup. Source bytes and literal Unicode controls are
  unchanged. Coincident nested boundaries, including coincidences introduced
  by continuation, still fail explicitly before font/shaper work.
- Existing CSS assembly already includes terminating-source metrics. Tests now
  prove source-font and per-run line-height contributions for blank lines,
  distinct zero-height lines, terminal LF without another EOF line, and no
  line box for empty input. Existing CSS inline facts correctly prevent margin
  collapse for blank lines, even at zero height; no core extension was needed.
- `FrozenLine.HardBreak` and logical line ranges retain control consumption.
  Glyph/space coverage excludes LF. Exact checkpoints and geometry-only prefix
  refitting preserve pending blank lines, rejection and changed-width suffixes.
  Caller source-event activation at controls remains WS-01 work; it is not
  inferred from glyph coverage.

Evidence: unchanged WS-00 JSON runs through actual assembly and fitting for
both breakers; assembly also runs in both base directions. Focused tests cover
source metric styles, LF-free shapers, script/font fences, scope-local numeric
runs and unmatched PDI, coincident CSS-isolate rejection, margin-collapse facts,
sealed-service refitting and garbage-collection lifetime checks. Gentium and
Noto Sans Hebrew exercise frozen rendering, pointed Hebrew, mixed numeric/RTL
order, separate paint, and original source anchors after a blank line. The Greek
fixture uses explicit font services below the mapper's Latin/Hebrew profile.

Verification (2026-12-08): full normal and race suites pass in `cords`, `uax`,
`khipu`, `typography` and `pagelayout`. All six
modules, including tytui, pass `go build ./...` and `go vet ./...`. Tests use
`-count=1`, a 180-second normal timeout and a 300-second race timeout. Local
replacements remain in place; direct uax requirements now match cords' current
requirement. Tytui's intrinsic-measurement caller/tests use the current
`paragraph.MeasureRequest` contract.

The unrelated document SVG failure found during TYPE-WS-01 was subsequently
reviewed (2026-12-08): the expected narrow first-fit control was wrong. Its
100px atomic object cannot fit the 74px line measure and must overflow alone,
with `after.` on the next line. The pre-migration and migrated layouts were
byte-identical. The stale control alone was updated after independent khipu and
document-layout regressions verified exact overflow, source consumption and
retained glyph placement. See the [control review](../documentlayout/testdata/README.md#first-fit-overflow-control-review-2026-12-08).
Follow-up verification: full normal and race suites pass in both khipu and tytui
with the same uncached test flags and timeouts above; both also pass build and vet.
All four document SVG controls match fresh generator output exactly.

WS-00 fixture data and current replay controls are unchanged. No new whitespace mode,
`<br>`, tab policy, separator normalization or page-break behavior is admitted.

### WS-01 — Content projection and neutral preparation

**Status: delivered by PRE-4; PRE-5 moves its fixtures onto public admission.**
The original staging requirements below describe the order of implementation.

Prerequisites: BOX-WS-01, KHIPU-WS-01 and TYPE-WS-01. No tab-property dependency.

Replace hard-coded normal projection and extraction with explicit computed-mode
mapping and the shared transformer. Extend `GroupInput`, preflight, owned copies,
inspection and the typography bridge together. Keep authored/effective profile
gates closed while testing unsupported modes through private fixtures; do not
add temporary public bypass options.

Update source/processed mappings, source events, isolate spans, atomic joins and
all `extension` extraction/filling paths. Validate source-qualified diagnostics
and effect-free rejection. Add the constrained-pagination guard from section 4
before any public admission.

Acceptance: loading/extraction/preparation identity, source conservation,
cross-node style attribution, event affinity and cleanup tests pass. No DOM,
mutable tree or execution state leaks into detached policy values.
PRE-4 also carries section 4's overflow permission and separate bounds through
final composition; PRE-5 subsequently opened the normal/pre profile.

### WS-02 — Enable `nowrap`; optional `pre-line`

Prerequisites: WS-01 and the overflow/mixed-mode decisions in section 7.
`pre-line` admission is optional and must not delay WS-03; its hard-break
foundation is already covered by KHIPU-WS-01 and TYPE-WS-01.

Open authored and effective content checks and typography preflight together for
these modes. Exercise direct measurement/layout, finite fitting, extension fill,
ordinary fixed-template `PageAttempt`, search and delivery. Keep pagelayout's
explicit FirstFit choice; sibling tests still cover both breakers.

Acceptance: no-wrap overfull cases follow the agreed policy; blank lines split
across receivers without loss/duplication; ownership anchors and forced pagespan
boundaries retain their meanings. Unsupported modes and constrained families
still fail explicitly. Update the profile tables and client examples only now.

### KHIPU-WS-02 / TYPE-WS-02 — Position-dependent tabs

**Status: deferred until further notice (2026-12-09).** The four-space source
expansion in BOX-WS-01 replaces these packages for the active profile. Typography
and khipu receive spaces, with no tab-specific representation or positioning.
Revisit position-dependent tabs only alongside an explicit return to CSS tab sizing.

### WS-03 — Enable `pre`

**Status: delivered by PRE-5 (2026-12-09); see its admission matrix and proofs above.**

Prerequisites: WS-01 and KHIPU-WS-01's preservation/no-wrap operations, including
BOX-WS-01's fixed expansion and mappings. Public admission of `nowrap` or
`pre-line` in WS-02 is not required; neither deferred tab package is required.
PRE-3/PRE-4's scoped overflow handling must be complete before admission.

Admit the HTML `pre` hint and explicit `white-space:pre` using the agreed
four-space input policy. Exercise indentation,
preserved trailing space, blank lines and unwrapped long lines in the complete
pagelayout pipeline, including exact frame-to-frame resumption.

Acceptance: a small code-listing example loads, measures and paginates at two
frame widths with explicit fonts. Narrow frames accept permitted horizontal text
overflow while retaining strict vertical fit, source text and unwrapped line
geometry. Painting initially exposes the overflow. Author overrides of the HTML
hint still follow the ordinary cascade; other owners keep their existing bounds.

### KHIPU-WS-03 / TYPE-WS-03 / BOX-WS-02 — Hanging and wrapping spaces

**Status: deferred until further notice (2026-12-09).** Not required for `pre`.

Prerequisites: preservation and blank-line assembly. Fixed tab expansion remains
the input policy unless separately revised; CSS tab support is not implied.

Complete `pre-wrap` and `break-spaces` boundary, line-edge and width rules. Extend
neutral frozen metrics and typography assembly where fitting width differs from
actual advance. In core structural fitting/composition, distinguish the permitted
hanging extent from ordinary overflow; retain physical acceptance checks for
everything else. Feed final selected facts to paint and diagnostics.

Acceptance: whitespace-only lines, sequences wider than a receiver, trailing
spaces/tabs, opportunities inside preserved space sequences, mixed modes and
intrinsic min/max widths have reviewed expectations. Width differences cannot
be hidden from composition, constrained-family guards or exported frozen output.

### WS-04 — Enable `pre-wrap` and `break-spaces`

**Status: deferred until further notice (2026-12-09).** Keep both mode gates closed.

Prerequisites: the three preceding sibling packages and WS-03.

Open the remaining mode gates together with their complete cross-layer tests.
Exercise the approved mixed-mode matrix, atomics, line-height/margin effects,
paint joins and resize/resumption behavior. Add small client examples showing
the difference between hanging and wrapping preserved spaces.

Acceptance: extraction, intrinsic measurement, both sibling breakers, ordinary
page fitting and frozen rendering agree. The new behavior does not add other
CSS Text properties or broaden the constrained enumeration family.

### WS-05 — Isolation, pagination and documentation proofs

Prerequisite for the active scope: WS-03. Run relevant subsets at every earlier
release gate too. Deferred modes get their additional proofs only when resumed;
they do not block verification or documentation of `pre`.

Add pinned-font and lifetime proofs across preparation reuse, alternate receivers,
rejected page attempts, search branches and session closure. Extend source
conservation checks to controls and lines without glyphs. Exercise cancellation,
cleanup failures, deterministic retry and finite work exhaustion; no provisional
choice may escape on an interrupted enumeration.

Acceptance: relevant module tests, race tests, vet and builds pass using local
sibling wiring and offline fixtures. Frozen output releases execution resources
while intentionally retained continuations and borrowed fonts have documented
lifetimes. Update package READMEs/godoc, CONTENT-LOADING, PREPARATION, SHIPOUT and
working guidance to describe only modes actually delivered. Review numerical
work observations explicitly; do not add timing thresholds or auto-refresh them.

## 6. Cross-layer evidence matrix

Use small independent expected results for transformation and boundary policy,
then pinned font metrics for actual layout. Browser/WPT comparisons supplement
the numeric proofs and help resolve standard edge cases; screenshots alone are
not the oracle. For tab fixtures, compare against input with each tab explicitly
replaced by four spaces, not against browser tab-stop behavior. Record the
selected tests, browser/specification versions and font inputs. Do not require
a network connection during ordinary tests.

| Area | Required cases and assertions |
| --- | --- |
| Source/cascade | Each mode inherited/overridden; `pre` hint; losing/nonmatching declarations; suppressed sources; additional sheets; fixed expansion retains source styles and does not consult `tab-size`. |
| Transformation | Empty, space-only, tab-only, leading/repeated/terminal breaks; CRLF/CR/LF after HTML decoding; node boundaries; omitted ranges; NBSP and other Unicode separators. |
| Structure | Nested normal/preserved/no-wrap runs; common-ancestor boundaries; atomics and their separate interiors; anonymous owner defaults; route fences. |
| Typography | Section 3's exact line table; glyphless controls and no missing-glyph fallback; no cluster across a hard break; Latin/RTL mixtures and correct bidi-paragraph/isolate boundaries; manual hyphens; space preservation independent of elasticity. |
| Geometry | Wide/narrow/zero measures at APIs that admit them; min/max intrinsic widths; expanded tabs equal four authored spaces at every position; auto-width atomics; deferred hanging versus overflow; struts and margin collapse. |
| Continuations | Terminator belongs to the preceding line; exact source ranges for `"A\n\nB"`; reject without consumption; split consecutive blank lines and change receiver width; zero-height control progress; no EOF-only extra line; retained manual carry and consumed versus unconsumed atomics. |
| Ownership/search | Anchors adjacent to preserved/omitted text; source line break versus page break; main/secondary fixed-frame chains; factual activation; no event-only pages; deterministic ties and no-fit. |
| Resources | Whole-document preflight; copied slices; failure cleanup; fresh/reused results; session close; frozen painting without shaping or live policy callbacks. |
| Constraints | New mode rejection before exploration; unchanged normal-family exhaustive reference, ceiling coverage and pinned work counts. |
| Horizontal overflow | Distinct allocated/content bounds; box-owned permission at callback and final composition; exact small/large overflow at either edge; permitted text versus strict sibling/atomic/marker geometry; no vertical-fit bypass; retained painting outside the box. |

Fixture manifests should state processed bytes, mappings, control occurrences,
admissible boundaries, line existence, numeric widths/heights, selected source
coverage and remainder identity as appropriate. Keep expected policy facts
independent of the production transformer/breaker rather than asking either to
generate its own oracle. No routing fuzz target is proposed.

## 7. Remaining decisions and recommendations

The source-backed explicit-break representation, line/EOF semantics, consumption,
continuation and bidi responsibilities in section 3 are **agreed**. Khipu's LF
material/breaking/freezing, fixed preserved-space/no-wrap input and typography
integration are implemented. PRE-1 supplies normal/pre source processing;
document projection and normal/pre public admission are implemented.
The delivery scope in section 2 is settled: `pre` is the priority, `pre-line` is
optional, and `pre-wrap`/`break-spaces` are deferred. Fixed four-space expansion
is also settled; CSS tab sizing is deferred. Unwrapped `pre` with visible,
box-authorized horizontal text overflow is agreed as specified in section 4.
Core overflow fitting, document forwarding, admission and visual controls are complete. The other questions below
remain **open**; their recommendations are not adopted
behavior. Resolve the remaining contract questions in WS-00 and detailed API or
algorithm questions before their dependent package. Follow CSS-defined semantics
except for the explicit tab policy departure in section 2.

| Decision | Recommendation | Needed before |
| --- | --- | --- |
| Delivery evidence | For each mode admitted under section 2's reduced scope, verify finite fitting as well as extraction/preview. Deferred modes remain rejected; their fixtures and algorithms do not block `pre`. | Each active delivery gate |
| Remaining neutral input shape and ownership | PRE-1 supplies processed runs, exact maps, copied scopes and join permissions in core `text`, which now also owns the mode enum. Khipu now accepts neutral `WhitespacePolicy` ranges/join permissions. PRE-4 retains their detached projection through `GroupInput.Whitespace`. Tabs already expand during processing; no neutral tab API or duplicate `Breaks` slice is needed. | PRE-4 — implemented |
| Mixed modes | Support mixtures of the modes admitted at each gate, preserving ancestry. If a necessary combination is not yet representable, reject it in whole-document preflight with a source range; never choose one paragraph-wide mode silently. Pin the exact admitted combinations. | WS-02 and every later gate |
| Overflow admission | PRE-3/4 retain exact-owner permission and separate bounds through preparation, fitting and composition. PRE-5 rejects authored overflow controls and pins mixed normal/pre scopes; CSS hanging remains deferred. | PRE-5 — implemented |
| Remaining separator profile | Bidi analysis and CSS-derived isolate continuation are implemented. Specify the detailed NEL, U+2028/U+2029 and CR/form-feed source-processing profile separately from LF. Keep current normal expectations unless explicitly corrected; do not flatten different separators to LF. | WS-00 / BOX-WS-01 |
| Source event affinity at controls | Control consumption is settled: the terminating line owns its break, committed on selection. Extend following/preceding event affinity with named leading/consecutive/terminal fixtures using that ownership and frozen control provenance. Event activation is separate from glyph coverage; source newline never closes a pagespan. | WS-01 |
| Dynamic content-height admission | Defer it. Guard explicitly now; later use a separate work package with independent ceiling/exhaustive proofs, especially for blank lines, tabs and hanging. | WS-01 |
| `<br>` and other text features | Keep `<br>`, decoration, additional line-height/wrapping policies and browser UA defaults outside this work. Reuse the new control machinery if they are separately adopted. | WS-00 |
| Work limits | Charge expanded text/control/candidate work through existing preparation and fitting/search budgets where applicable. Any new caps are working hypotheses to measure with fixtures, not a reason to truncate lines or return an unproven best result. | BOX-WS-01 / WS-05 |

The explicit-break foundation, PRE-1 source processing, PRE-2 retained
spaces/no-wrap material, PRE-3 scoped overflow fitting and PRE-4 detached
projection/composition forwarding and PRE-5 admission/proofs are complete.
The active pagelayout profile is normal/pre. Broader modes, CSS overflow controls,
tab stops and constrained-pagination extensions require separate decisions and
are not implied by this delivery.
