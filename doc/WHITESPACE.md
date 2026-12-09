# Whitespace: design and implementation plan

Status: **TYPE-WS-01 is implemented (2026-12-08)** against unchanged WS-00
fixtures: source-backed LF, blank-line assembly, bidi scopes, CSS isolate
continuation and retained output. CSS whitespace admission remains unchanged. The contract in section 3 is agreed;
the wider whitespace programme remains proposed. This plan covers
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
| `w3c-dom/style/textstyle` | Resolves all six whitespace keywords and the HTML `pre` hint before detachment. It describes policy; it does not transform text. Checked `tab-size` support is missing. |
| `pagelayout/content` | Audits authored declarations and effective styles for `white-space:normal`, projects `layout.WhiteSpaceNormal`, and calls `text.NormalizeNormal` for each complete normalized inline group. |
| `css-box-layout` | Has all six `layout.WhiteSpace` values and mode-aware anonymous-box suppression. Its shared text transformer implements `normal`; the enum alone does not provide preserved-space layout. |
| `pagelayout/preparation/typography` | Independently rejects non-normal whitespace during preflight. It carries source policy, processed bytes, source maps, atomic occurrences and out-of-band events into reusable preparation. |
| `typography` / `khipu` | Provide reusable shaping, measurement, line breaking, exact suffix fitting and freezing. Khipu retains LF as independent `KTHardBreak` knots through both breakers and freezing; typography supplies source-style blank-line struts and independent bidi scopes. Preserved-space and no-wrap policies remain open. Fixed spacing controls elasticity, not preservation. |

Consequently, active `<pre>` requires an author override to
`white-space:normal`. Removing the profile guards would admit text which later
stages either reject or lay out incorrectly. Khipu now retains leading, repeated
and terminal glyphless LF controls, with typography line-height and bidi
integration. This does not enable CSS whitespace preservation.

This plan extends the content pipeline. The template catalog, frame geometry and
`pgtmpl serve` snapshot viewer do not perform content whitespace processing.
This document records tytui's cross-module integration design for that pipeline;
reusable behavior belongs in the owning libraries. Tytui needs no compatibility
updates.

## 2. Target profile and scope

The target modes are:

| Mode | Segment breaks | Spaces/tabs | Soft wrapping | Trailing spaces |
| --- | --- | --- | --- | --- |
| `normal` | Collapse | Collapse | Yes | Remove |
| `nowrap` | Collapse | Collapse | No | Remove |
| `pre-line` | Preserve | Collapse | Yes | Remove |
| `pre` | Preserve | Preserve | No | Preserve |
| `pre-wrap` | Preserve | Preserve | Yes | CSS hanging rules |
| `break-spaces` | Preserve | Preserve | Yes, including after preserved spaces | Retained for wrapping |

This is a summary, not an algorithm. Use the
[CSS Text whitespace rules](https://www.w3.org/TR/css-text-3/#white-space-property),
[processing phases](https://www.w3.org/TR/css-text-3/#white-space-rules) and
[line-breaking details](https://www.w3.org/TR/css-text-3/#line-break-details)
to derive reviewed fixture expectations. Record the specification revision with
those fixtures. In particular, terminal breaks, hanging and atomic boundaries
need individual cases rather than inference from this table.

Recommended delivery order is `nowrap` and `pre-line`, then `pre`, then
`pre-wrap` and `break-spaces`. Blank-line assembly and exact resumption belong
**before the first delivery gate**, not in the last preserved-space stage.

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
| `w3c-dom` | Checked source grammar, inheritance, defaults and detached computed `tab-size`; retain existing whitespace/HTML semantics. No font discovery or text transformation. |
| `css-box-layout/text` | Pure source-aware whitespace processing, with run modes, inline ancestry and atomic fences. Return processed bytes, complete mappings and line-policy facts. |
| `css-box-layout/layout` | Preserve mode-aware box generation and owner defaults. Keep structural fitting consistent with line extents, blank-line participation and any explicit hanging metrics. |
| `pagelayout/content` | Build processing input from normalized provenance, project computed modes, preserve source identities, and publish copied neutral group data. Maintain authored and effective profile checks. |
| `pagelayout/preparation/typography` | Translate detached CSS policy into neutral typography operations, convert units, validate the entire document before services, and map source coverage/events back from selected fragments. |
| `khipu` | Neutral wrapping, preserved-space, hard-break and tab operations; common candidate metrics, intrinsic widths, both breakers, exact checkpoints and frozen advances. No DOM or CSS-core imports. |
| `typography` | Carry those operations through paragraph preparation, shaping and bidi boundaries, font-dependent tab metrics, line-height assembly and finite prefix selection. No concrete font provider dependency. |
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

Use a shared, font-free input resembling `text.InlineInput`: text runs with
computed whitespace modes, compact inline ancestry, owner defaults and atomic
occurrences. A proposed `text.PrepareInline` returns a processed inline plan.
Neither structure contains DOM/style pointers or mutable layout nodes.

The existing dependency is `layout` → `text`, so the new transformer cannot
import `layout.WhiteSpace`. Recommended resolution: move the single shared mode
type to `text` and update layout and its current library integrations directly.
Keep its semantics and one definition; add neither a reverse import nor an alias
kept solely for compatibility. Settle this package ownership in BOX-WS-01.

Run modes alone are insufficient: boundary wrapping can depend on the nearest
common ancestor. Preserve enough normalized source structure to derive that
policy before detachment; do not reconstruct ancestry from BoxID ordering.
Atomic interiors remain separate groups and routing boundaries remain fences.

The processing result needs:

- Processed UTF-8 bytes and mappings for every contributing or omitted decoded
  source byte, including many-to-one transformations across nodes.
- Mode/policy ranges and resolved wrapping-boundary facts.
- Preserved LF bytes and their source/style context. Khipu derives explicit
  break items from these bytes; no duplicate input `Breaks` slice is required.
  Tab metadata remains to be designed separately from atomic markers and
  owning-link/page-break events.
- The source/style context needed to assemble a line even when it has no glyphs.

Collapse across adjacent nodes where required, including differently painted
runs. Preserve first-contributor styling for collapsed bytes and all contributors
in mappings. Do not trim each run independently. Separate preprocessing from
line-dependent trimming, tab positioning and hanging. Keep `NormalizeNormal`
only if it remains a useful entry point into the same implementation; do not
maintain a parallel compatibility algorithm.

Extend `content.GroupInput` with detached whitespace data rather than encoding
policy in paint or overloading `AtomicOccurrence`/`GroupEvent`. Update every
copy, validation, extraction and inspection path together. An immutable prepared
group owns its copied plan; per-width tab advances and selected line edges belong
to execution/frozen results. A tab interval must not become a cache of advances
from an earlier frame.

### Typography operations

Keep elasticity, discardability and break eligibility independent. Fixed-width
glue is not sufficient to preserve indentation. Extend neutral input beyond the
current atom-only boundary overrides, with validated preservation and
allow/prohibit facts where necessary. Source-backed mandatory breaks follow the
agreed contract below; they do not require a separate force-override input API.
Neither no-wrap restrictions nor discretionary replacements may bypass them.
Never split an inseparable shaping cluster to honor a contradictory override.

Explicit controls must survive even if a shaper emits no glyph. Conversely, do
not let a newline or tab become a visible missing-glyph box. Boundary processing,
bidi and shaping need a common source coordinate system; do not repair mismatches
by injecting characters. Preserve the existing style boundary and keep neutral
whitespace policy separate from font/feature and paint identity.

For `tab-size`, the CSS default is 8; it is inherited and computes to a
nonnegative number or absolute length. A number uses the nearest block
container's space advance. See
[tab sizing](https://www.w3.org/TR/css-text-3/#tab-size-property).
The checked DOM value must retain number versus length. Resolve source-relative
lengths before detachment and font-dependent intervals through explicit metrics
services later. Use the source block's context, never the receiving template's
font or a convenient adjacent inline run.

One neutral candidate-line evaluator must account for position-dependent tabs
in breaking, intrinsic sizing and freezing. Bind it to the actual inline origin,
direction and receiver geometry for each execution. Expanding a tab to a fixed
count of spaces, or repeatedly laying out from an adapter to guess widths, is
outside the proposed contract.

Line results must distinguish occupied/allocated width, fitting width and hanging
extent where these differ. Source whitespace need not have glyph ink. Carry
these facts to core fitting and paint; do not conceal overfull text by reporting
only the receiver width, or reject valid hanging solely because its advance
exceeds that width. Section 7 separates this from ordinary overflow policy.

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

### Preparation reuse and lifetime

Validate ranges, occurrences and supported policies for the whole document
before font/shaping work. Preserve all-or-nothing publication, reverse cleanup,
original error causes, copied inputs and matching preparation/session identities.
New errors need source ranges and the existing stage context, not parsed prose.

Reuse base preparation for measurement and fitting. At a new width, resolve
unconsumed tabs and suffix lines afresh while retaining consumed atomics and
exact discretionary carry. A frozen fragment must contain its selected advances,
line facts, coverage and paint joins; rendering after session close cannot query
the transformer, shaper or tab resolver. Borrowed fonts retain their existing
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
portion and TYPE-WS-01 are **complete (2026-12-08)**. Wider whitespace-mode
fixtures, processing and admission remain **pending**.
The explicit line-break design in section 3 is settled; the later work must
realize and verify it. Each package includes focused tests and affected API
documentation. Sibling changes are part of the relevant package, not an assumption
that they will appear independently.

### WS-00 — Contract fixtures and decisions

Prerequisites: none.

**Status: explicit-break fixtures complete; broader whitespace decisions and
fixtures remain open.** No loader or preparation profile has changed.

Delivered evidence is kept with its owning package:

| Owner | Fixtures and executable checks |
| --- | --- |
| `pagelayout/content` | `testdata/whitespace/explicit-lines.html` and `expected.json`: nine agreed line-table inputs, UTF-8 bytes and adjacent controls from different inline nodes. `TestWhitespaceExplicitBreakInputs` checks decoded source/control positions; `TestWhitespaceNormalSourceMaps` checks actual normal-mode text and exact identity/collapsed/omitted mappings. `TestWhitespaceLoaderProfileRemainsClosed` checks located rejection of all five other modes, default `pre` rejection and an explicit normal override. |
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

Prerequisite: WS-00's property decisions.

In `w3c-dom`, add checked `tab-size` grammar and a detached tagged value to the
shared text-style resolver, including defaults, inheritance, `initial` and
`unset`. Reuse checked dimension parsing and source font contexts. Inherited
lengths copy the parent's computed value; numbers remain numbers. Check finite
ranges and conversions. Keep unsupported CSS units explicit in the consumer
profile rather than hiding them in an unchecked conversion.

Acceptance: numbers, zero, fractions, supported lengths, inherited relative
lengths, invalid values and HTML `pre` overrides have direct resolver tests.
No font discovery occurs. Pagelayout's property gate remains closed.

### BOX-WS-01 — Pure processing and structural input

Prerequisite: WS-00's representation decisions.

In `css-box-layout/text`, implement the source-aware processing model in section
3. Relocate the existing whitespace mode domain as agreed to preserve the
`layout` → `text` dependency direction; update affected library references.
Retain normalized ancestry, atomic fences and complete transformation maps.
Verify the builder's existing
mode-dependent suppression and owner defaults against preserved-only groups.
Add only the shared layout values actually needed by core clients; a speculative
`layout.TabSize` duplicate of the DOM/neutral values is not required.

Acceptance: mixed nodes/modes, spaces around breaks and atomics, valid UTF-8,
CR/LF cases and omitted contributors have independent scalar expectations.
Distinguish HTML input preprocessing from decoded text processing so a newline
is not normalized or stripped twice. Existing normal behavior remains covered.

### KHIPU-WS-01 — Preservation and boundary operations

Prerequisite: WS-00's neutral control contract; coordinate with BOX-WS-01.

**Status: source-backed LF portion complete (2026-12-08).** Space preservation,
new no-wrap policies and other separator/generated-control semantics remain open.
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

Remaining work for the broader package:

Extend prepared material with preservation and wrapping facts. Add no-wrap
suppression of optional/discretionary breaks while preserving LF's mandatory
termination. Validate remaining byte/cluster/atomic policy boundaries consistently
in FirstFit, Knuth–Plass, intrinsic measurement and freezing; retain the LF
regressions above as the baseline.

Remaining acceptance: preserved spaces survive selection/freezing and no-wrap
suppresses optional breaks. LF identity, source ranges, exact-width termination
and exact checkpoint progress must continue to pass. Both breakers agree on
permitted boundaries, without requiring identical optional choices.

### TYPE-WS-01 — Paragraph integration and blank lines

Prerequisite: KHIPU-WS-01's explicit-break portion.

**Status: complete (2026-12-08). Loader and preparation profiles remain normal-only.**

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

Prerequisites: BOX-WS-01, KHIPU-WS-01 and TYPE-WS-01; DOM-WS-01 for tab metadata.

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

### WS-02 — Enable `nowrap` and `pre-line`

Prerequisites: WS-01 and the overflow/mixed-mode decisions in section 7.

Open authored and effective content checks and typography preflight together for
these modes. Exercise direct measurement/layout, finite fitting, extension fill,
ordinary fixed-template `PageAttempt`, search and delivery. Keep pagelayout's
explicit FirstFit choice; sibling tests still cover both breakers.

Acceptance: no-wrap overfull cases follow the agreed policy; blank lines split
across receivers without loss/duplication; ownership anchors and forced pagespan
boundaries retain their meanings. Unsupported modes and constrained families
still fail explicitly. Update the profile tables and client examples only now.

### KHIPU-WS-02 / TYPE-WS-02 — Position-dependent tabs

Prerequisites: DOM-WS-01, KHIPU-WS-01 and TYPE-WS-01.

Implement neutral tab occurrences and the shared candidate-line advance evaluator.
Typography supplies checked font-dependent intervals through existing explicit
services, adding a narrow metric interface only if necessary. Carry the block
context needed for numeric tab sizing even when adjacent inline fonts differ.
Share evaluated advances among breaking, intrinsic sizing and freezing; retain
the measure/bind/break lifecycle and exact continuation identity.

Acceptance: start/near/exact stops, consecutive tabs, zero/fractional intervals,
mixed fonts, RTL, nested auto-width atomics and resumed suffixes at another width
pass. Check per-candidate tab origins, finite arithmetic and source coverage.
The tab/line-start dependency must not be approximated by a constant glyph width.

### WS-03 — Enable `pre`

Prerequisites: WS-02 and both tab packages.

Admit the HTML `pre` hint and explicit `white-space:pre`; admit the agreed
`tab-size` profile through the shared checked resolver. Exercise indentation,
preserved trailing space, blank lines and unwrapped long lines in the complete
pagelayout pipeline, including exact frame-to-frame resumption.

Acceptance: a small code-listing example loads, measures and paginates at two
frame widths with explicit fonts. Narrow frames follow the stated overflow
outcome rather than wrapping, clipping or deleting source. Author overrides of
the HTML hint still follow the ordinary cascade.

### KHIPU-WS-03 / TYPE-WS-03 / BOX-WS-02 — Hanging and wrapping spaces

Prerequisites: preservation, blank-line assembly and tab packages.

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

Prerequisites: the three preceding sibling packages and WS-03.

Open the remaining mode gates together with their complete cross-layer tests.
Exercise the approved mixed-mode matrix, atomics, line-height/margin effects,
paint joins and resize/resumption behavior. Add small client examples showing
the difference between hanging and wrapping preserved spaces.

Acceptance: extraction, intrinsic measurement, both sibling breakers, ordinary
page fitting and frozen rendering agree. The new behavior does not add other
CSS Text properties or broaden the constrained enumeration family.

### WS-05 — Isolation, pagination and documentation proofs

Prerequisite: WS-04. Run relevant subsets at every earlier release gate too.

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
not the oracle. Record the selected tests, browser/specification versions and
font inputs. Do not require a network connection during ordinary tests.

| Area | Required cases and assertions |
| --- | --- |
| Source/cascade | Each mode inherited/overridden; `pre` hint; losing/nonmatching declarations; suppressed sources; additional sheets; checked tab values. |
| Transformation | Empty, space-only, tab-only, leading/repeated/terminal breaks; CRLF/CR/LF after HTML decoding; node boundaries; omitted ranges; NBSP and other Unicode separators. |
| Structure | Nested normal/preserved/no-wrap runs; common-ancestor boundaries; atomics and their separate interiors; anonymous owner defaults; route fences. |
| Typography | Section 3's exact line table; glyphless controls and no missing-glyph fallback; no cluster across a hard break; Latin/RTL mixtures and correct bidi-paragraph/isolate boundaries; manual hyphens; space preservation independent of elasticity. |
| Geometry | Wide/narrow/zero measures at APIs that admit them; min/max intrinsic widths; tab stops; auto-width atomics; hanging versus overflow; struts and margin collapse. |
| Continuations | Terminator belongs to the preceding line; exact source ranges for `"A\n\nB"`; reject without consumption; split consecutive blank lines and change receiver width; zero-height control progress; no EOF-only extra line; retained manual carry and consumed versus unconsumed atomics. |
| Ownership/search | Anchors adjacent to preserved/omitted text; source line break versus page break; main/secondary fixed-frame chains; factual activation; no event-only pages; deterministic ties and no-fit. |
| Resources | Whole-document preflight; copied slices; failure cleanup; fresh/reused results; session close; frozen painting without shaping or live policy callbacks. |
| Constraints | New mode rejection before exploration; unchanged normal-family exhaustive reference, ceiling coverage and pinned work counts. |

Fixture manifests should state processed bytes, mappings, control occurrences,
admissible boundaries, line existence, numeric widths/heights, selected source
coverage and remainder identity as appropriate. Keep expected policy facts
independent of the production transformer/breaker rather than asking either to
generate its own oracle. No routing fuzz target is proposed.

## 7. Remaining decisions and recommendations

The source-backed explicit-break representation, line/EOF semantics, consumption,
continuation and bidi responsibilities in section 3 are **agreed**. Khipu's LF
material/breaking/freezing and typography integration are implemented; CSS
whitespace processing and admission are pending.
The questions below remain **open**; their recommendations are not adopted
behavior. Resolve the remaining contract questions in WS-00 and detailed API or
algorithm questions before their dependent package. CSS-defined semantics
themselves are not discretionary.

| Decision | Recommendation | Needed before |
| --- | --- | --- |
| Delivery scope | Keep all six modes as the target and use the three release gates above. Each admitted mode must work through finite fitting, not just extraction/preview. | WS-00 |
| Remaining neutral input shape and ownership | Shared CSS-aware processing in core `text`; move the existing whitespace enum there to avoid a `layout`/`text` import cycle. Design detached preservation/wrapping/tab data in `GroupInput` and CSS-free operations in khipu. The agreed break contract uses retained text and derived khipu items, without a duplicate `Breaks` slice. Final API names and remaining boundary constraints are still to be designed. | BOX-WS-01 / KHIPU-WS-01 |
| Tab and generated-control representation | Source-backed breaks are settled in section 3. Design tab occurrences/interval metadata separately; retain source coordinates when excluding controls from shaping. Generated breaks remain deferred with `<br>`. No synthetic marker characters or generic control framework is required by the agreed break contract. | KHIPU-WS-02 / TYPE-WS-02 |
| Mixed modes | Support mixtures of the modes admitted at each gate, preserving ancestry. If a necessary combination is not yet representable, reject it in whole-document preflight with a source range; never choose one paragraph-wide mode silently. Pin the exact admitted combinations. | WS-02 and every later gate |
| `tab-size` profile and metric service | Accept finite nonnegative numbers and checked absolute/em/rem lengths; reject percentages, expressions and unsupported font-metric units. Use existing font services for the source block's space advance; specify a narrow additional operation only if required. Test zero intervals and missing metrics explicitly. | DOM-WS-01 / TYPE-WS-02 |
| Ordinary horizontal overflow | Preserve current separation: whole/complete layout can expose finite overfull output; bounded page fitting rejects material that exceeds its physical bounds. Do not add clipping, forced wrapping or a new loss penalty for `pre`/`nowrap`. A too-wide unbreakable line can therefore produce no fitting page. Permitted CSS hanging needs separate explicit metrics. | WS-02 / BOX-WS-02 |
| Remaining separator profile | Bidi analysis and CSS-derived isolate continuation are implemented. Specify the detailed NEL, U+2028/U+2029 and CR/form-feed source-processing profile separately from LF. Keep current normal expectations unless explicitly corrected; do not flatten different separators to LF. | WS-00 / BOX-WS-01 |
| Source event affinity at controls | Control consumption is settled: the terminating line owns its break, committed on selection. Extend following/preceding event affinity with named leading/consecutive/terminal fixtures using that ownership and frozen control provenance. Event activation is separate from glyph coverage; source newline never closes a pagespan. | WS-01 |
| Dynamic content-height admission | Defer it. Guard explicitly now; later use a separate work package with independent ceiling/exhaustive proofs, especially for blank lines, tabs and hanging. | WS-01 |
| `<br>` and other text features | Keep `<br>`, decoration, additional line-height/wrapping policies and browser UA defaults outside this work. Reuse the new control machinery if they are separately adopted. | WS-00 |
| Work limits | Charge added control/tab/candidate work through existing preparation and fitting/search budgets where applicable. Any new caps are working hypotheses to measure with fixtures, not a reason to truncate lines or return an unproven best result. | KHIPU-WS-02 / WS-05 |

The explicit-break foundation is complete. Next settle BOX-WS-01's detached
processing contract and remaining WS-00 decisions before projecting additional
CSS modes through WS-01. Broader mode/property fixtures are still pending. This document does not enable
any new mode or authorize the deferred constrained-pagination extension.
