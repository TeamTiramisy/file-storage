package main

import (
	"file-storage-service/internal/app"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

// @title News App API
// @version 1.0
// @description API Server for File Storage Application

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by your JWT token, e.g. "Bearer <token>"
func main() {
	app.Run()
}
