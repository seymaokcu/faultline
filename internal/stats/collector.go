package stats

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type Collector struct {
	mu        sync.Mutex
	total     int
	passed    int
	failed    int
	dropped   int
	upstream  int
	latencies []time.Duration
	startTime time.Time
}

// Counts, toplayıcının o anki sayaçlarının bir kopyasıdır.
type Counts struct {
	Total         int
	Passed        int
	Failed        int
	Dropped       int
	UpstreamError int
}

// Snapshot, sayaçların eşzamanlı kullanıma güvenli bir kopyasını döndürür.
func (c *Collector) Snapshot() Counts {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Counts{
		Total:         c.total,
		Passed:        c.passed,
		Failed:        c.failed,
		Dropped:       c.dropped,
		UpstreamError: c.upstream,
	}
}

// RecordUpstreamError, hedef backend'in kendisinin 5xx döndürdüğü
// (ya da hiç ulaşılamadığı için proxy'nin 502 ürettiği) istekleri kaydeder.
func (c *Collector) RecordUpstreamError(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total++
	c.upstream++
	c.latencies = append(c.latencies, d)
}

func NewCollector() *Collector {
	return &Collector{
		startTime: time.Now(),
	}
}

func (c *Collector) RecordPass(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total++
	c.passed++
	c.latencies = append(c.latencies, d)
}

func (c *Collector) RecordFail(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total++
	c.failed++
	c.latencies = append(c.latencies, d)
}

func (c *Collector) RecordDrop(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total++
	c.dropped++
	c.latencies = append(c.latencies, d)
}

func (c *Collector) PrintReport() {
	c.mu.Lock()
	defer c.mu.Unlock()

	duration := time.Since(c.startTime).Round(time.Millisecond)
	fmt.Println("\n==================================================")
	fmt.Println("          FAULTLINE DAYANIKLILIK RAPORU           ")
	fmt.Println("==================================================")
	fmt.Printf("Çalışma Süresi   : %v\n", duration)
	fmt.Printf("Toplam İstek     : %d\n", c.total)
	fmt.Printf("  ├─ Başarılı    : %d\n", c.passed)
	fmt.Printf("  ├─ 503 Hata    : %d\n", c.failed)
	fmt.Printf("  ├─ Backend 5xx : %d\n", c.upstream)
	fmt.Printf("  └─ Bağlantı Kes: %d\n", c.dropped)

	if len(c.latencies) > 0 {
		sort.Slice(c.latencies, func(i, j int) bool {
			return c.latencies[i] < c.latencies[j]
		})
		p50 := percentile(c.latencies, 0.50)
		p95 := percentile(c.latencies, 0.95)
		p99 := percentile(c.latencies, 0.99)

		fmt.Println("--------------------------------------------------")
		fmt.Printf("Gecikme (P50)    : %v\n", p50.Round(time.Millisecond))
		fmt.Printf("Gecikme (P95)    : %v\n", p95.Round(time.Millisecond))
		fmt.Printf("Gecikme (P99)    : %v\n", p99.Round(time.Millisecond))
	}
	fmt.Println("==================================================")
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}
