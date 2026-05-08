package chaos

import "math/rand"

type Config struct {
	EnableChaos bool

	DisconnectProbability float64
	BurstProbability      float64
	LatencyProbability    float64

	BurstCount int
}

type Engine struct {
	cfg Config
}

func New(cfg Config) *Engine {
	return &Engine{
		cfg: cfg,
	}
}

func (e *Engine) ShouldDisconnect() bool {

	if !e.cfg.EnableChaos {
		return false
	}

	return rand.Float64() < e.cfg.DisconnectProbability
}

func (e *Engine) ShouldBurst() bool {

	if !e.cfg.EnableChaos {
		return false
	}

	return rand.Float64() < e.cfg.BurstProbability
}

func (e *Engine) ShouldDelay() bool {

	if !e.cfg.EnableChaos {
		return false
	}

	return rand.Float64() < e.cfg.LatencyProbability
}

func (e *Engine) BurstCount() int {
	return e.cfg.BurstCount
}