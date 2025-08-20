package dal

import (
	"gotraining/database"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	ColumnKeyTODO  = "TODO"
	ColumnKeyDOING = "DOING"
	ColumnKeyDONE  = "DONE"
)

// GET /boards/:id/columns
func GetColumnsByBoard(c *fiber.Ctx) error {
	idStr := c.Params("id")
	boardID64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || boardID64 == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid board id",
		})
	}
	boardID := uint(boardID64)

	var cols []Column
	if err := database.DB.
		Where("board_id = ?", boardID).
		Order(`"order" ASC`).
		Find(&cols).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list columns",
		})
	}

	return c.Status(fiber.StatusOK).JSON(cols)
}

type Column struct {
	ID         uint   `gorm:"primaryKey"`
	BoardID    uint   `gorm:"not null;index:idx_columns_board_order,priority:1"`
	Key        string `gorm:"type:text;not null"`
	Name       string `gorm:"type:text;not null"`
	Order      int    `gorm:"not null;index:idx_columns_board_order,priority:2"`
	IsArchived bool   `gorm:"not null;default:false"`
	CreatedAt  time.Time
	UpdatedAt  time.Time

	// İlişki: bir sütunda birden çok task olabilir
	Tasks []Task `gorm:"foreignKey:ColumnID"`
}
