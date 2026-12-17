package main

import (
	"flag"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/handler"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/inputmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/project"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/router"
)

func main() {
	app := fiber.New()

	port := flag.Int("port", 3000, "the value of the port on which the service starts")
	projectPath := flag.String("project-path", "", "path of the project folder in the store")

	flag.Parse()

	// The only consumer of this API is our own player client running locally
	// (dev server origin or a file:// packaged build), never a public caller,
	// so a permissive CORS policy is appropriate here. The websocket needed
	// none of this; the input-mapping request is the first plain HTTP call the
	// player makes, and a browser holds that to the same-origin policy.
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET",
	}))

	err := inputmanager.LoadMapping()
	if err != nil {
		panic(err)
	}

	err = project.LoadProject(*projectPath)
	if err != nil {
		panic(fmt.Sprintf("failed to load project due to %+v", err))
	}

	err = handler.InitializeGameLoop(gamestatemanager.Get())
	if err != nil {
		panic(fmt.Sprintf("failed to initialize the game loop, %+v", err))
	}

	router.CreateRoutes(app)

	go handler.GameLoop()

	err = app.Listen(":" + strconv.Itoa(*port))
	if err != nil {
		panic(err)
	}
}
