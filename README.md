# 🗳️ Genel Anket Sistemi

> **Sıfır-JS, HTMX tabanlı, güvenlik sınıflandırmalı anket uygulaması**  
> Go · Gin · SQLite · HTMX · TailwindCSS

---

## ✨ Özellikler

- 🔒 **Güvenlik Sınıflandırması** — Her anket AÇIK / GİZLİ / ÇOK GİZLİ / ULTRA GİZLİ seviyelerinde işaretlenebilir
- ⚡ **Sıfır JavaScript** — Tüm dinamik işlemler HTMX ile sunucu tarafında çalışır
- 📊 **Canlı Sonuçlar** — Oy kullanıldığında sonuç barları anında güncellenir
- 🗃️ **SQLite Veritabanı** — Hafif, sıfır yapılandırma gerektiren yerel veritabanı
- 🎨 **Dark UI** — Modern, glassmorphism tarzı koyu tema arayüz

---

## 🛠️ Teknoloji Yığını

| Katman | Teknoloji |
|--------|-----------|
| Backend | Go 1.21+ · Gin Framework |
| Frontend | HTMX · TailwindCSS (CDN) |
| Veritabanı | SQLite (modernc sürücüsü) |
| Şablonlar | Go `html/template` |

---

## 🚀 Kurulum & Çalıştırma

### Gereksinimler
- [Go 1.21+](https://go.dev/dl/) kurulu olmalı

### Adımlar

```bash
# Repoyu klonla
git clone https://github.com/KULLANICI_ADINIZ/yusuf-sunbul-web.git
cd yusuf-sunbul-web

# Bağımlılıkları yükle
go mod download

# Uygulamayı başlat
go run .
```

Tarayıcıdan açın: **http://localhost:8080**

---

## 📁 Proje Yapısı

```
📦 proje
├── main.go                  # Uygulama giriş noktası, route tanımları
├── go.mod / go.sum          # Go modül bağımlılıkları
├── database/
│   └── database.go          # SQLite başlatma & şema oluşturma
├── handlers/
│   └── handlers.go          # HTTP handler fonksiyonları
├── models/
│   └── models.go            # Veri modelleri (Poll, Option, Vote)
└── templates/
    ├── layout/
    │   ├── header.html      # Sayfa başlığı & navigasyon
    │   └── footer.html      # Sayfa alt kısmı
    ├── pages/
    │   ├── index.html       # Ana sayfa — anket listesi
    │   ├── poll_create.html # Yeni anket oluşturma formu
    │   ├── poll_detail.html # Anket detay & oylama
    │   └── error.html       # Hata sayfası
    └── partials/
        ├── poll_list.html   # HTMX ile güncellenen anket listesi
        ├── results_bars.html# Sonuç çubukları (canlı)
        └── vote_result.html # Oy sonrası gösterim
```

---

## 🔗 Route'lar

| Metot | URL | Açıklama |
|-------|-----|----------|
| GET | `/` | Ana sayfa — tüm anketler |
| GET | `/yeni-anket` | Anket oluşturma sayfası |
| POST | `/yeni-anket` | Anket kaydetme |
| GET | `/anket/:id` | Anket detay sayfası |
| POST | `/anket/:id/oy` | Oy kullanma |
| GET | `/anket/:id/sonuclar` | Sonuç partial (HTMX) |
| GET | `/parcali/anket-listesi` | Anket listesi partial (HTMX) |

---

## 🏷️ Güvenlik Seviyeleri

| Seviye | Renk | Açıklama |
|--------|------|----------|
| AÇIK | 🟢 Yeşil | Herkese açık anket |
| GİZLİ | 🟡 Sarı | Kısıtlı erişim |
| ÇOK GİZLİ | 🟠 Turuncu | Gizli içerik |
| ULTRA GİZLİ | 🔴 Kırmızı | En yüksek gizlilik (animasyonlu) |

---

## 👤 Geliştirici

**Yusuf Sünbül**  
Antigraviti Konsorsiyum Projesi — 2026
