package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Reservation は予約レコードを表す。
// user_id は未決定（POC）のため nullable。
type Reservation struct {
	ID        int64      `json:"id"`
	BookID    int64      `json:"bookId"`
	UserID    *int64     `json:"userId"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// Loan は貸出レコードを表す。
// user_id は未決定（POC）のため nullable。
// due_date は承認時に 14日固定で設定する（未決定事項：固定日数か管理者入力かは別セッションで決定）。
type Loan struct {
	ID         int64      `json:"id"`
	BookID     int64      `json:"bookId"`
	UserID     *int64     `json:"userId"`
	DueDate    time.Time  `json:"dueDate"`
	ReturnedAt *time.Time `json:"returnedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// scanReservation は *sql.Row / *sql.Rows から Reservation をスキャンするヘルパー。
func scanReservation(row interface {
	Scan(dest ...any) error
}) (Reservation, error) {
	var r Reservation
	var userID sql.NullInt64
	err := row.Scan(&r.ID, &r.BookID, &userID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	if userID.Valid {
		r.UserID = &userID.Int64
	}
	return r, nil
}

// scanLoan は *sql.Row / *sql.Rows から Loan をスキャンするヘルパー。
func scanLoan(row interface {
	Scan(dest ...any) error
}) (Loan, error) {
	var l Loan
	var userID sql.NullInt64
	var returnedAt sql.NullTime
	err := row.Scan(&l.ID, &l.BookID, &userID, &l.DueDate, &returnedAt, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return l, err
	}
	if userID.Valid {
		l.UserID = &userID.Int64
	}
	if returnedAt.Valid {
		l.ReturnedAt = &returnedAt.Time
	}
	return l, nil
}

// POST /employee/reservations
// 予約を作成する（status=pending）。user_id は未決定のため設定しない（POC）。
func createReservationHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			BookID int64 `json:"bookId" binding:"required"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		row := db.QueryRowContext(c.Request.Context(),
			`INSERT INTO reservations (book_id, status)
             VALUES ($1, 'pending')
             RETURNING id, book_id, user_id, status, created_at, updated_at`,
			input.BookID,
		)
		r, err := scanReservation(row)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, r)
	}
}

// GET /employee/reservations
// 予約一覧を返す（POC：user_id 未確定のため全件返却）。
func listEmployeeReservationsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(),
			`SELECT id, book_id, user_id, status, created_at, updated_at
             FROM reservations ORDER BY id`,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		reservations := []Reservation{}
		for rows.Next() {
			r, err := scanReservation(rows)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			reservations = append(reservations, r)
		}
		c.JSON(http.StatusOK, reservations)
	}
}

// GET /employee/loans
// 貸出一覧を返す（POC：user_id 未確定のため全件返却）。
func listEmployeeLoansHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(),
			`SELECT id, book_id, user_id, due_date, returned_at, created_at, updated_at
             FROM loans ORDER BY id`,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		loans := []Loan{}
		for rows.Next() {
			l, err := scanLoan(rows)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			loans = append(loans, l)
		}
		c.JSON(http.StatusOK, loans)
	}
}

// GET /admin/reservations?status=pending
// 予約一覧を返す。status クエリパラメータでフィルタ可能。
func adminListReservationsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")

		var (
			rows *sql.Rows
			err  error
		)
		if status != "" {
			rows, err = db.QueryContext(c.Request.Context(),
				`SELECT id, book_id, user_id, status, created_at, updated_at
                 FROM reservations WHERE status = $1 ORDER BY id`,
				status,
			)
		} else {
			rows, err = db.QueryContext(c.Request.Context(),
				`SELECT id, book_id, user_id, status, created_at, updated_at
                 FROM reservations ORDER BY id`,
			)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		reservations := []Reservation{}
		for rows.Next() {
			r, err := scanReservation(rows)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			reservations = append(reservations, r)
		}
		c.JSON(http.StatusOK, reservations)
	}
}

// POST /admin/reservations/:id/approve
// 予約を承認し、貸出（loan）を作成する。
// due_date は 14日固定（未決定事項）。
func adminApproveReservationHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		tx, err := db.BeginTx(c.Request.Context(), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback()

		// pending 状態の予約を取得
		var r Reservation
		var userID sql.NullInt64
		err = tx.QueryRowContext(c.Request.Context(),
			`SELECT id, book_id, user_id, status, created_at, updated_at
             FROM reservations WHERE id = $1`,
			id,
		).Scan(&r.ID, &r.BookID, &userID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if userID.Valid {
			r.UserID = &userID.Int64
		}

		if r.Status != "pending" {
			c.JSON(http.StatusConflict, gin.H{"error": "reservation is not pending"})
			return
		}

		// 予約ステータスを approved に更新
		err = tx.QueryRowContext(c.Request.Context(),
			`UPDATE reservations
             SET status = 'approved', updated_at = NOW()
             WHERE id = $1
             RETURNING id, book_id, user_id, status, created_at, updated_at`,
			id,
		).Scan(&r.ID, &r.BookID, &userID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if userID.Valid {
			r.UserID = &userID.Int64
		}

		// 貸出レコードを作成（due_date = 14日後固定、未決定事項）
		dueDate := time.Now().AddDate(0, 0, 14)
		_, err = tx.ExecContext(c.Request.Context(),
			`INSERT INTO loans (book_id, user_id, due_date)
             VALUES ($1, $2, $3)`,
			r.BookID, userID, dueDate,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, r)
	}
}

// POST /admin/reservations/:id/reject
// 予約を却下する。
func adminRejectReservationHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var r Reservation
		var userID sql.NullInt64
		err = db.QueryRowContext(c.Request.Context(),
			`UPDATE reservations
             SET status = 'rejected', updated_at = NOW()
             WHERE id = $1 AND status = 'pending'
             RETURNING id, book_id, user_id, status, created_at, updated_at`,
			id,
		).Scan(&r.ID, &r.BookID, &userID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err == sql.ErrNoRows {
			// 存在しない or pending でない
			var exists bool
			db.QueryRowContext(c.Request.Context(),
				`SELECT EXISTS(SELECT 1 FROM reservations WHERE id = $1)`, id,
			).Scan(&exists)
			if !exists {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			} else {
				c.JSON(http.StatusConflict, gin.H{"error": "reservation is not pending"})
			}
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if userID.Valid {
			r.UserID = &userID.Int64
		}

		c.JSON(http.StatusOK, r)
	}
}

// GET /admin/loans
// 貸出一覧（全件）を返す。
func adminListLoansHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(),
			`SELECT id, book_id, user_id, due_date, returned_at, created_at, updated_at
             FROM loans ORDER BY id`,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		loans := []Loan{}
		for rows.Next() {
			l, err := scanLoan(rows)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			loans = append(loans, l)
		}
		c.JSON(http.StatusOK, loans)
	}
}
