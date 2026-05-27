package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// InitDB - Veritabanını başlatır ve tabloları oluşturur
func InitDB(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return fmt.Errorf("veritabanı açılamadı: %w", err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(time.Hour)

	if err := createTables(); err != nil {
		return fmt.Errorf("tablolar oluşturulamadı: %w", err)
	}

	if err := seedData(); err != nil {
		log.Printf("[UYARI] Örnek veri eklenemedi: %v", err)
	}

	log.Println("[SİSTEM] Veritabanı bağlantısı başarıyla kuruldu.")
	return nil
}

func createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS polls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		classification TEXT NOT NULL DEFAULT 'AÇIK',
		research_category TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		is_active INTEGER NOT NULL DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS options (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		poll_id INTEGER NOT NULL,
		text TEXT NOT NULL,
		FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS votes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		poll_id INTEGER NOT NULL,
		option_id INTEGER NOT NULL,
		voter_ip TEXT,
		voted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE,
		FOREIGN KEY (option_id) REFERENCES options(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_votes_poll ON votes(poll_id);
	CREATE INDEX IF NOT EXISTS idx_votes_option ON votes(option_id);
	CREATE INDEX IF NOT EXISTS idx_options_poll ON options(poll_id);
	`

	_, err := DB.Exec(schema)
	return err
}

// seedData - İlk çalışmada örnek veri ekler
func seedData() error {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM polls").Scan(&count)
	if err != nil || count > 0 {
		return err
	}

	// Örnek anket 1
	res, err := DB.Exec(`INSERT INTO polls (title, description, classification, research_category, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"Kuantum Vakum İtki Prototipi v2.3 Değerlendirmesi",
		"Laboratuvar-7'de geliştirilen vakum enerji dönüşüm modülünün uygulanabilirlik analizi. Casimir etkisi tabanlı itki sistemi.",
		"GİZLİ",
		"Vakum Enerji Dönüşümü",
		time.Now().Add(-48*time.Hour),
	)
	if err != nil {
		return err
	}
	pollID1, _ := res.LastInsertId()

	options1 := []string{
		"Yüksek Uygulanabilir — Faz-2 testlerine geçilebilir",
		"Orta Uygulanabilir — Ek kalibrasyon gerekli",
		"Düşük Uygulanabilir — Teorik çerçeve yeniden gözden geçirilmeli",
		"Uygulanamaz — Proje durdurulmalı",
	}
	optionIDs1 := make([]int64, len(options1))
	for i, opt := range options1 {
		r, err := DB.Exec("INSERT INTO options (poll_id, text) VALUES (?, ?)", pollID1, opt)
		if err != nil {
			return err
		}
		optionIDs1[i], _ = r.LastInsertId()
	}

	// Örnek oylar (anket 1)
	voteDist1 := []int{12, 8, 5, 2}
	for i, count := range voteDist1 {
		for j := 0; j < count; j++ {
			DB.Exec("INSERT INTO votes (poll_id, option_id, voter_ip) VALUES (?, ?, ?)",
				pollID1, optionIDs1[i], fmt.Sprintf("192.168.1.%d", 10+j))
		}
	}

	// Örnek anket 2
	res2, err := DB.Exec(`INSERT INTO polls (title, description, classification, research_category, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"Anti-Graviton Emitter Risk Seviyesi Analizi",
		"Prototipin çevre ortamına olan elektromanyetik etkisi ve personel güvenlik riski değerlendirmesi.",
		"ÇOK GİZLİ",
		"Graviton Manipülasyonu",
		time.Now().Add(-24*time.Hour),
	)
	if err != nil {
		return err
	}
	pollID2, _ := res2.LastInsertId()

	options2 := []string{
		"Minimal Risk — İzole ortamda güvenli",
		"Orta Risk — Özel koruyucu ekipman zorunlu",
		"Yüksek Risk — Sadece robot sistemlerle test edilmeli",
		"Kritik Risk — Testten derhal vazgeçilmeli",
	}
	optionIDs2 := make([]int64, len(options2))
	for i, opt := range options2 {
		r, _ := DB.Exec("INSERT INTO options (poll_id, text) VALUES (?, ?)", pollID2, opt)
		optionIDs2[i], _ = r.LastInsertId()
	}

	voteDist2 := []int{3, 14, 9, 1}
	for i, count := range voteDist2 {
		for j := 0; j < count; j++ {
			DB.Exec("INSERT INTO votes (poll_id, option_id, voter_ip) VALUES (?, ?, ?)",
				pollID2, optionIDs2[i], fmt.Sprintf("10.0.0.%d", 1+j))
		}
	}

	// Örnek anket 3
	res3, err := DB.Exec(`INSERT INTO polls (title, description, classification, research_category, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"Uzay-Zaman Bükme Vektörü Enerji Tüketimi",
		"Teorik bükme alanı oluşturmak için gereken enerji miktarı ve sürdürülebilirlik analizi.",
		"ULTRA GİZLİ",
		"Uzay-Zaman Bükümü",
		time.Now().Add(-2*time.Hour),
	)
	if err != nil {
		return err
	}
	pollID3, _ := res3.LastInsertId()

	options3 := []string{
		"Sürdürülebilir — Mevcut güç kaynakları yeterli",
		"Sınırda — Gelişmiş reaktör gerekiyor",
		"Sürdürülemez — Teorik olarak olası ama pratik değil",
	}
	optionIDs3 := make([]int64, len(options3))
	for i, opt := range options3 {
		r, _ := DB.Exec("INSERT INTO options (poll_id, text) VALUES (?, ?)", pollID3, opt)
		optionIDs3[i], _ = r.LastInsertId()
	}

	voteDist3 := []int{2, 7, 6}
	for i, count := range voteDist3 {
		for j := 0; j < count; j++ {
			DB.Exec("INSERT INTO votes (poll_id, option_id, voter_ip) VALUES (?, ?, ?)",
				pollID3, optionIDs3[i], fmt.Sprintf("172.16.0.%d", 5+j))
		}
	}

	log.Println("[SİSTEM] Örnek veriler başarıyla yüklendi.")
	return nil
}
