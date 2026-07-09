package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/example/nw-mapper/pkg/database"
	"github.com/example/nw-mapper/pkg/servers"
)

func main() {
	// Initialize database connection
	dbDriver := getEnv("DB_DRIVER", "postgres")
	dbCfg := database.Config{
		Driver:   dbDriver,
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnvInt("DB_PORT", defaultDBPort(dbDriver)),
		User:     getEnv("DB_USER", "mapper"),
		Password: getEnv("DB_PASSWORD", "mapper_secure_pass_12345"),
		Database: getEnv("DB_NAME", "nw_mapper"),
		SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		MaxOpen:  getEnvInt("DB_MAX_OPEN_CONNECTIONS", 25),
		MaxIdle:  getEnvInt("DB_MAX_IDLE_CONNECTIONS", 5),
	}

	db, err := database.New(dbCfg)
	if err != nil {
		log.Printf("Warning: database unavailable, continuing without persistence: %v\n", err)
	} else {
		defer db.Close()
		log.Printf("Database connected successfully: %s %s:%d/%s\n", dbCfg.Driver, dbCfg.Host, dbCfg.Port, dbCfg.Database)
	}

	// Initialize HTTP server with database
	serverPort := normalizeAddr(getEnv("SERVER_PORT", ":8080"))
	server := servers.NewHTTPServer(serverPort)

	// Add database health check while the server is running.
	if db != nil {
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := db.Health(ctx); err != nil {
					log.Printf("Warning: Database health check failed: %v\n", err)
				}
				cancel()
			}
		}()
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting Network Mapper API server on %s\n", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v\n", err)
		}
	}()

	// Set up graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	fmt.Println("\nShutting down server...")

	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown error: %v\n", err)
	}

	log.Println("Server stopped gracefully")
}

// Helper functions to read environment variables
func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func defaultDBPort(driver string) int {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "sqlserver", "mssql", "sql-server":
		return 1433
	default:
		return 5432
	}
}

func normalizeAddr(addr string) string {
	if addr == "" || strings.HasPrefix(addr, ":") {
		return addr
	}
	return ":" + addr
}
