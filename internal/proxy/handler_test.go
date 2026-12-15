package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFaultProxy_LatencyAndPass(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer backend.Close()

	fp, err := NewFaultProxy(backend.URL, ChaosConfig{
		BaseLatency: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("proxy oluşturulamadı: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	start := time.Now()
	fp.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Errorf("beklenen durum 200, gelen %d", rec.Code)
	}
	if elapsed < 45*time.Millisecond {
		t.Errorf("beklenen minimum 50ms gecikme uygulanmadı: %v", elapsed)
	}
}

func TestFaultProxy_GuaranteedError(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	fp, _ := NewFaultProxy(backend.URL, ChaosConfig{
		ErrorRate: 1.0,
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	fp.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("beklenen durum 503, gelen %d", rec.Code)
	}
}
