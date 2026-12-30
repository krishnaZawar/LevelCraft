package handler

import (
	"net/http"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/entity"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/gamelog"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/gamestatemanager"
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
	gamestatemanager.Get().CloseScene()
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"message": "project closed successfully",
	})
}

func DeleteProjectHandler(ctx *fiber.Ctx) error {
	var req entity.DeleteProjectRequest
	err := ctx.BodyParser(&req)
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to parse request body")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}

	var projectManager projectmanager.ProjectManager = projectmanager.NewFileBasedProjectManager(getCompRegistry())

	// Load before deletion so that validation runs and it can be confirmed that it is a levelcraft project before deletion
	// if validation does not exist, arbitrary folders can be deleted as well then
	_, err = projectManager.LoadProject(req.Path)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to load project")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to delete project"))
	}

	err = projectManager.DeleteProject(req.Path)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to delete project")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to delete project"))
	}

	resp := entity.DeleteProjectResp{
		Msg: "project deleted successfully",
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}

func PrepareProjectRunHandler(ctx *fiber.Ctx) error {
	var req entity.PrepareProjectRunRequest
	err := ctx.BodyParser(&req)
	if err != nil {
		ls.ErrorWith(err).Msg("Failed to parse request body")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}
	if req.Name == "" {
		ls.Error().Msg("empty name passed for the project")
		return ctx.Status(http.StatusBadRequest).JSON(entity.NewErrorResponse("failed to parse body"))
	}

	// A run is about to start, so the console begins empty rather than
	// showing what the last one reported.
	gamelog.Get().Reset()

	activeProj := project.GetActiveProjectManager().GetActiveProject()

	var projectManager projectmanager.ProjectManager = projectmanager.NewFileBasedProjectManager(getCompRegistry())
	proj, err := projectManager.DuplicateProject(req.Path, req.Name, activeProj)
	if err != nil {
		ls.ErrorWith(err).Msg("failed to duplicate project")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to prepare project run"))
	}

	cleanup := func() {
		if err := projectManager.DeleteProject(
			filepath.Join(req.Path, req.Name),
		); err != nil {
			ls.ErrorWith(err).Msg("failed to cleanup temporary project")
		}
	}

	scene, err := gamestatemanager.Get().GetGamescene()
	if err != nil {
		cleanup()
		ls.ErrorWith(err).Msg("failed to load gamescene")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to prepare project run"))
	}

	err = proj.SaveGameSceneByParentAndName("", projectmanager.GameFile, &scene)
	if err != nil {
		cleanup()
		ls.ErrorWith(err).Msg("failed to save the updated game state")
		return ctx.Status(http.StatusInternalServerError).JSON(entity.NewErrorResponse("failed to prepare project run"))
	}

	resp := entity.PrepareProjectRunResp{
		Msg: "project run preparation successful",
	}

	return ctx.Status(http.StatusOK).JSON(resp)
}
