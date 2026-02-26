package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	db, err := initDB()
	if err != nil {
		log.Printf("DB connection init failed: %v", err)
	}

	r := gin.Default()

	// CORS middleware（開発環境向け暫定設定）
	// 詳細は README.md の「CORS 設定」セクションを参照
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3001", "http://localhost:3002"},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "X-EMPLOYEE-TOKEN"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", healthzHandler(db))

	// Employee routes（X-EMPLOYEE-TOKEN 必須）
	employee := r.Group("/employee")
	employee.Use(employeeTokenMiddleware())
	{
		employee.GET("/books", listBooksHandler(db))
		employee.GET("/books/:id", getBookHandler(db))
		employee.POST("/reservations", createReservationHandler(db))
		employee.GET("/reservations", listEmployeeReservationsHandler(db))
		employee.GET("/loans", listEmployeeLoansHandler(db))
	}

	// Admin routes（認証未実装：POC）
	admin := r.Group("/admin")
	{
		admin.GET("/books", listBooksHandler(db))
		admin.POST("/books", createBookHandler(db))
		admin.PATCH("/books/:id", updateBookHandler(db))
		admin.DELETE("/books/:id", deleteBookHandler(db))
		admin.GET("/reservations", adminListReservationsHandler(db))
		admin.POST("/reservations/:id/approve", adminApproveReservationHandler(db))
		admin.POST("/reservations/:id/reject", adminRejectReservationHandler(db))
		admin.GET("/loans", adminListLoansHandler(db))
	}

	port := getEnv("PORT", "8080")
	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func initDB() (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_NAME", "lldb"),
		getEnv("DB_USER", "lluser"),
		getEnv("DB_PASSWORD", "llpassword"),
	)
	return sql.Open("postgres", dsn)
}

func healthzHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db != nil {
			if err := db.Ping(); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"status": "ng",
					"db":     err.Error(),
				})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
