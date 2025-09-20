package cmd

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/zuhrulumam/go-file-upload/business/domain"
	"github.com/zuhrulumam/go-file-upload/business/usecase"
	"github.com/zuhrulumam/go-file-upload/docs"
	"github.com/zuhrulumam/go-file-upload/handler/api"
)

var rootCmd = &cobra.Command{
	Use:   "file-upload",
	Short: "File upload service",
	Long:  "A file upload service built with Go",
	Run:   runServer,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringP("port", "p", "8080", "Server port")
	rootCmd.Flags().StringP("upload-dir", "d", "./uploads", "Upload directory")
}

func runServer(cmd *cobra.Command, args []string) {
	port, _ := cmd.Flags().GetString("port")
	uploadDir, _ := cmd.Flags().GetString("upload-dir")

	// Initialize Swagger docs
	docs.SwaggerInfo.Title = "File Upload Service API"
	docs.SwaggerInfo.Description = "A clean architecture file upload service built with Go"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:" + port
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	// Initialize domain
	d := domain.NewDomain(uploadDir)

	// Initialize usecase
	uc := usecase.NewUsecase(d)

	// Initialize handlers
	router := gin.Default()

	// Add Swagger middleware
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api.NewFileHandler(router, uc.FileUsecase)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	fmt.Printf("Server starting on port %s\n", port)
	fmt.Printf("Swagger documentation available at: http://localhost:%s/swagger/index.html\n", port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	fmt.Println("Server exited")
}
