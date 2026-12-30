package main

import (
	"os"

	"flag"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/gamelog"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/inputmapping"
	"github.com/krishnaZawar/LevelCraft/editor/backend/internal/router"
)

func main() {
	app := fiber.New()

	port := flag.Int("port", 3000, "the value of the port on which the service starts")

	flag.Parse()

	// The only consumer of this API is our own Electron client running
	// locally (dev server origin or a file:// packaged build), never a
	// public caller, so a permissive CORS policy is appropriate here.
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
	}))

	err := inputmapping.Load()
	if err != nil {
		panic(err)
	}

	// The orchestrator hands this process the builder's stdout as its own
	// stdin, so the running game's user-facing logs arrive here without
	// either of us relaying them. Reads for the life of the editor: the
	// pipe stays open across runs.
	go gamelog.Read(os.Stdin, gamelog.Get())

	router.CreateRoutes(app)

	err = app.Listen(":" + strconv.Itoa(*port))
	if err != nil {
		panic(err)
	}
}
