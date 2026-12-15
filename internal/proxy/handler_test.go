package proxy

import (
	"context"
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

func TestFaultProxy_UpstreamErrorNotCountedAsPass(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer backend.Close()

	fp, _ := NewFaultProxy(backend.URL, ChaosConfig{})
	rec := httptest.NewRecorder()
	fp.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("beklenen durum 500, gelen %d", rec.Code)
	}
	c := fp.Collector.Snapshot()
	if c.Passed != 0 || c.UpstreamError != 1 {
		t.Errorf("backend 5xx yanlış sayıldı: %+v", c)
	}
}

func TestFaultProxy_UnreachableBackendCountedAsUpstreamError(t *testing.T) {
	backend := httptest.NewServer(http.NotFoundHandler())
	url := backend.URL
	backend.Close() // adres artık kimse tarafından dinlenmiyor

	fp, _ := NewFaultProxy(url, ChaosConfig{})
	rec := httptest.NewRecorder()
	fp.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	if rec.Code != http.StatusBadGateway {
		t.Errorf("beklenen durum 502, gelen %d", rec.Code)
	}
	if c := fp.Collector.Snapshot(); c.Passed != 0 || c.UpstreamError != 1 {
		t.Errorf("ulaşılamayan backend yanlış sayıldı: %+v", c)
	}
}

func TestFaultProxy_DropClosesConnection(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("drop edilen istek backend'e ulaşmamalıydı")
	}))
	defer backend.Close()

	fp, _ := NewFaultProxy(backend.URL, ChaosConfig{DropRate: 1.0})
	front := httptest.NewServer(fp)
	defer front.Close()

	resp, err := front.Client().Get(front.URL + "/test")
	if err == nil {
		resp.Body.Close()
		t.Fatalf("bağlantı kesilmeliydi, yanıt geldi: %d", resp.StatusCode)
	}
	if c := fp.Collector.Snapshot(); c.Dropped != 1 {
		t.Errorf("beklenen 1 drop, gelen %+v", c)
	}
}

func TestFaultProxy_DropWithoutHijackerAborts(t *testing.T) {
	fp, _ := NewFaultProxy("http://127.0.0.1:1", ChaosConfig{DropRate: 1.0})
	rec := httptest.NewRecorder() // Hijack desteklemiyor

	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Fatalf("http.ErrAbortHandler panic'i bekleniyordu, gelen: %v", r)
		}
	}()
	fp.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	t.Fatalf("handler boş bir yanıtla (%d) geri döndü", rec.Code)
}

func TestFaultProxy_LatencyRespectsClientCancel(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("iptal edilen istek backend'e ulaşmamalıydı")
	}))
	defer backend.Close()

	fp, _ := NewFaultProxy(backend.URL, ChaosConfig{BaseLatency: 5 * time.Second})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/test", nil).WithContext(ctx)

	start := time.Now()
	fp.ServeHTTP(httptest.NewRecorder(), req)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("iptalden sonra gecikme sürdü: %v", elapsed)
	}
	if c := fp.Collector.Snapshot(); c.Total != 0 {
		t.Errorf("iptal edilen istek sayılmamalıydı: %+v", c)
	}
}
