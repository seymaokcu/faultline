package proxy

import (
	"math/rand"
	"time"
)

type ChaosConfig struct {
	BaseLatency  time.Duration // Sabit taban gecikme
	Jitter       time.Duration // Rastgele ek sapma
	ErrorRate    float64       // HTTP 503 döndürme olasılığı (0.0 - 1.0)
	DropRate     float64       // TCP bağlantısını aniden kesme olasılığı (0.0 - 1.0)
	BandwidthBPS int           // Saniyedeki maksimum bayt hızı (0 = sınırsız)
}

func (c ChaosConfig) CalculateDelay() time.Duration {
	if c.BaseLatency <= 0 && c.Jitter <= 0 {
		return 0
	}
	var jitterOffset time.Duration
	if c.Jitter > 0 {
		jitterOffset = time.Duration(rand.Int63n(int64(c.Jitter)))
	}
	return c.BaseLatency + jitterOffset
}

func (c ChaosConfig) ShouldDrop() bool {
	return c.DropRate > 0 && rand.Float64() < c.DropRate
}

func (c ChaosConfig) ShouldFail() bool {
	return c.ErrorRate > 0 && rand.Float64() < c.ErrorRate
}
