package documentlayout

import (
	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/typography/glyphing/paragraph"
	"github.com/npillmayer/typography/layout"
)

// Capture the initial trial and assembled prefix set during the single CSS
// callback. Republish the same frozen records without a second layout/assembly.
func (i *invocation) captureFlow(p *preparedGroup, request paragraph.LayoutRequest) (*paragraph.Result, error) {
	trial, err := p.paragraph.Trial(paragraph.TrialRequest{Layout: request})
	if err != nil {
		return nil, err
	}
	fit, err := trial.FitPrefixes((dimen.Fil - 1).Points())
	if err != nil {
		return nil, err
	}
	f := fit.Remainder()
	lines := make([]layout.Line, len(f.Lines()))
	for j, line := range f.Lines() {
		lines[j] = line.Line
	}
	v, err := layout.NewVList(f.Frozen(), f.Box(), lines, f.Materials(), f.AtomicPlacements())
	if err != nil {
		return nil, err
	}
	i.flow.trial, i.flow.fit = trial, fit
	return &paragraph.Result{Frozen: f.Frozen(), VList: v}, nil
}
