package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gotraining/dal"

	"gorm.io/gorm"
)

type ColumnsHandler struct {
	colRepo dal.ColumnRepository
}

func NewColumnsHandler(db *gorm.DB) *ColumnsHandler {
	return &ColumnsHandler{
		colRepo: dal.NewColumnRepository(db),
	}
}

// GET /boards/{boardId}/columns
func (h *ColumnsHandler) ListByBoard(w http.ResponseWriter, r *http.Request) {
	boardIDStr := r.PathValue("boardId")
	boardID, err := strconv.ParseUint(boardIDStr, 10, 64)
	if err != nil || boardID == 0 {
		http.Error(w, "invalid boardId", http.StatusBadRequest)
		return
	}

	cols, err := h.colRepo.GetColumnsByBoard(r.Context(), uint(boardID))
	if err != nil {
		http.Error(w, "failed to list columns", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(cols)
}
