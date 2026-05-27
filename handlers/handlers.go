package handlers

import (
	"antigraviti-konsorsiyum/database"
	"antigraviti-konsorsiyum/models"
	"database/sql"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// getPollWithOptions - Bir anketi seçenekleri ve oy sayılarıyla getirir
func getPollWithOptions(pollID int64) (*models.Poll, error) {
	poll := &models.Poll{}
	err := database.DB.QueryRow(`
		SELECT id, title, description, classification, research_category, created_at, is_active
		FROM polls WHERE id = ?`, pollID).Scan(
		&poll.ID, &poll.Title, &poll.Description,
		&poll.Classification, &poll.ResearchCategory,
		&poll.CreatedAt, &poll.IsActive,
	)
	if err != nil {
		return nil, err
	}

	rows, err := database.DB.Query(`
		SELECT o.id, o.text, COUNT(v.id) as vote_count
		FROM options o
		LEFT JOIN votes v ON o.id = v.option_id
		WHERE o.poll_id = ?
		GROUP BY o.id, o.text
		ORDER BY o.id`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totalVotes int
	for rows.Next() {
		var opt models.Option
		if err := rows.Scan(&opt.ID, &opt.Text, &opt.VoteCount); err != nil {
			return nil, err
		}
		opt.PollID = pollID
		totalVotes += opt.VoteCount
		poll.Options = append(poll.Options, opt)
	}

	poll.TotalVotes = totalVotes
	for i := range poll.Options {
		if totalVotes > 0 {
			poll.Options[i].Percentage = math.Round(float64(poll.Options[i].VoteCount)/float64(totalVotes)*1000) / 10
			poll.Options[i].BarWidth = int(math.Round(float64(poll.Options[i].VoteCount) / float64(totalVotes) * 100))
		}
	}

	return poll, nil
}

// getAllPolls - Tüm anketleri listeler
func getAllPolls() ([]models.Poll, error) {
	rows, err := database.DB.Query(`
		SELECT p.id, p.title, p.description, p.classification, p.research_category, p.created_at, p.is_active,
		       COUNT(v.id) as total_votes
		FROM polls p
		LEFT JOIN votes v ON p.id = v.poll_id
		GROUP BY p.id
		ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var polls []models.Poll
	for rows.Next() {
		var p models.Poll
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Description,
			&p.Classification, &p.ResearchCategory,
			&p.CreatedAt, &p.IsActive, &p.TotalVotes,
		); err != nil {
			return nil, err
		}
		polls = append(polls, p)
	}
	return polls, nil
}

// IndexHandler - Ana sayfa
func IndexHandler(c *gin.Context) {
	polls, err := getAllPolls()
	if err != nil {
		log.Printf("[HATA] Anketler yüklenemedi: %v", err)
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "Hata", "error": "Sistem hatası"})
		return
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Title":          "Anket Arşivi",
		"polls":          polls,
		"categories":     models.ResearchCategories,
		"classifications": models.ClassificationLevels,
		"now":            time.Now(),
	})
}

// PollDetailHandler - Anket detay sayfası
func PollDetailHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"Title": "Hata", "error": "Geçersiz anket kimliği"})
		return
	}

	poll, err := getPollWithOptions(id)
	if err == sql.ErrNoRows {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Title": "Hata", "error": "Anket bulunamadı"})
		return
	}
	if err != nil {
		log.Printf("[HATA] Anket yüklenemedi: %v", err)
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "Hata", "error": "Sistem hatası"})
		return
	}

	voted := c.Query("voted") == "true"
	errStr := c.Query("error")

	c.HTML(http.StatusOK, "poll_detail.html", gin.H{
		"Title": poll.Title,
		"poll":  poll,
		"voted": voted,
		"error": errStr,
		"now":   time.Now(),
	})
}

// CreatePollHandler - Yeni anket oluşturma sayfası
func CreatePollHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "poll_create.html", gin.H{
		"Title":           "Yeni Anket Oluştur",
		"categories":      models.ResearchCategories,
		"classifications": models.ClassificationLevels,
		"now":             time.Now(),
	})
}

// CreatePollPostHandler - Yeni anket kaydetme
func CreatePollPostHandler(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	classification := c.PostForm("classification")
	category := c.PostForm("research_category")
	options := c.PostFormArray("options[]")

	if title == "" || category == "" || len(options) < 2 {
		c.HTML(http.StatusBadRequest, "poll_create.html", gin.H{
			"Title":           "Yeni Anket Oluştur",
			"error":           "Başlık, kategori ve en az 2 seçenek zorunludur.",
			"categories":      models.ResearchCategories,
			"classifications": models.ClassificationLevels,
		})
		return
	}

	// Boş seçenekleri filtrele
	var validOptions []string
	for _, opt := range options {
		if opt != "" {
			validOptions = append(validOptions, opt)
		}
	}
	if len(validOptions) < 2 {
		c.HTML(http.StatusBadRequest, "poll_create.html", gin.H{
			"Title":           "Yeni Anket Oluştur",
			"error":           "En az 2 geçerli seçenek girilmelidir.",
			"categories":      models.ResearchCategories,
			"classifications": models.ClassificationLevels,
		})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("[HATA] Transaction başlatılamadı: %v", err)
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO polls (title, description, classification, research_category) VALUES (?, ?, ?, ?)`,
		title, description, classification, category)
	if err != nil {
		log.Printf("[HATA] Anket eklenemedi: %v", err)
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	pollID, _ := res.LastInsertId()

	for _, opt := range validOptions {
		_, err := tx.Exec("INSERT INTO options (poll_id, text) VALUES (?, ?)", pollID, opt)
		if err != nil {
			log.Printf("[HATA] Seçenek eklenemedi: %v", err)
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[HATA] Transaction commit hatası: %v", err)
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	log.Printf("[SİSTEM] Yeni anket oluşturuldu: ID=%d, Başlık=%s", pollID, title)
	c.Redirect(http.StatusSeeOther, "/anket/"+strconv.FormatInt(pollID, 10))
}

// VoteHandler - Oy gönderme (Standard POST - No JS)
func VoteHandler(c *gin.Context) {
	idStr := c.Param("id")
	pollID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/?error=Geçersiz istek")
		return
	}

	optionIDsStr := c.PostFormArray("option_ids")
	if len(optionIDsStr) == 0 {
		c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?error=Lütfen en az bir seçenek işaretleyin.")
		return
	}

	voterIP := c.ClientIP()

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("[HATA] Transaction başlatılamadı: %v", err)
		c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?error=Sistem hatası")
		return
	}
	defer tx.Rollback()

	var insertedIDs []int64
	for _, optIDStr := range optionIDsStr {
		optionID, err := strconv.ParseInt(optIDStr, 10, 64)
		if err != nil {
			continue
		}

		var belongs int
		err = tx.QueryRow("SELECT COUNT(*) FROM options WHERE id=? AND poll_id=?", optionID, pollID).Scan(&belongs)
		if err != nil || belongs == 0 {
			c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?error=Geçersiz seçenek")
			return
		}

		_, err = tx.Exec(
			"INSERT INTO votes (poll_id, option_id, voter_ip) VALUES (?, ?, ?)",
			pollID, optionID, voterIP,
		)
		if err != nil {
			log.Printf("[HATA] Oy kaydedilemedi: %v", err)
			c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?error=Oy kaydedilemedi")
			return
		}
		insertedIDs = append(insertedIDs, optionID)
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[HATA] Transaction commit hatası: %v", err)
		c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?error=Oy kaydedilemedi")
		return
	}

	log.Printf("[OY] Anket:%d, Seçenekler:%v, IP:%s", pollID, insertedIDs, voterIP)
	c.Redirect(http.StatusSeeOther, "/anket/"+idStr+"?voted=true")
}

// PollResultsPartialHandler - HTMX polling için sonuç fragment'i
func PollResultsPartialHandler(c *gin.Context) {
	idStr := c.Param("id")
	pollID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return
	}

	poll, err := getPollWithOptions(pollID)
	if err != nil {
		return
	}

	c.HTML(http.StatusOK, "results_bars.html", gin.H{
		"poll": poll,
	})
}

// PollListPartialHandler - HTMX için anket listesi fragment'i
func PollListPartialHandler(c *gin.Context) {
	polls, err := getAllPolls()
	if err != nil {
		return
	}
	c.HTML(http.StatusOK, "poll_list.html", gin.H{
		"polls": polls,
	})
}
