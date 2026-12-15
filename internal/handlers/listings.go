package handlers

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Jaspreet-5/go-journey/internal/httpx"
	"github.com/Jaspreet-5/go-journey/internal/middleware"
)

type Listing struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
}

type ListingHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewListingHandler(db *sql.DB, logger *slog.Logger) *ListingHandler {
	return &ListingHandler{
		db:     db,
		logger: logger,
	}
}

func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {

	rows, err := lh.db.QueryContext(r.Context(), `
			SELECT id, title, description,
			       price, city, created_at
			FROM listings
			ORDER BY created_at DESC
			LIMIT 50
		`)
	if err != nil {
		lh.logger.Error("query listings", "error", err)
		http.Error(w, "Internal server error", 500)
		return
	}
	defer rows.Close()

	items := make([]Listing, 0, 50)

	for rows.Next() {
		var l Listing

		err := rows.Scan(
			&l.ID,
			&l.Title,
			&l.Description,
			&l.Price,
			&l.City,
			&l.CreatedAt,
		)
		if err != nil {
			lh.logger.Error("scan listing", "error", err)
			http.Error(w, "Internal server error", 500)
			return
		}

		items = append(items, l)
	}

	if err := rows.Err(); err != nil {
		lh.logger.Info("iterate listings", "error", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(items); err != nil {
		lh.logger.Info("encode listings", "error", err)
	}
}

func (lh ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {

	var itemId string = r.PathValue("id")
	if itemId == "" {
		http.Error(w, "Invalid Request!", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	requestId := middleware.RequestIdFromContext(ctx)

	_, err := lh.db.ExecContext(ctx,
		`DELETE FROM listings WHERE id = $1`,
		itemId)

	if err != nil {
		lh.logger.Error("Delete failed - db.exec", "listing-id ", itemId, "request_id", requestId, "error", err)
		httpx.AppError(w, 500, "Something went wrong!", "not found or invalid id")
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (lh ListingHandler) Upload(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	requestId := middleware.RequestIdFromContext(ctx)

	var l Listing
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		lh.logger.Error("Failed to decode request body", "request_id", requestId, "err", err)
		httpx.AppError(w, http.StatusBadRequest, "invalid request", httpx.JsonMalformed)
		return
	}

	item := lh.db.QueryRowContext(ctx,
		`INSERT INTO listings (title, description, price, city)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		l.Title, l.Description, l.Price, l.City)

	var id string
	if err := item.Scan(&id); err != nil {
		lh.logger.Error("Product upload failed!", "request_id", requestId, "err", err)
		httpx.AppError(w, http.StatusInternalServerError, "product failed to upload", httpx.InternalError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	responseData := map[string]string{
		"id": id,
	}

	response := httpx.ResponseBody(true, "Prouduct uploaded!", responseData)
	json.NewEncoder(w).Encode(response)
}
