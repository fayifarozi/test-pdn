package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"strconv"

	"backend/internal/config"
	"backend/internal/person"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	raw, err := os.ReadFile(cfg.ProvincesFile)
	if err != nil {
		return err
	}

	var provinces map[string]string
	if err := json.Unmarshal(raw, &provinces); err != nil {
		return err
	}

	if provinces == nil {
		return errors.New("PROVINCES_FILE must contain a JSON object")
	}

	db, err := cfg.ConnectDB()
	if err != nil {
		return err
	}

	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()

	app := fiber.New()
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendFile("./static/index.html")
	})
	app.Post("/api/persons", person.Create(person.Repository{DB: db}, provinces))

	return app.Listen("127.0.0.1:" + strconv.Itoa(cfg.Port))
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
