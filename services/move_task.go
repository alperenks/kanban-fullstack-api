package services

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"gotraining/dal"
	"gotraining/database"
)

var errVersionConflict = errors.New("version conflict")

type moveTaskRequest struct {
	TargetColumnID uint     `json:"targetColumnId"`
	BeforeTaskID   *uint    `json:"beforeTaskId,omitempty"`
	AfterTaskID    *uint    `json:"afterTaskId,omitempty"`
	NewPosition    *float64 `json:"newPosition,omitempty"`
	IfMatchVersion *int     `json:"ifMatchVersion,omitempty"` // opsiyonel; header'dan da alınır
}

// PATCH /tasks/:id/move
func MoveTask(c *fiber.Ctx) error {
	// --- path param ---
	idStr := c.Params("id")
	taskID64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || taskID64 == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid task id"})
	}
	taskID := uint(taskID64)

	// --- body ---
	var req moveTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}
	if req.TargetColumnID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "targetColumnId is required"})
	}

	if hdr := c.Get("If-Match"); hdr != "" && req.IfMatchVersion == nil {
		if v, err := strconv.Atoi(hdr); err == nil {
			req.IfMatchVersion = &v
		}
	}

	// --- anchor exclusivity ---
	anchorCount := 0
	if req.BeforeTaskID != nil {
		anchorCount++
	}
	if req.AfterTaskID != nil {
		anchorCount++
	}
	if req.NewPosition != nil {
		anchorCount++
	}
	if anchorCount > 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "use only one of beforeTaskId, afterTaskId, or newPosition"})
	}
	if req.BeforeTaskID != nil && *req.BeforeTaskID == taskID {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "beforeTaskId cannot be the same as task id"})
	}
	if req.AfterTaskID != nil && *req.AfterTaskID == taskID {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "afterTaskId cannot be the same as task id"})
	}

	db := database.DB

	// --- mevcut task'ı ve hedef column'ı oku ---
	var task dal.Task
	if err := db.First(&task, "id = ?", taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "task not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load task"})
	}

	var targetCol dal.Column
	if err := db.First(&targetCol, "id = ?", req.TargetColumnID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "target column not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load target column"})
	}

	// --- board tutarlılığı ---
	if task.BoardID != targetCol.BoardID {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "task and target column belong to different boards"})
	}

	// --- anchor doğrulama: before/after varsa ayni board ve ayni target column olmalı ---
	var beforeTask, afterTask *dal.Task
	if req.BeforeTaskID != nil {
		var t dal.Task
		if err := db.First(&t, "id = ? AND board_id = ?", *req.BeforeTaskID, task.BoardID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "beforeTask not found in this board"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load beforeTask"})
		}
		if t.ColumnID != req.TargetColumnID {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "beforeTask does not belong to target column"})
		}
		beforeTask = &t
	}
	if req.AfterTaskID != nil {
		var t dal.Task
		if err := db.First(&t, "id = ? AND board_id = ?", *req.AfterTaskID, task.BoardID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "afterTask not found in this board"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load afterTask"})
		}
		if t.ColumnID != req.TargetColumnID {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "afterTask does not belong to target column"})
		}
		afterTask = &t
	}

	// --- yeni position hesabı ---
	newPos, err := computeNewPosition(db, task.BoardID, req.TargetColumnID, beforeTask, afterTask, req.NewPosition)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to compute new position"})
	}

	// --- Transaction: move + optimistic lock (opsiyonel) ---
	if err := db.Transaction(func(tx *gorm.DB) error {
		if req.IfMatchVersion != nil {
			res := tx.Model(&dal.Task{}).
				Where("id = ? AND version = ?", task.ID, *req.IfMatchVersion).
				Updates(map[string]any{
					"column_id": req.TargetColumnID,
					"position":  newPos,
					"version":   gorm.Expr("version + 1"),
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errVersionConflict
			}
		} else {
			// versiyon kontrolü olmadan
			if err := tx.Model(&dal.Task{}).
				Where("id = ?", task.ID).
				Updates(map[string]any{
					"column_id": req.TargetColumnID,
					"position":  newPos,
					"version":   gorm.Expr("version + 1"),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		if errors.Is(err, errVersionConflict) {
			// If-Match sağlandıysa 412 daha anlamlı
			return c.Status(fiber.StatusPreconditionFailed).JSON(fiber.Map{"error": "version conflict"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "move transaction failed"})
	}

	// --- güncel task'ı yeniden yükleyip döndür ---
	var updated dal.Task
	if err := db.First(&updated, "id = ?", task.ID).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load updated task"})
	}
	return c.Status(fiber.StatusOK).JSON(updated)
}

// Sıralama stratejisi:
// - beforeTask: (prev.position, before.position) arasında
// - afterTask:  (after.position, next.position) arasında
// - newPosition: direkt kullan
// - hiç anchor yoksa: sütunun sonuna (max+1)
func computeNewPosition(db *gorm.DB, boardID, columnID uint, beforeTask, afterTask *dal.Task, explicit *float64) (float64, error) {
	if explicit != nil {
		return *explicit, nil
	}

	// beforeTask varsa: önceki komşuyu bul
	if beforeTask != nil {
		var prev dal.Task
		err := db.
			Where("board_id = ? AND column_id = ? AND position < ?", boardID, columnID, beforeTask.Position).
			Order("position DESC").
			Limit(1).
			First(&prev).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}

		left := beforeTask.Position - 1.0
		if err == nil { // prev bulundu
			left = prev.Position
		}
		return mid(left, beforeTask.Position), nil
	}

	// afterTask varsa: sonraki komşuyu bul
	if afterTask != nil {
		var next dal.Task
		err := db.
			Where("board_id = ? AND column_id = ? AND position > ?", boardID, columnID, afterTask.Position).
			Order("position ASC").
			Limit(1).
			First(&next).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}

		right := afterTask.Position + 1.0
		if err == nil { // next bulundu
			right = next.Position
		}
		return mid(afterTask.Position, right), nil
	}

	// anchor yoksa: sütunun sonuna (max + 1)
	var max sql.NullFloat64
	if err := db.Model(&dal.Task{}).
		Where("board_id = ? AND column_id = ?", boardID, columnID).
		Select("MAX(position)").
		Scan(&max).Error; err != nil {
		return 0, err
	}
	if max.Valid {
		return max.Float64 + 1.0, nil
	}
	return 1.0, nil
}

func mid(a, b float64) float64 {
	return (a + b) / 2.0
}
