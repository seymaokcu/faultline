# ⚡ FaultLine

**FaultLine**, mikroservisler ve API'ler arasına tek bir binary olarak yerleşen, sıfır konfigürasyonlu **Chaos Engineering & Ağ Dayanıklılık Test Proxy'sidir**.

```mermaid
flowchart LR
    Client[İstemci / Frontend] -->|HTTP İstek| Proxy[⚡ FaultLine Proxy :8080]
    Proxy -->|1. Latency + Jitter| Engine{Kaos Motoru}
    Engine -->|2. TCP Drop| Drop((Bağlantı Kes))
    Engine -->|3. HTTP 503| Fail((Yapay Hata))
    Engine -->|4. Bandwidth Throttle| Target[Hedef API :3000]