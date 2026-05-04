package main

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
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	db  *pgxpool.Pool
	rdb *redis.Client
	log *log.Logger
)

type Metric struct {
	ServerID    string    `json:"server_id" binding:"required"`
	Timestamp   time.Time `json:"timestamp" binding:"required"`
	CPU         float64   `json:"cpu" binding:"required"`
	Memory      float64   `json:"memory" binding:"required"`
	Disk        float64   `json:"disk"`
	NetworkIn   uint64    `json:"network_in"`
	NetworkOut  uint64    `json:"network_out"`
	Processes   int32     `json:"processes"`
	LoadAvg     float64   `json:"load_avg"`
}

type HealthResponse struct {
	Status string `json:"status"`
	Time   int64  `json:"time"`
}

type MetricResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func init() {
	log = log.New(os.Stdout, "[API] ", log.LstdFlags)
}

func main() {
	var err error

	// Connect to PostgreSQL
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err = pgxpool.New(ctx, dbURL)
	cancel()
	if err != nil {
		log.Fatalf("Failed to create connection pool: %v", err)
	}
	defer db.Close()

	// Test database connection
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	err = db.Ping(ctx)
	cancel()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Database connection established")

	// Create metrics table if not exists
	if err := createMetricsTable(db); err != nil {
		log.Fatalf("Failed to create metrics table: %v", err)
	}

	// Connect to Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		log.Fatal("REDIS_ADDR environment variable not set")
	}

	rdb = redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	// Test Redis connection
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	err = rdb.Ping(ctx).Err()
	cancel()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Redis connection established")

	// Setup Gin router
	router := gin.Default()

	// Middleware
	router.Use(loggingMiddleware())

	// Routes
	router.POST("/metrics", postMetric)
	router.GET("/metrics", getMetrics)
	router.GET("/health", getHealth)

	// HTTP Server
	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting API server on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	rdb.Close()
	log.Println("Server stopped")
}

func createMetricsTable(db *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
	CREATE TABLE IF NOT EXISTS metrics (
		id SERIAL PRIMARY KEY,
		server_id VARCHAR(255) NOT NULL,
		cpu FLOAT8,
		memory FLOAT8,
		disk FLOAT8,
		network_in BIGINT,
		network_out BIGINT,
		processes INT,
		load_avg FLOAT8,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_server_id_created_at ON metrics(server_id, created_at DESC);
	`

	_, err := db.Exec(ctx, query)
	return err
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		log.Printf("%s %s", c.Request.Method, c.Request.RequestURI)
		c.Next()
		log.Printf("%d %s", c.Writer.Status(), time.Since(start))
	}
}

func postMetric(c *gin.Context) {
	var m Metric
	if err := c.ShouldBindJSON(&m); err != nil {
		log.Printf("Invalid metric data: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Insert metric to database
	_, err := db.Exec(ctx,
		`INSERT INTO metrics(server_id, cpu, memory, disk, network_in, network_out, processes, load_avg, created_at)
         VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		m.ServerID, m.CPU, m.Memory, m.Disk, m.NetworkIn, m.NetworkOut, m.Processes, m.LoadAvg, m.Timestamp,
	)
	if err != nil {
		log.Printf("Failed to insert metric: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to store metric",
		})
		return
	}

	// Publish to Redis queue
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Publish(ctx, "metrics", m.ServerID).Err(); err != nil {
		log.Printf("Failed to publish to Redis: %v", err)
		// Don't fail the request, but log the error
	}

	c.JSON(http.StatusOK, MetricResponse{
		Status:  "ok",
		Message: fmt.Sprintf("Metric received for server %s", m.ServerID),
	})
}

func getMetrics(c *gin.Context) {
	serverID := c.Query("server_id")
	limit := c.DefaultQuery("limit", "100")

	if serverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "server_id query parameter is required",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := db.Query(ctx,
		`SELECT server_id, cpu, memory, disk, network_in, network_out, processes, load_avg, created_at
         FROM metrics
         WHERE server_id = $1
         ORDER BY created_at DESC
         LIMIT $2`,
		serverID, limit,
	)
	if err != nil {
		log.Printf("Failed to query metrics: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve metrics",
		})
		return
	}
	defer rows.Close()

	var metrics []Metric
	for rows.Next() {
		var m Metric
		if err := rows.Scan(&m.ServerID, &m.CPU, &m.Memory, &m.Disk, &m.NetworkIn, &m.NetworkOut, &m.Processes, &m.LoadAvg, &m.Timestamp); err != nil {
			log.Printf("Failed to scan metric: %v", err)
			continue
		}
		metrics = append(metrics, m)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating metrics: %v", err)
	}

	c.JSON(http.StatusOK, metrics)
}

func getHealth(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status: "up",
		Time:   time.Now().Unix(),
	})
}
