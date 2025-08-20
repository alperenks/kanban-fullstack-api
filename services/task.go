package services

import (
	"gotraining/dal"
	"gotraining/database"
	"gotraining/types"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreateTask(c *fiber.Ctx) error {
	req := new(types.TaskRequest)
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json"})
	}
	if req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title is required"})
	}

	db := database.DB

	var boardID uint
	var columnID uint

	switch {
	case req.BoardID == nil && req.ColumnID == nil:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "either boardId or columnId is required"})

	case req.ColumnID != nil && req.BoardID == nil:
		var col dal.Column
		if err := db.First(&col, "id = ?", *req.ColumnID).Error; err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "column not found"})
		}
		boardID = col.BoardID
		columnID = col.ID

	case req.BoardID != nil && req.ColumnID == nil:
		var todo dal.Column
		if err := db.First(&todo, "board_id = ? AND key = ?", *req.BoardID, dal.ColumnKeyTODO).Error; err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "TODO column not found for board"})
		}
		boardID = uint(*req.BoardID)
		columnID = todo.ID

	default:
		var col dal.Column
		if err := db.First(&col, "id = ?", *req.ColumnID).Error; err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "column not found"})
		}
		if col.BoardID != uint(*req.BoardID) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "column does not belong to given board"})
		}
		boardID = uint(*req.BoardID)
		columnID = col.ID
	}

	// sütunun sonuna ekle
	position, err := nextPosition(db, boardID, columnID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to compute position"})
	}

	task := dal.Task{
		BoardID:     boardID,
		ColumnID:    columnID,
		Title:       req.Title,
		Description: req.Description,
		Position:    position,
	}
	if err := db.Create(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "create failed"})
	}
	return c.Status(fiber.StatusCreated).JSON(task)
}

func nextPosition(db *gorm.DB, boardID, columnID uint) (float64, error) {
	type rowType struct {
		Max float64
	}
	var r rowType
	if err := db.Model(&dal.Task{}).
		Where("board_id = ? AND column_id = ?", boardID, columnID).
		Select("COALESCE(MAX(position), 0) as max").
		Scan(&r).Error; err != nil {
		return 0, err
	}
	return r.Max + 1.0, nil
}

type sqlNullFloat struct {
	Float64 float64
	Valid   bool
}

func (s *sqlNullFloat) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		s.Valid = false
	case float64:
		s.Float64 = v
		s.Valid = true
	case []uint8:
		if f, err := strconv.ParseFloat(string(v), 64); err == nil {
			s.Float64 = f
			s.Valid = true
		}
	}
	return nil
}
func GetTasks(c *fiber.Ctx) error {
	var tasks []dal.Task
	if err := database.DB.Find(&tasks).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve tasks"})
	}
	return c.JSON(tasks)

}

func GetTaskById(c *fiber.Ctx) error {
	id := c.Params("id")
	var task dal.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}
	return c.JSON(task)
}

func DeleteTaskById(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := database.DB.Delete(&dal.Task{}, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func UpdateTaskById(c *fiber.Ctx) error {
	id := c.Params("id")
	var task dal.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}

	taskReq := new(types.TaskRequest)
	if err := c.BodyParser(taskReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	task.Title = taskReq.Title
	task.Description = taskReq.Description

	if err := database.DB.Save(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update task"})
	}
	return c.JSON(task)
}
