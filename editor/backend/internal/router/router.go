package router

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/handler"
)

func CreateRoutes(app *fiber.App) {
	app.Get("/ping", func(ctx *fiber.Ctx) error {
		return ctx.Status(http.StatusOK).JSON(fiber.Map{
			"data": "pong.",
		})
	})

	app.Get("/inputmapping", handler.GetInputMapping)

	app.Get("/game/logs", handler.HandleGameLogs)

	project := app.Group("/project")
	project.Post("/create", handler.CreateProjectHandler)
	project.Post("/load", handler.LoadProjectHandler)
	project.Post("/close", handler.CloseProjectHandler)
	project.Delete("/delete", handler.DeleteProjectHandler)
	project.Post("/prepare-run", handler.PrepareProjectRunHandler)

	game := app.Group("/game")
	game.Post("/save", handler.HandleSaveGame)
	game.Post("/load", handler.HandleLoadGame)
	game.Get("/state", handler.GetGameState)

	components := app.Group("/components")
	components.Get("/", handler.GetComponents)

	gameobjects := app.Group("/gameobjects")
	gameobjects.Post("/", handler.AddGameobject)
	gameobjects.Put("/:objectID", handler.UpdateGameobject)
	gameobjects.Post("/:objectID/duplicate", handler.DuplicateGameobject)
	gameobjects.Delete("/:objectID", handler.DeleteGameobject)

	objComponents := gameobjects.Group("/:objectID/components")
	objComponents.Post("/:componentName", handler.AddComponent)
	objComponents.Delete("/:componentName", handler.DeleteComponent)
	objComponents.Put("/:componentName", handler.UpdateComponent)
}
