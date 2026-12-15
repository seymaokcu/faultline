# ⚡ FaultLine

**FaultLine**, mikroservisler ve API'ler arasına tek bir binary olarak yerleşen, sıfır konfigürasyonlu **Chaos Engineering & Ağ Dayanıklılık Test Proxy'sidir**.

İstemcinizi gerçek backend yerine FaultLine'a yönlendirin; FaultLine her isteği hedefe iletirken gecikme, rastgele hata, bağlantı kopması ve yavaş ağ koşulları ekler. Böylece uygulamanızın timeout, retry ve hata yönetimi davranışını kod değiştirmeden test edebilirsiniz.

```mermaid
flowchart LR
    Client[İstemci / Frontend] -->|HTTP İstek| Proxy[⚡ FaultLine Proxy :8080]
    Proxy -->|1. Latency + Jitter| Engine{Kaos Motoru}
    Engine -->|2. TCP Drop| Drop((Bağlantı Kes))
    Engine -->|3. HTTP 503| Fail((Yapay Hata))
    Engine -->|4. Bandwidth Throttle| Target[Hedef API :3000]
```

## Kurulum

Go 1.27 veya üzeri gerekir.

```sh
go install github.com/seymaokcu/faultline/cmd/faultline@latest
```

Ya da kaynaktan derleyin:

```sh
git clone https://github.com/seymaokcu/faultline.git
cd faultline
go build -o faultline ./cmd/faultline
```

## Hızlı başlangıç

Depodaki örnek backend'i başlatın (`:3000`):

```sh
go run ./examples
```

Başka bir terminalde FaultLine'ı önüne koyun:

```sh
faultline -target http://localhost:3000 -latency 200ms -jitter 300ms -error-rate 0.1
```

İstekleri artık proxy üzerinden gönderin:

```sh
curl -i http://localhost:8080/api/health
```

Durdurmak için `Ctrl+C`'ye basın; FaultLine kapanırken bir dayanıklılık raporu yazdırır.

## Parametreler

| Flag | Varsayılan | Açıklama |
|---|---|---|
| `-target` | `http://localhost:3000` | İsteklerin iletileceği backend. `http://` veya `https://` ile başlamalı. |
| `-port` | `8080` | Proxy'nin dinleyeceği port (1–65535). |
| `-latency` | `0` | Her isteğe eklenen sabit gecikme (örn. `500ms`, `2s`). |
| `-jitter` | `0` | Gecikmeye eklenen `0` ile bu değer arasında rastgele süre. |
| `-error-rate` | `0` | İsteklerin hedefe gitmeden **HTTP 503** ile yanıtlanma olasılığı (`0.0`–`1.0`). |
| `-drop-rate` | `0` | TCP bağlantısının yanıt gönderilmeden **aniden kesilme** olasılığı (`0.0`–`1.0`). |
| `-bandwidth` | `0` | Yanıt gövdesi için saniyedeki maksimum bayt (`0` = sınırsız). |

Geçersiz değerler (aralık dışı oranlar, negatif süreler, şemasız hedef adres gibi) başlangıçta açıklayıcı bir hata ile reddedilir.

## Kurallar nasıl uygulanır

Her istek için sırasıyla:

1. **Gecikme:** `latency + rastgele(0, jitter)` kadar beklenir. İstemci bu sırada vazgeçerse istek backend'e iletilmez.
2. **Bağlantı kesme:** `drop-rate` olasılığıyla bağlantı yanıtsız kapatılır.
3. **Yapay hata:** Kesilmediyse `error-rate` olasılığıyla `503 Service Unavailable` döner.
4. **İletim:** Kalan istekler hedefe iletilir; `-bandwidth` verildiyse yanıt bu hızla akıtılır.

Adım 2 ve 3 art arda uygulandığı için gerçekleşen oranlar şöyledir:

| Sonuç | Olasılık |
|---|---|
| Bağlantı kesilir | `drop` |
| 503 döner | `(1 − drop) × error` |
| Hedefe iletilir | `(1 − drop) × (1 − error)` |

Örneğin `-drop-rate 0.1 -error-rate 0.2` ile isteklerin %10'u kesilir, %18'i 503 alır ve %72'si backend'e ulaşır.

> Bant genişliği sınırı yalnızca **yanıtlara** uygulanır; istek gövdeleri sınırlanmaz.

## Örnek senaryolar

```sh
# Yavaş ve tutarsız bir ağ: 1–3 saniye arası gecikme
faultline -latency 1s -jitter 2s

# Kararsız bir bağımlılık: isteklerin %30'u 503
faultline -error-rate 0.3

# Mobil ağ benzetimi: ~20 KB/s ve ara sıra kopan bağlantılar
faultline -bandwidth 20480 -drop-rate 0.05

# Farklı port ve uzak bir hedef
faultline -port 9090 -target https://staging-api.example.com
```

## Rapor

FaultLine `Ctrl+C` ile kapatıldığında şuna benzer bir özet yazdırır:

```
==================================================
          FAULTLINE DAYANIKLILIK RAPORU
==================================================
Çalışma Süresi   : 1m12.345s
Toplam İstek     : 250
  ├─ Başarılı    : 194
  ├─ 503 Hata    : 39
  ├─ Backend 5xx : 4
  └─ Bağlantı Kes: 13
--------------------------------------------------
Gecikme (P50)    : 412ms
Gecikme (P95)    : 1.38s
Gecikme (P99)    : 1.71s
==================================================
```

- **503 Hata:** FaultLine'ın `-error-rate` ile kendisinin ürettiği hatalar.
- **Backend 5xx:** Hedefe iletilen ama backend'in 5xx döndürdüğü (ya da backend'e ulaşılamadığı için 502 alan) istekler. Bunlar "Başarılı" sayılmaz.
- Gecikme sırasında istemcinin vazgeçtiği istekler backend'e iletilmez ve rapora dahil edilmez; logda `[CANCEL]` olarak görünür.

Gecikme değerleri, isteğin proxy'ye ulaşmasından FaultLine'ın onu tamamlamasına kadar geçen süredir.

## Geliştirme

```sh
go vet ./...
go test -race ./...
```

## Lisans

[MIT](LICENSE)
