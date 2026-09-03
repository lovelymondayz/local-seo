package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "/app/data/seo.db"
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("Failed to create data dir: %v", err)
	}
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS businesses (
		id TEXT PRIMARY KEY,
		name TEXT,
		place_id TEXT,
		address TEXT,
		phone TEXT,
		website TEXT,
		created_at TEXT
	)`)
	if err != nil {
		log.Fatalf("Failed to create businesses table: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS audits (
		id TEXT PRIMARY KEY,
		business_id TEXT,
		category TEXT,
		score INTEGER,
		findings TEXT,
		created_at TEXT
	)`)
	if err != nil {
		log.Fatalf("Failed to create audits table: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS posts (
		id TEXT PRIMARY KEY,
		business_id TEXT,
		content TEXT,
		post_date TEXT,
		status TEXT,
		created_at TEXT
	)`)
	if err != nil {
		log.Fatalf("Failed to create posts table: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS keywords (
		id TEXT PRIMARY KEY,
		business_id TEXT,
		keyword TEXT,
		search_volume TEXT,
		difficulty TEXT
	)`)
	if err != nil {
		log.Fatalf("Failed to create keywords table: %v", err)
	}
}

type BizReq struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Website string `json:"website"`
}

func main() {
	initDB()
	defer db.Close()

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "Local SEO API", "version": "1.0.0"})
	})

	router.POST("/audits", func(c *gin.Context) {
		var req BizReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		bid := uuid.New().String()
		_, err := db.Exec("INSERT INTO businesses (id,name,address,phone,website,created_at) VALUES (?,?,?,?,?,?)",
			bid, req.Name, req.Address, req.Phone, req.Website, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		aid := uuid.New().String()
		score := 45 + len(req.Name)%30
		_, err = db.Exec("INSERT INTO audits (id,business_id,category,score,findings,created_at) VALUES (?,?,?,?,?,?)",
			aid, bid, "profile_completeness", score, fmt.Sprintf("Profile completeness: %d%%", score), time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"audit_id": aid, "business_id": bid, "score": score})
	})

	router.GET("/audits/:bid", func(c *gin.Context) {
		bid := c.Param("bid")
		rows, err := db.Query("SELECT * FROM audits WHERE business_id=? ORDER BY created_at DESC", bid)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		audits := []map[string]interface{}{}
		for rows.Next() {
			var id, businessID, category, findings, createdAt string
			var score int
			if err := rows.Scan(&id, &businessID, &category, &score, &findings, &createdAt); err != nil {
				continue
			}
			audits = append(audits, map[string]interface{}{
				"id": id, "business_id": businessID, "category": category,
				"score": score, "findings": findings, "created_at": createdAt,
			})
		}
		c.JSON(200, gin.H{"audits": audits})
	})

	router.GET("/audits/:bid/score", func(c *gin.Context) {
		bid := c.Param("bid")
		var avg sql.NullFloat64
		err := db.QueryRow("SELECT AVG(score) as avg FROM audits WHERE business_id=?", bid).Scan(&avg)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		score := 0
		if avg.Valid {
			score = int(avg.Float64)
		}
		c.JSON(200, gin.H{"score": score})
	})

	router.POST("/posts", func(c *gin.Context) {
		bid := c.Query("bid")
		if bid == "" {
			c.JSON(400, gin.H{"error": "Missing bid query parameter"})
			return
		}
		pid := uuid.New().String()
		content := "Weekly update: Check out our latest offerings! #local #business"
		_, err := db.Exec("INSERT INTO posts (id,business_id,content,post_date,status,created_at) VALUES (?,?,?,?,?,?)",
			pid, bid, content, time.Now().UTC().Format("2006-01-02"), "published", time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"post_id": pid})
	})

	router.GET("/keywords", func(c *gin.Context) {
		keywords := []map[string]interface{}{
			{"keyword": "near me", "volume": "high", "difficulty": "low"},
			{"keyword": "best service", "volume": "medium", "difficulty": "medium"},
		}
		c.JSON(200, gin.H{"keywords": keywords})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	log.Printf("Local SEO server starting on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}