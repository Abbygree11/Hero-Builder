package character

import "github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"

type wireLifecycleData struct {
	State    wireLifecycleState `json:"state"`
	Bindings []EffectBinding    `json:"bindings"`
}

type wireLifecycleState struct {
	Sequence wireDecimal           `json:"sequence"`
	Active   []wireLifecycleEffect `json:"active"`
}

type wireLifecycleEffect struct {
	ID       string                 `json:"id"`
	SourceID string                 `json:"sourceId"`
	Triggers []wireLifecycleTrigger `json:"triggers"`
}

type wireLifecycleTrigger struct {
	Kind      lifecycle.Kind `json:"kind"`
	Key       string         `json:"key"`
	Remaining wireDecimal    `json:"remaining"`
}

func toWireLifecycle(d LifecycleData) wireLifecycleData {
	return wireLifecycleData{
		State: wireLifecycleState{
			Sequence: wireDecimal(d.State.Sequence),
			Active: wireSlice(d.State.Active, func(e lifecycle.Effect) wireLifecycleEffect {
				return wireLifecycleEffect{ID: e.ID, SourceID: e.SourceID, Triggers: wireSlice(e.Triggers, func(t lifecycle.Trigger) wireLifecycleTrigger {
					return wireLifecycleTrigger{Kind: t.Kind, Key: t.Key, Remaining: wireDecimal(t.Remaining)}
				})}
			}),
		},
		Bindings: wireSlice(d.Bindings, func(b EffectBinding) EffectBinding { return b }),
	}
}

func fromWireLifecycle(d wireLifecycleData) LifecycleData {
	return LifecycleData{
		State: lifecycle.State{
			Sequence: int64(d.State.Sequence),
			Active: wireSlice(d.State.Active, func(e wireLifecycleEffect) lifecycle.Effect {
				return lifecycle.Effect{ID: e.ID, SourceID: e.SourceID, Triggers: wireSlice(e.Triggers, func(t wireLifecycleTrigger) lifecycle.Trigger {
					return lifecycle.Trigger{Kind: t.Kind, Key: t.Key, Remaining: int64(t.Remaining)}
				})}
			}),
		},
		Bindings: wireSlice(d.Bindings, func(b EffectBinding) EffectBinding { return b }),
	}
}
