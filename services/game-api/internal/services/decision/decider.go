package decision

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
)

// JevDecider runs the two Jev passes.
type JevDecider struct {
	Client Client
}

func (d *JevDecider) Decide(ctx context.Context, in TurnInput, gate Gate) (*TurnDecision, []Exchange, error) {
	rec := NewRecordingClient(d.Client)
	state := RenderState(in)

	q1 := Pass1Questions()
	r1, err := rec.Ask(ctx, Request{State: state, Questions: q1})
	if err != nil {
		return nil, rec.Exchanges, fmt.Errorf("pass 1: %w", err)
	}
	ts, err := parseStructure(q1, r1)
	if err != nil {
		return nil, rec.Exchanges, fmt.Errorf("pass 1: %w", err)
	}
	out := &TurnDecision{Source: "jev", Model: r1.Model, Structure: ts}

	if gate != nil && !gate(ts) {
		out.Partial = true
		return out, rec.Exchanges, nil
	}

	steps := PlannedSteps(ts)
	q2 := Pass2Questions(in.Scene, steps)
	if len(q2) == 0 {
		out.Steps = steps
		return out, rec.Exchanges, nil
	}
	r2, err := rec.Ask(ctx, Request{State: state, Questions: q2})
	if err != nil {
		return nil, rec.Exchanges, fmt.Errorf("pass 2: %w", err)
	}
	for i := range steps {
		if err := fillStep(&steps[i], q2, r2); err != nil {
			return nil, rec.Exchanges, fmt.Errorf("pass 2: %w", err)
		}
	}
	out.Steps = steps
	return out, rec.Exchanges, nil
}

func parseStructure(qs map[string]Question, r *Response) (TurnStructure, error) {
	var ts TurnStructure
	var err error
	if ts.Main, err = pick(qs, r, "main_action"); err != nil {
		return ts, err
	}
	if ts.Bonus, err = pick(qs, r, "bonus_action"); err != nil {
		return ts, err
	}
	for name, dst := range map[string]*Flag{"moving": &ts.Moving, "talking": &ts.Talking, "looking": &ts.Looking, "recalling": &ts.Recalling} {
		if *dst, err = flag(r, name); err != nil {
			return ts, err
		}
	}
	return ts, nil
}

func fillStep(st *StepDetail, qs map[string]Question, r *Response) error {
	var err error
	p := func(field string, dst *Pick) {
		if err != nil {
			return
		}
		if _, ok := qs[key(st.Step, field)]; ok {
			*dst, err = pick(qs, r, key(st.Step, field))
		}
	}
	f := func(field string, dst *Flag) {
		if err != nil {
			return
		}
		if _, ok := qs[key(st.Step, field)]; ok {
			*dst, err = flag(r, key(st.Step, field))
		}
	}
	if st.Step == StepMove {
		p("destination", &st.Target)
	} else {
		p("target", &st.Target)
	}
	p("skill", &st.Skill)
	p("attack_mode", &st.AttackMode)
	p("advantage", &st.Advantage)
	f("needs_roll", &st.NeedsRoll)
	f("elevated", &st.Elevated)
	f("cover", &st.Cover)
	if err == nil {
		if _, ok := qs[key(st.Step, "difficulty")]; ok {
			st.Difficulty, err = level(r, key(st.Step, "difficulty"), len(DifficultyLevels))
		}
	}
	return err
}

func pick(qs map[string]Question, r *Response, name string) (Pick, error) {
	a, ok := r.Answers[name]
	if !ok || a.Choice == "" {
		return Pick{}, fmt.Errorf("missing choice answer %q", name)
	}
	p := Pick{Value: a.Choice, Probs: a.Probabilities, Asked: true}
	if a.Confidence != nil {
		p.Confidence = *a.Confidence
	} else {
		p.Confidence = a.Probabilities[a.Choice]
	}
	// Runner-up: highest probability other than the choice; ties broken by
	// canonical option order so the result is deterministic.
	order := map[string]int{}
	for i, o := range qs[name].Options {
		order[o.Name] = i
	}
	var names []string
	for n := range a.Probabilities {
		if n != a.Choice {
			names = append(names, n)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		pi, pj := a.Probabilities[names[i]], a.Probabilities[names[j]]
		if pi != pj {
			return pi > pj
		}
		return order[names[i]] < order[names[j]]
	})
	if len(names) > 0 {
		p.RunnerUp = names[0]
	}
	return p, nil
}

func flag(r *Response, name string) (Flag, error) {
	a, ok := r.Answers[name]
	if !ok || a.Noul == nil {
		return Flag{}, fmt.Errorf("missing noul answer %q", name)
	}
	p := *a.Noul
	return Flag{Yes: p >= 0.5, P: p, Confidence: math.Max(p, 1-p), Asked: true}, nil
}

func level(r *Response, name string, n int) (Level, error) {
	a, ok := r.Answers[name]
	if !ok || a.Score == nil {
		return Level{}, fmt.Errorf("missing score answer %q", name)
	}
	v := int(math.Floor(*a.Score + 0.5))
	v = max(0, min(n-1, v))
	l := Level{Value: v, Raw: *a.Score, Asked: true}
	if a.Confidence != nil {
		l.Confidence = *a.Confidence
	}
	return l, nil
}

// FallbackDecider tries Primary and, on error, Secondary. Low confidence is
// not an error: it goes to clarification, never to the fallback.
type FallbackDecider struct {
	Primary   Decider
	Secondary Decider
}

func (f *FallbackDecider) Decide(ctx context.Context, in TurnInput, gate Gate) (*TurnDecision, []Exchange, error) {
	d, ex, err := f.Primary.Decide(ctx, in, gate)
	if err == nil || f.Secondary == nil || errors.Is(err, context.Canceled) {
		return d, ex, err
	}
	log.Printf("decision: primary failed, using fallback: %v", err)
	d2, ex2, err2 := f.Secondary.Decide(ctx, in, gate)
	if err2 != nil {
		return nil, append(ex, ex2...), fmt.Errorf("decision: primary: %v; fallback: %w", err, err2)
	}
	return d2, append(ex, ex2...), nil
}
