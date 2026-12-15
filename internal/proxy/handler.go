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
		time.Sleep(delay)
	}

	if fp.config.ShouldDrop() {
		elapsed := time.Since(start)
		fp.Collector.RecordDrop(elapsed)
		log.Printf("[DROP] %s %s -> TCP bağlantısı aniden kesildi (%v)", r.Method, r.URL.Path, elapsed)
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err == nil {
				_ = conn.Close()
				return
			}
		}
		return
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

	fp.proxy.ServeHTTP(writer, r)
	elapsed := time.Since(start)
	fp.Collector.RecordPass(elapsed)
	log.Printf("[PASS] %s %s -> Hedefe iletildi (%v)", r.Method, r.URL.Path, elapsed)
}
