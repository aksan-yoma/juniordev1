package cmd

import (
	"fmt"
	"log"

	"github.com/aksan-yoma/juniordev1/internal/delivery/http/handler"
	"github.com/aksan-yoma/juniordev1/internal/delivery/http/router"
	"github.com/aksan-yoma/juniordev1/internal/infrastructure/database"
	"github.com/aksan-yoma/juniordev1/internal/infrastructure/repository"
	"github.com/aksan-yoma/juniordev1/internal/usecase"
	"github.com/aksan-yoma/juniordev1/pkg/config"
	"github.com/labstack/echo/v4"
	"github.com/spf13/cobra"
)

var (
	port string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	Long:  `Starts the REST API server on the specified port.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Load configuration
		cfg, err := config.Load()
		if err != nil {
			log.Fatalf("Failed to load configuration: %v", err)
		}

		// Override port from flag if provided
		if port != "" {
			cfg.Server.Port = port
		}

		// Initialize database
		db, err := database.NewDatabase(database.Config{
			Host:     cfg.Database.Host,
			Port:     cfg.Database.Port,
			User:     cfg.Database.User,
			Password: cfg.Database.Password,
			DBName:   cfg.Database.DBName,
			SSLMode:  cfg.Database.SSLMode,
			LogLevel: cfg.Database.LogLevel,
		})
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}

		// Initialize layers (Dependency Injection)
		productRepo := repository.NewProductRepository(db)
		productUseCase := usecase.NewProductUseCase(productRepo)
		productHandler := handler.NewProductHandler(productUseCase)

		// Initialize Echo
		e := echo.New()
		e.HideBanner = true

		// Setup routes
		router.SetupRoutes(e, productHandler)

		// Start server
		address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Printf("🚀 Server starting on http://%s", address)
		log.Printf("📚 API Documentation: http://%s/api/v1/products", address)
		log.Printf("💊 Health Check: http://%s/health", address)

		if err := e.Start(address); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to run the server on")
}
