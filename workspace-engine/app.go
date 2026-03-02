package workspaceengine

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"github.com/tilaxi/workspace-engine/handler"
	"github.com/tilaxi/workspace-engine/internal/config"
	"github.com/tilaxi/workspace-engine/repository"
	"github.com/tilaxi/workspace-engine/usecase"
)

func RunAPI() error {
	envs, err := config.LoadEnvironments()
	if err != nil {
		return err
	}

	postgresReadConn, err := sqlx.Connect("postgres", envs.ReadPostgresDSN)
	if err != nil {
		return err
	}

	postgresWriteConn, err := sqlx.Connect("postgres", envs.WritePostgresDSN)
	if err != nil {
		return err
	}

	// Initialize repository and use case here
	pgRepository := repository.NewPostgres(postgresReadConn, postgresWriteConn)
	useCase := usecase.NewUseCase(pgRepository)

	app := fiber.New()

	h := handler.NewHTTPHandler(useCase)
	h.Register(app)

	log.Fatal(app.Listen(":8080"))

	return nil
}
