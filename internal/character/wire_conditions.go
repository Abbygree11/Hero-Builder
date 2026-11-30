package character

import "github.com/Abbygree11/Hero-Builder/internal/rules/health"

type wireConditions struct {
	Status     health.LifeStatus `json:"status"`
	Successes  wireInt           `json:"successes"`
	Failures   wireInt           `json:"failures"`
	Exhaustion wireInt           `json:"exhaustion"`
}

func toWireConditions(c Conditions) wireConditions {
	return wireConditions{Status: c.Status, Successes: wireInt(c.Successes), Failures: wireInt(c.Failures), Exhaustion: wireInt(c.Exhaustion)}
}

func fromWireConditions(c wireConditions) Conditions {
	return Conditions{Status: c.Status, Successes: int(c.Successes), Failures: int(c.Failures), Exhaustion: int(c.Exhaustion)}
}
