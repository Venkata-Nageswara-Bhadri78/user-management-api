package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"well-found-api/config"
	"well-found-api/internal/logger"
	"well-found-api/internal/middleware"
	"well-found-api/internal/handler"
	"well-found-api/internal/repository"
	"well-found-api/internal/service"
	"well-found-api/internal/routes"
)

func main() {
	// 1. Initialize Logger
	logger.InitLogger()
	defer func() {
		_ = logger.Log.Sync()
	}()

	// 2. Load Configuration
	cfg := config.LoadConfig()

	// 3. Connect to Database (MySQL)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	logger.Log.Info("Connecting to database...", zap.String("host", cfg.DBHost), zap.String("port", cfg.DBPort))
	
	var db *sql.DB
	var err error
	
	// Retry connection for docker-compose startup synchronizations
	for i := 0; i < 15; i++ {
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		logger.Log.Warn("Database not ready, retrying in 2 seconds...", zap.Error(err))
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		logger.Log.Fatal("Failed to connect to database after retries", zap.Error(err))
	}
	defer db.Close()

	// 4. Run database migrations
	if err := runMigrations(db); err != nil {
		logger.Log.Fatal("Failed to run database migrations", zap.Error(err))
	}
	logger.Log.Info("Database migrations completed successfully")

	// 5. Initialize Validator
	val := validator.New()
	_ = val.RegisterValidation("is-dob", func(fl validator.FieldLevel) bool {
		dobStr := fl.Field().String()
		dob, err := time.Parse("2006-01-02", dobStr)
		if err != nil {
			return false
		}
		// Must be a valid date in the past
		return dob.Before(time.Now())
	})

	// 6. Setup Layers (Repository -> Service -> Handler)
	repo := repository.NewUserRepository(db)
	srv := service.NewUserService(repo)
	hnd := handler.NewUserHandler(srv, val)

	// 7. Initialize Fiber App
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			logger.Log.Error("Fiber handler error", zap.Error(err))
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// 8. Register Middlewares
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())

	// 9. Register Routes
	routes.SetupRoutes(app, hnd)

	// 10. Start Server
	addr := ":" + cfg.Port
	logger.Log.Info("Starting server...", zap.String("addr", addr))
	if err := app.Listen(addr); err != nil {
		logger.Log.Fatal("Server failed to start", zap.Error(err))
	}
}

func runMigrations(db *sql.DB) error {
	migrationPath := "db/migrations/000001_create_users_table.up.sql"
	content, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("unable to read migration file: %w", err)
	}

	_, err = db.Exec(string(content))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	return nil
}
