package main

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/habbazettt/receipto-backend/internal/adapters"
	"github.com/habbazettt/receipto-backend/internal/config"
	"github.com/habbazettt/receipto-backend/internal/controllers"
	rlog "github.com/habbazettt/receipto-backend/internal/logger"
	"github.com/habbazettt/receipto-backend/internal/metrics"
	"github.com/habbazettt/receipto-backend/internal/middleware"
	"github.com/habbazettt/receipto-backend/internal/repositories"
	"github.com/habbazettt/receipto-backend/internal/routes"
	"github.com/habbazettt/receipto-backend/internal/services"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	adaptor "github.com/gofiber/adaptor/v2"
	_ "github.com/habbazettt/receipto-backend/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Receipto API
// @version 1.0
// @description Receipto — Smart Receipt Scanner API
// @contact.name Hubbal Kholiq Habbaza
// @contact.email habbazahubbal@gmail.com
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	// Setup structured logger
	zlog, err := rlog.New("dev", zapcore.DebugLevel)
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
	defer zlog.Sync()

	zlog.Info("config_loaded", zap.String("cfg", cfg.Masked()))

	// Init database
	db, err := repositories.NewGormDB(cfg, zlog, true)
	if err != nil {
		zlog.Fatal("failed_to_connect_db", zap.Error(err))
	}
	defer func() {
		if cerr := repositories.CloseDB(db); cerr != nil {
			zlog.Warn("failed_to_close_db", zap.Error(cerr))
		}
	}()
	zlog.Info("gorm_initialized")

	// Init Minio client
	minioClient, err := adapters.NewMinioClient(cfg.MinioHost(), cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.IsMinioSecure())
	if err != nil {
		zlog.Fatal("failed_to_create_minio_client", zap.Error(err))
	}

	// Ensure bucket exists
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := minioClient.EnsureBucket(ctx, cfg.MinioBucket); err != nil {
		zlog.Fatal("failed_to_ensure_minio_bucket", zap.Error(err))
	}
	zlog.Info("minio_bucket_ready", zap.String("bucket", cfg.MinioBucket))

	// Init Fiber app
	app := fiber.New()

	// Global middlewares
	app.Use(requestid.New())
	rlog.RegisterMiddlewares(app, zlog)
	middleware.RegisterRateLimiter(app, cfg, zlog)

	// Metrics setup
	app.Use(metrics.MetricsMiddleware())
	metrics.RegisterMetricsEndpoint(app)

	// Swagger setup
	app.Static("/swagger", "./docs")

	if cfg.EnableSwagger {
		// point to the static swagger.json served at /swagger/swagger.json
		swaggerHandler := httpSwagger.Handler(
			httpSwagger.URL("/swagger/swagger.json"),
		)

		app.Get("/docs/*", adaptor.HTTPHandler(swaggerHandler))
		zlog.Info("swagger_enabled", zap.String("ui", "/docs/index.html"), zap.String("spec", "/swagger/swagger.json"))
	} else {
		zlog.Info("swagger_disabled")
	}

	// Setup repositories, services, controllers, and routes
	repos := repositories.NewRepositories(db)
	svcs := services.NewServices(repos)
	ctrls := controllers.NewControllers(svcs, zlog)
	routes.RegisterRoutes(app, zlog, ctrls, cfg)
	zlog.Info("routes_registered")

	// Start server
	port := cfg.Port
	zlog.Info("server_starting", zap.String("port", port))

	if err := app.Listen(":" + port); err != nil {
		zlog.Fatal("server_failed_to_start", zap.Error(err))
	}
}
