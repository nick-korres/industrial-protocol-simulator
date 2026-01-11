package simulations

import (
	"math/rand/v2"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

type SimStrategy interface {
	Calculate() float64
}

type StaticStrategy struct {
	Value float64
}

func (s *StaticStrategy) Calculate() float64 {
	return s.Value
}

type RandomFloatStrategy struct {
	Min float64
	Max float64
}

func (r *RandomFloatStrategy) Calculate() float64 {
	return r.Min + (rand.Float64() * (r.Max - r.Min))
}

func CreateStrategy(config models.SimulationConfig) SimStrategy {
	switch config.Type {
	case "static":
		if config.StaticValue != nil {
			return &StaticStrategy{Value: float64(*config.StaticValue)}
		}
	case "random":
		if config.Min != nil && config.Max != nil {
			return &RandomFloatStrategy{Min: float64(*config.Min), Max: float64(*config.Max)}
		}
	}
	return nil
}
