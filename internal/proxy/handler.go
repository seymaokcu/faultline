package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/seymaokcu/faultline/internal/stats"
)

type FaultProxy struct {
	target    *url.URL
	proxy     *httputil.ReverseProxy
	config    ChaosConfig
	Collector *stats.Collector
}

type throttledResponseWriter struct {
	http.ResponseWriter
	bytesPerSec int
}

func (tw *throttledResponseWriter) Write(b []byte) (int, error) {
	if tw.bytesPerSec <= 0 {
		return tw.ResponseWriter.Write(b)
	}

	const chunkSize = 256
	totalWritten := 0
	for len(b) > 0 {
		n := chunkSize
		if len(b) < n {
			n = len(b)
		}
		written, err := tw.ResponseWriter.Write(b[:n])
		totalWritten += written
		if err != nil {
			return totalWritten, err
		}
		if flusher, ok := tw.ResponseWriter.(http.Flusher); ok {
			flusher.Flush()
		}
		sleepDuration := time.Duration(float64(written) / float64(tw.bytesPerSec) * float64(time.Second))
		time.Sleep(sleepDuration)
		b = b[n:]
	}
	return totalWritten, nil
}

// Unwrap, http.ResponseController'ın alttaki writer'a (Flush, Hijack,
// deadline'lar) ulaşabilmesini sağlar.
func (tw *throttledResponseWriter) Unwrap() http.ResponseWriter {
	return tw.ResponseWriter
}

// statusRecorder, yanıtın gerçek durum kodunu yakalar; böylece backend'den
// gelen 5xx yanıtlar "başarılı" olarak sayılmaz.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	if sr.status == 0 {
		sr.status = code
	}
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	if sr.status == 0 {
		sr.status = http.StatusOK
	}
	return sr.ResponseWriter.Write(b)
}

func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

func NewFaultProxy(targetURL string, cfg ChaosConfig) (*FaultProxy, error) {
	parsedURL, err := ParseTarget(targetURL)
	if err != nil {
		return nil, err
	}

	return &FaultProxy{
		target:    parsedURL,
		proxy:     httputil.NewSingleHostReverseProxy(parsedURL),
		config:    cfg,
		Collector: stats.NewCollector(),
	}, nil
}

func (fp *FaultProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if delay := fp.config.CalculateDelay(); delay > 0 {
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-r.Context().Done():
			timer.Stop()
			log.Printf("[CANCEL] %s %s -> İstemci gecikme sırasında vazgeçti (%v)", r.Method, r.URL.Path, time.Since(start))
			return
		}
	}

	if fp.config.ShouldDrop() {
		elapsed := time.Since(start)
		fp.Collector.RecordDrop(elapsed)
		log.Printf("[DROP] %s %s -> TCP bağlantısı aniden kesildi (%v)", r.Method, r.URL.Path, elapsed)
		if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
			_ = conn.Close()
			return
		}
		// Hijack desteklenmiyorsa (ör. HTTP/2) net/http'nin standart yolu:
		// ErrAbortHandler ile panic, yanıt göndermeden bağlantıyı/akışı keser.
		panic(http.ErrAbortHandler)
	}

	if fp.config.ShouldFail() {
		elapsed := time.Since(start)
		fp.Collector.RecordFail(elapsed)
		log.Printf("[FAIL] %s %s -> 503 Service Unavailable (%v)", r.Method, r.URL.Path, elapsed)
		http.Error(w, "FaultLine: Injected 503 Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	var writer http.ResponseWriter = w
	if fp.config.BandwidthBPS > 0 {
		writer = &throttledResponseWriter{
			ResponseWriter: w,
			bytesPerSec:    fp.config.BandwidthBPS,
		}
	}
	rec := &statusRecorder{ResponseWriter: writer}

	fp.proxy.ServeHTTP(rec, r)
	elapsed := time.Since(start)

	if rec.status >= http.StatusInternalServerError {
		fp.Collector.RecordUpstreamError(elapsed)
		log.Printf("[UPSTREAM] %s %s -> Backend %d döndürdü (%v)", r.Method, r.URL.Path, rec.status, elapsed)
		return
	}
	fp.Collector.RecordPass(elapsed)
	log.Printf("[PASS] %s %s -> Hedefe iletildi, %d (%v)", r.Method, r.URL.Path, rec.status, elapsed)
}
