package dal

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type ColumnRepository interface {
	GetColumnsByBoard(ctx context.Context, boardID uint) ([]Column, error)
	GetColumnByKey(ctx context.Context, boardID uint, key string) (*Column, error)
	SeedDefaultColumnsForBoard(ctx context.Context, boardID uint) error
}

type columnRepository struct {
	db *gorm.DB
}

func NewColumnRepository(db *gorm.DB) ColumnRepository {
	return &columnRepository{db: db}
}

func (r *columnRepository) GetColumnsByBoard(ctx context.Context, boardID uint) ([]Column, error) {
	var cols []Column
	err := r.db.WithContext(ctx).
		Where("board_id = ?", boardID).
		Order(`"order" ASC`).
		Find(&cols).Error
	return cols, err
}

func (r *columnRepository) GetColumnByKey(ctx context.Context, boardID uint, key string) (*Column, error) {
	var col Column
	err := r.db.WithContext(ctx).
		Where("board_id = ? AND key = ?", boardID, key).
		First(&col).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &col, err
}

func (r *columnRepository) SeedDefaultColumnsForBoard(ctx context.Context, boardID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var count int64
		if err := tx.Model(&Column{}).
			Where("board_id = ?", boardID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {

			return nil
		}

		cols := []Column{
			{BoardID: boardID, Key: ColumnKeyTODO, Name: "Yapılacaklar", Order: 0},
			{BoardID: boardID, Key: ColumnKeyDOING, Name: "Yapılıyor", Order: 1},
			{BoardID: boardID, Key: ColumnKeyDONE, Name: "Yapıldı", Order: 2},
		}

		if err := tx.Create(&cols).Error; err != nil {
			return err
		}
		return nil
	})
}
