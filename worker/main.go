package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	cpuThreshold   = 80.0
	memoryThreshold = 85.0
	diskThreshold  = 90.0
)

var logger *log.Logger

func init() {
	logger = log.New(os.Stdout, "[WORKER] ", log.LstdFlags)
}

func main() {
	// Validate environment variables
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		logger.Fatal("DB_URL environment variable not set")
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		logger.Fatal("REDIS_ADDR environment variable not set")
	}

	telegramToken := os.Getenv("TELEGRAM_TOKEN")
	telegramChatID := os.Getenv("TELEGRAM_CHAT_ID")
	if telegramToken == "" || telegramChatID == "" {
		logger.Println("Warning: TELEGRAM_TOKEN or TELEGRAM_CHAT_ID not set. Alerts will not be sent.")
	}

	// Connect to PostgreSQL
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := pgxpool.New(ctx, dbURL)
	cancel()
	if err != nil {
		logger.Fatalf("Failed to create connection pool: %v", err)
	}
	defer db.Close()

	// Test database connection
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	err = db.Ping(ctx)
	cancel()
	if err != nil {
		logger.Fatalf("Failed to ping database: %v", err)
	}
	logger.Println("Database connection established")

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	// Test Redis connection
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	err = rdb.Ping(ctx).Err()
	cancel()
	if err != nil {
		logger.Fatalf("Failed to connect to Redis: %v", err)
	}
	logger.Println("Redis connection established")

	// Create context for graceful shutdown
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	// Setup signal handler
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Println("Starting metric alert worker")

	// Subscribe to metrics channel
	sub := rdb.Subscribe(ctx, "metrics")
	defer sub.Close()

	go func() {
		<-sigChan
		logger.Println("Received shutdown signal")
		cancel()
	}()

	// Process incoming messages
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			logger.Println("Worker shutdown")
			return
		case msg := <-ch:
			if msg == nil {
				return
			}

			serverID := msg.Payload
			logger.Printf("Processing metrics for server: %s", serverID)

			if err := processMetricAlerts(ctx, db, serverID, telegramToken, telegramChatID); err != nil {
				logger.Printf("Error processing alerts for %s: %v", serverID, err)
			}
		}
	}
}

func processMetricAlerts(ctx context.Context, db *pgxpool.Pool, serverID, telegramToken, telegramChatID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var cpu, memory, disk float64
	var loadAvg float64

	// Get latest metrics
	err := db.QueryRow(ctx,
		`SELECT cpu, memory, disk, load_avg FROM metrics
         WHERE server_id = $1
         ORDER BY created_at DESC
         LIMIT 1`,
		serverID,
	).Scan(&cpu, &memory, &disk, &loadAvg)

	if err != nil {
		return fmt.Errorf("failed to query latest metrics: %w", err)
	}

	// Check thresholds and send alerts
	if cpu > cpuThreshold {
		alert := fmt.Sprintf("🔥 [%s] High CPU Usage: %.2f%% (threshold: %.2f%%)", serverID, cpu, cpuThreshold)
		logger.Println(alert)
		if err := sendAlert(telegramToken, telegramChatID, alert); err != nil {
			logger.Printf("Failed to send CPU alert: %v", err)
		}
	}

	if memory > memoryThreshold {
		alert := fmt.Sprintf("⚠️  [%s] High Memory Usage: %.2f%% (threshold: %.2f%%)", serverID, memory, memoryThreshold)
		logger.Println(alert)
		if err := sendAlert(telegramToken, telegramChatID, alert); err != nil {
			logger.Printf("Failed to send Memory alert: %v", err)
		}
	}

	if disk > diskThreshold {
		alert := fmt.Sprintf("💾 [%s] High Disk Usage: %.2f%% (threshold: %.2f%%)", serverID, disk, diskThreshold)
		logger.Println(alert)
		if err := sendAlert(telegramToken, telegramChatID, alert); err != nil {
			logger.Printf("Failed to send Disk alert: %v", err)
		}
	}

	if loadAvg > 4.0 {
		alert := fmt.Sprintf("📊 [%s] High Load Average: %.2f", serverID, loadAvg)
		logger.Println(alert)
		if err := sendAlert(telegramToken, telegramChatID, alert); err != nil {
			logger.Printf("Failed to send Load alert: %v", err)
		}
	}

	return nil
}

func sendAlert(telegramToken, chatID, message string) error {
	if telegramToken == "" || chatID == "" {
		return fmt.Errorf("telegram credentials not configured")
	}

	baseURL := "https://api.telegram.org"
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", baseURL, telegramToken)

	data := url.Values{}
	data.Set("chat_id", chatID)
	data.Set("text", message)
	data.Set("parse_mode", "HTML")

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API returned status %d", resp.StatusCode)
	}

	return nil
}
