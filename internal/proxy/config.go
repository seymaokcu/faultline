package proxy

import (
	"errors"
	"fmt"
	"net/url"
)

// Validate, kaos ayarlarının anlamlı aralıklarda olduğunu doğrular.
// Bulduğu tüm sorunları tek bir hata içinde birleştirir.
func (c ChaosConfig) Validate() error {
	var errs []error
	if c.BaseLatency < 0 {
		errs = append(errs, fmt.Errorf("latency negatif olamaz: %v", c.BaseLatency))
	}
	if c.Jitter < 0 {
		errs = append(errs, fmt.Errorf("jitter negatif olamaz: %v", c.Jitter))
	}
	if c.ErrorRate < 0 || c.ErrorRate > 1 {
		errs = append(errs, fmt.Errorf("error-rate 0.0 ile 1.0 arasında olmalı: %v", c.ErrorRate))
	}
	if c.DropRate < 0 || c.DropRate > 1 {
		errs = append(errs, fmt.Errorf("drop-rate 0.0 ile 1.0 arasında olmalı: %v", c.DropRate))
	}
	if c.BandwidthBPS < 0 {
		errs = append(errs, fmt.Errorf("bandwidth negatif olamaz: %d", c.BandwidthBPS))
	}
	return errors.Join(errs...)
}

// ParseTarget, hedef adresi ayrıştırır ve şemasının http/https olduğunu,
// bir host içerdiğini doğrular. "localhost:3000" gibi şemasız adresler
// url.Parse tarafından kabul edilir ama yanlış yorumlanır; burada reddedilir.
func ParseTarget(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("%q: şema http:// ya da https:// olmalı (örn. http://localhost:3000)", raw)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("%q: host eksik", raw)
	}
	return u, nil
}
