package services

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"gotraining/dal"
	"gotraining/database"
)

func BackfillHandler(c *fiber.Ctx) error {
	if err := backfillTasks(database.DB); err != nil {
		log.Printf("backfill error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "backfill failed"})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}

// tasks.board_id veya tasks.column_id boş/0 ise düzeltir:
//   - Eğer task.ColumnID > 0 ise ilgili column'dan board_id'yi türetir.
//   - Eğer task.ColumnID == 0 ise (en basit strateji): tek board varsa onun TODO sütununa taşır.
//     Birden fazla board varsa, burada istediğin kurala göre yönlendirebilirsin.
func backfillTasks(db *gorm.DB) error {
	// 1) Tüm board'ları çek
	var boards []dal.Board
	if err := db.Find(&boards).Error; err != nil {
		return err
	}
	if len(boards) == 0 {
		// hiç board yoksa yapacak bir şey yok
		return nil
	}

	// Varsayılan: ilk board
	defaultBoard := boards[0]

	// O board için TODO sütununu bul
	var defaultTodo dal.Column
	if err := db.First(&defaultTodo, "board_id = ? AND key = ?", defaultBoard.ID, dal.ColumnKeyTODO).Error; err != nil {
		return err
	}

	// 2) Düzeltilecek task'ları çek
	var tasks []dal.Task
	if err := db.
		Where("board_id = 0 OR board_id IS NULL OR column_id = 0 OR column_id IS NULL").
		Find(&tasks).Error; err != nil {
		return err
	}

	// Sütun başına mevcut max position'ı cache’leyelim
	type key struct{ boardID, columnID uint }
	nextPos := map[key]float64{}

	for i := range tasks {
		t := &tasks[i]

		var targetBoardID uint
		var targetColumnID uint

		if t.ColumnID > 0 {
			// column'dan boardId türet
			var col dal.Column
			if err := db.First(&col, "id = ?", t.ColumnID).Error; err == nil {
				targetBoardID = col.BoardID
				targetColumnID = col.ID
			} else {
				// column bulunamadı -> default board'ın TODO'suna at
				targetBoardID = uint(defaultBoard.ID)
				targetColumnID = defaultTodo.ID
			}
		} else {
			// column yok → default board'ın TODO sütununa ata
			targetBoardID = uint(defaultBoard.ID)
			targetColumnID = defaultTodo.ID
		}

		// position ayarla (sütunun sonuna)
		k := key{boardID: targetBoardID, columnID: targetColumnID}
		if _, ok := nextPos[k]; !ok {
			var max float64
			row := db.Model(&dal.Task{}).
				Where("board_id = ? AND column_id = ?", targetBoardID, targetColumnID).
				Select("COALESCE(MAX(position), 0)").
				Row()
			_ = row.Scan(&max)
			nextPos[k] = max + 1.0
		}
		newPos := nextPos[k]
		nextPos[k] += 1.0

		// kaydı güncelle
		if err := db.Model(&dal.Task{}).
			Where("id = ?", t.ID).
			Updates(map[string]any{
				"board_id":  targetBoardID,
				"column_id": targetColumnID,
				"position":  newPos,
			}).Error; err != nil {
			return err
		}
	}

	return nil
}
