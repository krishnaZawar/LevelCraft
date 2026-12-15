package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/entity"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/project"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

func CreateProjectHandler(ctx *fiber.Ctx) error {
	var req entity.CreateProjectRequest

	err := ctx.BodyParser(&req)
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to parse request body")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}
	if req.Name == "" {
		ls.Error().Msg("empty name passed for the project")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}
	var projectManager projectmanager.ProjectManager = projectmanager.NewFileBasedProjectManager(getCompRegistry())
	proj, err := projectManager.CreateProject(req.Path, req.Name)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to create new project")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to create project"))
	}
	project.GetActiveProjectManager().SetActiveProject(proj)

	resp := entity.CreateProjectResp{
		Msg: "project created successfully",
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}

func LoadProjectHandler(ctx *fiber.Ctx) error {
	var req entity.OpenProjectRequest

	err := ctx.BodyParser(&req)
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to parse request body")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}

	var projectManager projectmanager.ProjectManager = projectmanager.NewFileBasedProjectManager(getCompRegistry())
	proj, err := projectManager.LoadProject(req.Path)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to load project")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to load project"))
	}
	project.GetActiveProjectManager().SetActiveProject(proj)

	resp := entity.OpenProjectResp{
		Msg: "project loaded successfully",
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}

func CloseProjectHandler(ctx *fiber.Ctx) error {
	project.GetActiveProjectManager().CloseActiveProject()
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"message": "project closed successfully",
	})
}
