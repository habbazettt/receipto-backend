package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/habbazettt/receipto-backend/internal/config"
	"github.com/habbazettt/receipto-backend/internal/models"
	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewGormDB(cfg *config.Config, logger *zap.Logger, autoMigrate bool) (*gorm.DB, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if cfg.DatabaseDSN == "" {
		return nil, fmt.Errorf("database DSN is empty")
	}

	gormLog := gormlogger.New(
		zap.NewStdLog(logger),
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gormCfg := &gorm.Config{
		Logger: gormLog,
	}

	var db *gorm.DB
	var err error
	backoff := 500 * time.Millisecond
	maxAttempts := 8
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(cfg.DatabaseDSN), gormCfg)
		if err == nil {
			break
		}
		logger.Warn("gorm_open_failed", zap.Int("attempt", attempt), zap.Error(err))
		time.Sleep(backoff)
		backoff *= 2
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open gorm db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB from gorm: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(60 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	logger.Info("database_connected")

	if autoMigrate {
		logger.Info("running_auto_migrate")
		if err := db.AutoMigrate(
			&models.User{},
			&models.Receipt{},
			&models.Transaction{},
			&models.Category{},
			&models.Budget{},
			&models.Income{},
			&models.SavingsGoal{},
			&models.LabeledData{},
			&models.OAuthAccount{},
		); err != nil {
			logger.Warn("automigrate_failed", zap.Error(err))
		} else {
			logger.Info("auto_migrate_completed")
		}
	}

	return db, nil
}

func CloseDB(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
