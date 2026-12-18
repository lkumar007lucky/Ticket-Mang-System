package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"employee-support-portal/config"
	"employee-support-portal/database"
	"employee-support-portal/routes"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	// CLI: `go run . migrate up|down`
	if len(os.Args) >= 3 && os.Args[1] == "migrate" {
		switch os.Args[2] {
		case "up":
			applied, err := database.MigrateUp(ctx, pool)
			if err != nil {
				log.Fatalf("migrate up: %v", err)
			}
			log.Printf("applied %d migration(s): %s", len(applied), strings.Join(applied, ", "))
		case "down":
			v, err := database.MigrateDown(ctx, pool)
			if err != nil {
				log.Fatalf("migrate down: %v", err)
			}
			log.Printf("reverted: %q", v)
		default:
			log.Fatal("usage: migrate up|down")
		}
		return
	}

	if applied, err := database.MigrateUp(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	} else if len(applied) > 0 {
		log.Printf("applied migrations: %s", strings.Join(applied, ", "))
	}

	svc := services.New(pool, cfg)
	if err := services.Seed(ctx, pool, cfg, svc); err != nil {
		log.Fatalf("seed: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName:               "Employee Support Portal",
		ErrorHandler:          utils.ErrorHandler,
		BodyLimit:             (cfg.MaxUploadMB * 2) << 20, // exact per-file limit is enforced by the attachment service
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           60 * time.Second,
		DisableStartupMessage: true,
	})
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{Format: "${time} ${locals:requestid} ${ip} ${method} ${path} ${status} ${latency}\n", TimeFormat: "15:04:05"}))
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: strings.Join(cfg.CORSOrigins, ","),
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Authorization,Content-Type",
		MaxAge:       600,
	}))
	app.Use(limiter.New(limiter.Config{
		Max: 600, Expiration: time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return utils.NewError(fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests")
		},
	}))
	routes.Register(app, cfg, svc)

	go func() {
		log.Printf("listening on :%s (env=%s)", cfg.Port, cfg.Env)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
