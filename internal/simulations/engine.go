package simulations

import (
	"time"
)

type UpdateFunc func(key string, strategy SimStrategy)

type Engine struct {
	ticker     *time.Ticker
	done       chan bool
	strategies map[string]SimStrategy // register/node key -> strategy
	updateFunc UpdateFunc             // Protocol-specific update function
}

func NewEngine(interval time.Duration, updateFunc UpdateFunc) *Engine {
	return &Engine{
		ticker:     time.NewTicker(interval),
		done:       make(chan bool),
		strategies: make(map[string]SimStrategy),
		updateFunc: updateFunc,
	}
}

func (e *Engine) Start() {
	go func() {
		for {
			select {
			case <-e.ticker.C:
				// Update all configured simulations
				for key, strategy := range e.strategies {
					e.updateFunc(key, strategy)
				}
			case <-e.done:
				e.ticker.Stop()
				return
			}
		}
	}()
}

func (e *Engine) Stop() {
	close(e.done)
}

func (e *Engine) SetStrategies(strategies map[string]SimStrategy) {
	e.strategies = strategies
}


func (e *Engine) AddStrategy(key string, strategy SimStrategy) {
	e.strategies[key] = strategy
}

func (e *Engine) RemoveStrategy(key string) {
	delete(e.strategies, key)
}