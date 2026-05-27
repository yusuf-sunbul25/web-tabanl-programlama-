package models

import "time"

// ClassificationLevel - Gizlilik derecesi
type ClassificationLevel string

const (
	ClassifiedOpen        ClassificationLevel = "AÇIK"
	ClassifiedConfidential ClassificationLevel = "GİZLİ"
	ClassifiedSecret       ClassificationLevel = "ÇOK GİZLİ"
	ClassifiedTopSecret    ClassificationLevel = "ULTRA GİZLİ"
)

// Poll - Araştırma dosyası (anket)
type Poll struct {
	ID               int64               `db:"id"`
	Title            string              `db:"title"`
	Description      string              `db:"description"`
	Classification   ClassificationLevel `db:"classification"`
	ResearchCategory string              `db:"research_category"`
	CreatedAt        time.Time           `db:"created_at"`
	IsActive         bool                `db:"is_active"`
	Options          []Option
	TotalVotes       int
}

// Option - Seçenek
type Option struct {
	ID         int64  `db:"id"`
	PollID     int64  `db:"poll_id"`
	Text       string `db:"text"`
	VoteCount  int    `db:"vote_count"`
	Percentage float64
	BarWidth   int // CSS genişliği için (0-100)
}

// ResearchCategory - Araştırma kategorileri
var ResearchCategories = []string{
	"Teknoloji ve Yazılım",
	"Eğitim ve Kültür",
	"Sağlık ve Yaşam",
	"Ekonomi ve Finans",
	"Bilim ve Araştırma",
	"Sosyal ve Toplumsal",
	"Eğlence ve Spor",
	"Diğer",
}

// ClassificationLevels - Gizlilik dereceleri listesi
var ClassificationLevels = []ClassificationLevel{
	ClassifiedOpen,
	ClassifiedConfidential,
	ClassifiedSecret,
	ClassifiedTopSecret,
}
