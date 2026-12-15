package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/seymaokcu/faultline/internal/proxy"
)

func main() {
	target := flag.String("target", "http://localhost:3000", "Hedef backend sunucu adresi")
	port := flag.Int("port", 8080, "Proxy'nin dinleyeceği port")
	latency := flag.Duration("latency", 0, "Sabit taban gecikme (örn. 500ms, 2s)")
	jitter := flag.Duration("jitter", 0, "Rastgele ek gecikme aralığı (örn. 1000ms)")
	errorRate := flag.Float64("error-rate", 0.0, "HTTP 503 hata oranı (0.0 - 1.0)")
	dropRate := flag.Float64("drop-rate", 0.0, "Ani TCP bağlantı kopma oranı (0.0 - 1.0)")
	bandwidth := flag.Int("bandwidth", 0, "Saniyedeki maksimum bayt hızı (örn. 10240 = 10KB/s, 0 = sınırsız)")
	flag.Parse()

	cfg := proxy.ChaosConfig{
		BaseLatency:  *latency,
		Jitter:       *jitter,
		ErrorRate:    *errorRate,
		DropRate:     *dropRate,
		BandwidthBPS: *bandwidth,
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Geçersiz ayar:\n%v", err)
	}
	if *port < 1 || *port > 65535 {
		log.Fatalf("Geçersiz ayar: port 1 ile 65535 arasında olmalı: %d", *port)
	}

	fp, err := proxy.NewFaultProxy(*target, cfg)
	if err != nil {
		log.Fatalf("Hedef URL hatalı: %v", err)
	}

	addr := fmt.Sprintf(":%d", *port)
	server := &http.Server{
		Addr:              addr,
		Handler:           fp,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Arka planda sunucuyu başlat
	go func() {
		fmt.Printf("⚡ FaultLine Proxy çalışıyor: http://localhost%s -> %s\n", addr, *target)
		bw := "sınırsız"
		if cfg.BandwidthBPS > 0 {
			bw = fmt.Sprintf("%d B/s", cfg.BandwidthBPS)
		}
		fmt.Printf("   Kurallar | Latency: %v | Jitter: %v | Error: %.0f%% | Drop: %.0f%% | Bandwidth: %s\n",
			cfg.BaseLatency, cfg.Jitter, cfg.ErrorRate*100, cfg.DropRate*100, bw)
		fmt.Println("   (Durdurmak ve raporu görmek için Ctrl+C'ye basın)")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Sunucu hatası: %v", err)
		}
	}()

	// Ctrl+C (SIGINT / SIGTERM) sinyalini bekle
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)

	fp.Collector.PrintReport()
}
