package handler

import (
	"net/http"
	"reflect"

	"github.com/gofiber/fiber/v2"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/entity"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/logger"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/project"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

var ls = logger.Get()

func GetGameState(ctx *fiber.Ctx) error {
	gsm := gamestatemanager.Get()
	state, err := gsm.GetGameState()
	if err != nil {
		ls.ErrorWith(err).Msg("failed to fetch gamestate")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to fetch gamestate"))
	}
	resp := entity.GetGameStateResponse{
		Success:   true,
		GameState: state,
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}

func HandleSaveGame(ctx *fiber.Ctx) error {
	activeProject := project.GetActiveProjectManager().GetActiveProject()
	if activeProject == nil || reflect.ValueOf(activeProject).IsNil() {
		ls.Error().Msg("no project loaded for save")
		return ctx.Status(http.StatusNotFound).JSON(entity.NewErrorResponse("no project loaded for save"))
	}
	scene, err := gamestatemanager.Get().GetGamescene()
	if err != nil {
		ls.ErrorWith(err).Msg("no gamescene loaded for save")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("no gamescene loaded for save"))
	}
	err = activeProject.SaveGameSceneByParentAndName("", projectmanager.GameFile, &scene)
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to save game")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("internal server error"))
	}

	resp := entity.SaveGameResponse{
		Success: true,
		Message: "game state saved successfully",
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}

func HandleLoadGame(ctx *fiber.Ctx) error {
	activeProject := project.GetActiveProjectManager().GetActiveProject()
	if activeProject == nil || reflect.ValueOf(activeProject).IsNil() {
		ls.Error().Msg("no project loaded for scene loading")
		return ctx.Status(http.StatusNotFound).JSON(entity.NewErrorResponse("no project loaded for scene loading"))
	}
	scene, err := activeProject.LoadGameSceneByParentAndName("", projectmanager.GameFile)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to load game")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to load game"))
	}

	gsm := gamestatemanager.Get()
	err = gsm.LoadScene(scene)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to load game")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to load game"))
	}

	gamestate, err := gsm.GetGameState()
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to load game")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("internal server error"))
	}

	resp := entity.LoadGameResponse{
		Success:   true,
		GameState: gamestate,
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}
