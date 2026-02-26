package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Stock     int32     `json:"stock"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type BookInput struct {
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
	Stock  int32  `json:"stock"`
}

// employeeTokenMiddleware は X-EMPLOYEE-TOKEN ヘッダの存在チェックのみを行う（POC）。
// トークンの中身検証・DB照合は行わない。
func employeeTokenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-EMPLOYEE-TOKEN") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "X-EMPLOYEE-TOKEN header is required"})
			return
		}
		c.Next()
	}
}

func listBooksHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(),
			"SELECT id, title, author, stock, created_at, updated_at FROM books ORDER BY id")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		books := []Book{}
		for rows.Next() {
			var b Book
			if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Stock, &b.CreatedAt, &b.UpdatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			books = append(books, b)
		}
		c.JSON(http.StatusOK, books)
	}
}

func getBookHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var b Book
		err = db.QueryRowContext(c.Request.Context(),
			"SELECT id, title, author, stock, created_at, updated_at FROM books WHERE id = $1", id).
			Scan(&b.ID, &b.Title, &b.Author, &b.Stock, &b.CreatedAt, &b.UpdatedAt)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, b)
	}
}

func createBookHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input BookInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var b Book
		err := db.QueryRowContext(c.Request.Context(),
			"INSERT INTO books (title, author, stock) VALUES ($1, $2, $3) RETURNING id, title, author, stock, created_at, updated_at",
			input.Title, input.Author, input.Stock).
			Scan(&b.ID, &b.Title, &b.Author, &b.Stock, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, b)
	}
}

func updateBookHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var input BookInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var b Book
		err = db.QueryRowContext(c.Request.Context(),
			"UPDATE books SET title = $2, author = $3, stock = $4, updated_at = NOW() WHERE id = $1 RETURNING id, title, author, stock, created_at, updated_at",
			id, input.Title, input.Author, input.Stock).
			Scan(&b.ID, &b.Title, &b.Author, &b.Stock, &b.CreatedAt, &b.UpdatedAt)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, b)
	}
}

func deleteBookHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		result, err := db.ExecContext(c.Request.Context(),
			"DELETE FROM books WHERE id = $1", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
