[English](README.md) | [Türkçe](README.tr.md)

# novarysearch

IETF HTTPBIS [`No-Vary-Search`](https://httpwg.org/http-extensions/draft-ietf-httpbis-no-vary-search.html) HTTP önbellekleme uzantısı (`draft-ietf-httpbis-no-vary-search`) için sıfır bağımlılıklı Go kütüphanesi.

Modern tarayıcılar (Chrome, Edge, Speculation Rules prefetch/prerender) ve HTTP önbellekleri/CDN'ler, önbellekteki yanıtları eşleştirirken izleme veya önemsiz sorgu parametrelerini ya da parametre sırasını yok saymak için `No-Vary-Search` kullanır. Bu paket, belirtimi yalnızca Go standart kütüphanesiyle uygular.

## Özellikler

- `No-Vary-Search` için RFC 9651 Structured Field Dictionary ayrıştırma ve kanonik serileştirme
- Belirtim veri modeli: `NoVaryParams`, `VaryParams`, `VaryOnKeyOrder`
- `Parse` / `Obtain` (çok satırlı başlık birleştirme dahil)
- WHATWG `application/x-www-form-urlencoded` sorgu ayrıştırma
- UTF-16 kod birimi anahtar sıralaması dahil, varyasyon yapılandırmasına göre URL eşdeğerliği
- `Equivalent` ile uyumlu kanonik `CacheKey` değerleri
- `net/http` yardımcıları: `SetHeader` ve yanıt middleware'i

## Kurulum

```bash
go get github.com/yilmazmurad/novarysearch
```

Go 1.23 veya sonrası gerekir.

## Kullanım

### Başlığı ayrıştırma

```go
cfg, err := novarysearch.Parse(`params=("utm_source" "utm_medium")`)
if err != nil {
    cfg = novarysearch.Default()
}

cfg = novarysearch.Obtain(resp.Header)
```

`Parse`, geçersiz sözdizimi veya geçersiz üye türlerinde `(Default(), err)` döner. `Obtain`, yinelenen `No-Vary-Search` alan satırlarını birleştirir; alan yoksa veya geçersizse `Default()` döner.

### URL karşılaştırma

```go
cfg, _ := novarysearch.Parse(`key-order, params=("utm_source")`)

same, err := cfg.EquivalentStrings(
    "https://example.com/search?q=go&utm_source=ad",
    "https://example.com/search?utm_source=news&q=go",
)
```

Varsayılan olmayan yapılandırmada sorgular `application/x-www-form-urlencoded` olarak ayrıştırılır. Varsayılan yapılandırmada ham sorgu dizeleri olduğu gibi karşılaştırılır; `/a` ile `/a?` ayrı kalır.

### Önbellek anahtarları

```go
key := cfg.CacheKey(requestURL)
// cfg.Equivalent(a, b) == (cfg.CacheKey(a) == cfg.CacheKey(b))
```

### net/http middleware

```go
cfg, _ := novarysearch.Parse(`params=("utm_source" "utm_medium")`)

mux := http.NewServeMux()
mux.HandleFunc("/", handler)

http.ListenAndServe(":8080", novarysearch.Middleware(cfg)(mux))
```

`Middleware`, `No-Vary-Search` başlığını yalnızca `cfg` varsayılan değilken yazar. Başlığı yanıt yazılmadan hemen önce uygular ve alan zaten ayarlıysa üzerine yazmaz; böylece alt işleyici daha özel bir değer verebilir.

`SetHeader` kanonik alan değerini yazar; `cfg` varsayılansa alanı kaldırır.

## Belirtim notları

Bu kütüphane Aralık 2026 IETF HTTPBIS taslağını izler:

- `key-order` bir Structured Field boolean olmalıdır. Yalın `key-order` ve `key-order=?1`, “anahtar sırasına göre vary etme” anlamına gelir.
- `params` ve `except`, string iç listeleri olmalıdır. `params=?1` gibi boolean değerler geçersizdir.
- `params` ve `except` birlikte bulunamaz.
- Bilinmeyen sözlük anahtarları ile öğe/iç liste parametreleri yok sayılır.
- Her `params` / `except` dizesi belirtimdeki “parse a key” algoritmasıyla çözülür: `+` boşluğa dönüşür, ardından WHATWG percent-decode ve BOM'suz UTF-8 decode uygulanır.
- Sorgu karşılaştırması Unicode NFC/NFD normalizasyonu yapmaz. Bozuk `%` kaçışları olduğu gibi kalır. Geçersiz UTF-8, U+FFFD olur.
- Anahtar sırası yok sayıldığında çiftler, WHATWG Infra UTF-16 kod birimi sırasıyla kararlı biçimde sıralanır.

`Default().Format()` boş dize döner; bu, başlığın geleneksel olarak yazılmamasıyla uyumludur.

## Testler

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Lisans

MIT. Bkz. [LICENSE](LICENSE).
