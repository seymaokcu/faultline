package proxy

import (
	"testing"
	"time"
)

func TestChaosConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     ChaosConfig
		wantErr bool
	}{
		{"sıfır değerler", ChaosConfig{}, false},
		{"geçerli tüm alanlar", ChaosConfig{BaseLatency: time.Second, Jitter: time.Second, ErrorRate: 1, DropRate: 0.5, BandwidthBPS: 1024}, false},
		{"negatif latency", ChaosConfig{BaseLatency: -time.Millisecond}, true},
		{"negatif jitter", ChaosConfig{Jitter: -time.Millisecond}, true},
		{"error-rate 1'den büyük", ChaosConfig{ErrorRate: 5}, true},
		{"negatif error-rate", ChaosConfig{ErrorRate: -0.1}, true},
		{"drop-rate 1'den büyük", ChaosConfig{DropRate: 1.01}, true},
		{"negatif bandwidth", ChaosConfig{BandwidthBPS: -1}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() hata = %v, hata bekleniyor mu = %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseTarget(t *testing.T) {
	tests := []struct {
		raw     string
		wantErr bool
	}{
		{"http://localhost:3000", false},
		{"https://api.example.com/v1", false},
		{"localhost:3000", true}, // şema yok; url.Parse bunu "localhost" şeması sanar
		{"ftp://example.com", true},
		{"http://", true},
		{"://bozuk", true},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			if _, err := ParseTarget(tt.raw); (err != nil) != tt.wantErr {
				t.Errorf("ParseTarget(%q) hata = %v, hata bekleniyor mu = %v", tt.raw, err, tt.wantErr)
			}
		})
	}
}

func TestNewFaultProxy_RejectsSchemelessTarget(t *testing.T) {
	if _, err := NewFaultProxy("localhost:3000", ChaosConfig{}); err == nil {
		t.Error("şemasız hedef adres reddedilmeliydi")
	}
}
