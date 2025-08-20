package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"gotraining/dal"
	"gotraining/database"
	"gotraining/services"
)

func main() {
	database.Connect()

	if err := database.DB.AutoMigrate(&dal.Board{}, &dal.Column{}, &dal.Task{}); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Content-Type, Authorization, Idempotency-Key, If-Match",
	}))

	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendString("ok") })

	app.Post("/tasks", services.CreateTask)
	app.Post("/board", services.CreateBoard)

	app.Get("/tasks", services.GetTasks)
	app.Get("/board", services.GetBoards)

	app.Get("/tasks/:id", services.GetTaskById)
	app.Get("/boards/:id", services.GetBoardById)

	app.Delete("/tasks/:id", services.DeleteTaskById)
	app.Delete("/boards/:id", services.DeleteBoardById)

	app.Put("/tasks/:id", services.UpdateTaskById)
	app.Put("/boards/:id", services.UpdateBoardById)

	app.Get("/boards/:id/columns", dal.GetColumnsByBoard)
	app.Patch("/tasks/:id/move", services.MoveTask)

	app.Get("/maintenance/backfill", services.BackfillHandler)
	app.Get("/boards/:id/snapshot", services.GetBoardSnapshot)

	app.Static("/", "./web")

	app.Listen(":3000")
}
