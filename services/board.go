package services

import (
	"gotraining/dal"
	"gotraining/database"
	"gotraining/types"

	"github.com/gofiber/fiber/v2"
)

func CreateBoard(c *fiber.Ctx) error {
	boardReq := new(types.BoardRequest)

	if err := c.BodyParser(boardReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	board := dal.Board{
		Name: boardReq.Name,
	}

	if err := dal.CreateBoardDb(&board); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create board"})
	}
	colRepo := dal.NewColumnRepository(database.DB) // database.DB: *gorm.DB
	if err := colRepo.SeedDefaultColumnsForBoard(c.Context(), uint(board.ID)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to seed default columns"})
	}

	return c.Status(fiber.StatusCreated).JSON(board)
}

func GetBoards(c *fiber.Ctx) error {
	var boards []dal.Board
	if err := database.DB.Find(&boards).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve boards"})
	}
	return c.JSON(boards)
}
func GetBoardById(c *fiber.Ctx) error {
	id := c.Params("id")
	var board dal.Board
	if err := database.DB.First(&board, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Board not found"})
	}
	return c.JSON(board)
}
func DeleteBoardById(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := database.DB.Delete(&dal.Board{}, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Board not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func UpdateBoardById(c *fiber.Ctx) error {
	id := c.Params("id")
	var board dal.Board
	if err := database.DB.First(&board, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Board not found"})
	}

	boardReq := new(types.BoardRequest)
	if err := c.BodyParser(boardReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	board.Key = boardReq.Key
	board.Name = boardReq.Name
	board.Order = boardReq.Order
	board.IsArchived = boardReq.IsArchived

	if err := database.DB.Save(&board).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update board"})
	}

	return c.JSON(board)
}
