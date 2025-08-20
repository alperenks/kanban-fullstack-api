package services

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"gotraining/dal"
	"gotraining/database"
)

type boardSnapshot struct {
	Board         dal.Board           `json:"board"`
	Columns       []dal.Column        `json:"columns"`
	TasksByColumn map[uint][]dal.Task `json:"tasksByColumn"`
}

// GET /boards/:id/snapshot
func GetBoardSnapshot(c *fiber.Ctx) error {
	idStr := c.Params("id")
	boardID64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || boardID64 == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid board id"})
	}
	boardID := uint(boardID64)

	db := database.DB

	// Board var mı?
	var board dal.Board
	if err := db.First(&board, "id = ?", boardID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "board not found"})
	}

	// Columns
	var cols []dal.Column
	if err := db.Where("board_id = ?", boardID).
		Order(`"order" ASC`).Find(&cols).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load columns"})
	}

	// Tasks (board bazlı, sütun içi position sırasıyla)
	var tasks []dal.Task
	if err := db.Where("board_id = ?", boardID).
		Order("column_id ASC, position ASC, id ASC").
		Find(&tasks).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load tasks"})
	}

	// Grupla
	tbc := make(map[uint][]dal.Task, len(cols))
	for _, t := range tasks {
		tbc[t.ColumnID] = append(tbc[t.ColumnID], t)
	}

	return c.JSON(boardSnapshot{
		Board:         board,
		Columns:       cols,
		TasksByColumn: tbc,
	})
}
