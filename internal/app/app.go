package app

import (
	"file-storage-service/internal/config"
	"file-storage-service/internal/handler"
	"file-storage-service/internal/repository"
	news "file-storage-service/internal/server"
	"file-storage-service/internal/service"
	"file-storage-service/pkg/storage"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang-migrate/migrate/v4"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/sirupsen/logrus"
)

func Run() {
	cfg, err := config.InitConfig()

	if err != nil {
		logrus.Fatalf("init config failed: %v", err.Error())
	}

	db, err := repository.NewPostgresDB(cfg.DB)

	if err != nil {
		logrus.Fatalf("init sqlx.DB failed: %v", err.Error())
	}

	if err := RunMigrations(cfg.DB); err != nil {
		logrus.Fatal("migration failed: %v", err.Error())
	}

	repos := repository.NewRepository(db)

	storageProvider, err := newStorageProvider(cfg)
	if err != nil {
		logrus.Fatal("failed to initialize storage provider: %v", err.Error())

		return
	}

	services := service.NewService(repos, storageProvider)
	handlers := handler.NewHandler(services)

	srv := new(news.Server)
	go func() {
		if err := srv.Run(cfg.Port, handlers.InitRouts()); err != nil {
			logrus.Fatalf("run server failed: %v", err.Error())
		}
	}()

	logrus.Println("News server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Println("News server shutting down")

	if err := srv.Shutdown(); err != nil {
		logrus.Fatalf("Error occured while http server: %s", err.Error())
	}

	if err := db.Close(); err != nil {
		logrus.Fatalf("Error occured while closing db: %s", err.Error())
	}
}

func RunMigrations(cfg config.DBConfig) error {

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)

	m, err := migrate.New("file://migrations", dsn)

	if err != nil {
		return err
	}

	if err := m.Up(); err == nil {
		logrus.Println("Migrations applied successfully!")
	}

	return err
}

func newStorageProvider(cfg *config.Config) (storage.Provider, error) {
	client, err := minio.New(cfg.FileStorage.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.FileStorage.AccessKey, cfg.FileStorage.SecretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, err
	}

	provider := storage.NewFileStorage(client, cfg.FileStorage.Bucket, cfg.FileStorage.Endpoint)

	return provider, nil
}
