package main

import (
	"antigraviti-konsorsiyum/database"
	"antigraviti-konsorsiyum/handlers"
	"antigraviti-konsorsiyum/models"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func formatTime(t time.Time) string {
	return t.Format("02 Jan 2006 — 15:04 UTC")
}

func classColor(level models.ClassificationLevel) string {
	switch string(level) {
	case "AÇIK":
		return "text-emerald-400 border-emerald-400"
	case "GİZLİ":
		return "text-yellow-400 border-yellow-400"
	case "ÇOK GİZLİ":
		return "text-orange-400 border-orange-400"
	case "ULTRA GİZLİ":
		return "text-red-400 border-red-400"
	default:
		return "text-slate-400 border-slate-400"
	}
}

func classCard(level models.ClassificationLevel) string {
	switch string(level) {
	case "AÇIK":
		return "border border-emerald-500/20 hover:border-emerald-500/40 shadow-[0_0_15px_rgba(52,211,153,0.02)] hover:shadow-[0_0_20px_rgba(52,211,153,0.08)]"
	case "GİZLİ":
		return "border border-yellow-500/20 hover:border-yellow-500/40 shadow-[0_0_15px_rgba(234,179,8,0.02)] hover:shadow-[0_0_20px_rgba(234,179,8,0.08)]"
	case "ÇOK GİZLİ":
		return "border border-orange-500/20 hover:border-orange-500/40 shadow-[0_0_15px_rgba(249,115,22,0.02)] hover:shadow-[0_0_20px_rgba(249,115,22,0.08)]"
	case "ULTRA GİZLİ":
		return "border border-red-500/30 hover:border-red-500/50 shadow-[0_0_20px_rgba(239,68,68,0.04)] hover:shadow-[0_0_25px_rgba(239,68,68,0.15)] animate-pulse-slow"
	default:
		return "border border-slate-800 hover:border-slate-700"
	}
}

func barColor(index int) string {
	colors := []string{
		"from-cyan-500 to-blue-500",
		"from-violet-500 to-purple-500",
		"from-emerald-500 to-teal-500",
		"from-orange-500 to-rose-500",
		"from-yellow-500 to-amber-500",
		"from-pink-500 to-fuchsia-500",
	}
	return colors[index%len(colors)]
}

func add(a, b int) int { return a + b }

func main() {
	log.SetPrefix("[GENEL-ANKET] ")
	log.Println("Sistem başlatılıyor...")

	if err := database.InitDB("./konsorsiyum.db"); err != nil {
		log.Fatalf("Veritabanı başlatılamadı: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Şablon fonksiyonlarını kaydet
	r.SetFuncMap(template.FuncMap{
		"formatTime": formatTime,
		"classColor": classColor,
		"classCard":  classCard,
		"barColor":   barColor,
		"add":        add,
	})

	// Tüm şablonları yükle (templates altındaki tüm .html dosyaları)
	r.LoadHTMLGlob("templates/**/*.html")

	// Statik dosyalar
	r.Static("/static", "./static")

	// ── ROTALAR ──────────────────────────────────────────────
	r.GET("/", handlers.IndexHandler)
	r.GET("/yeni-anket", handlers.CreatePollHandler)
	r.POST("/yeni-anket", handlers.CreatePollPostHandler)
	r.GET("/anket/:id", handlers.PollDetailHandler)
	r.POST("/anket/:id/oy", handlers.VoteHandler)
	r.GET("/anket/:id/sonuclar", handlers.PollResultsPartialHandler)
	r.GET("/parcali/anket-listesi", handlers.PollListPartialHandler)

	r.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	log.Println("═══════════════════════════════════════════")
	log.Println("  GENEL ANKET SİSTEMİ — AKTİF")
	log.Println("  Dinleme: http://localhost:8080")
	log.Println("  Sıfır-JS Oylama Sistemi v1.0")
	log.Println("═══════════════════════════════════════════")

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Sunucu başlatılamadı: %v", err)
	}
}
