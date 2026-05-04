package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

type Metric struct {
	ServerID    string    `json:"server_id"`
	Timestamp   time.Time `json:"timestamp"`
	CPU         float64   `json:"cpu"`
	Memory      float64   `json:"memory"`
	Disk        float64   `json:"disk"`
	NetworkIn   uint64    `json:"network_in"`
	NetworkOut  uint64    `json:"network_out"`
	Processes   int32     `json:"processes"`
	LoadAvg     float64   `json:"load_avg"`
}

const (
	defaultInterval = 10 * time.Second
	maxRetries      = 3
	retryDelay      = 2 * time.Second
)

func main() {
	logger := log.New(os.Stdout, "[AGENT] ", log.LstdFlags)

	// Validate environment variables
	serverID := os.Getenv("SERVER_ID")
	if serverID == "" {
		logger.Fatal("SERVER_ID environment variable not set")
	}

	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		logger.Fatal("API_URL environment variable not set")
	}

	logger.Printf("Starting monitoring agent for server: %s", serverID)
	logger.Printf("Sending metrics to: %s", apiURL)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup signal handler
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Main monitoring loop
	ticker := time.NewTicker(defaultInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Println("Context cancelled")
			return
		case <-sigChan:
			logger.Println("Received shutdown signal")
			return
		case <-ticker.C:
			m, err := collectMetrics(serverID, logger)
			if err != nil {
				logger.Printf("Error collecting metrics: %v", err)
				continue
			}

			if err := sendMetrics(ctx, apiURL, m, logger); err != nil {
				logger.Printf("Error sending metrics: %v", err)
			}
		}
	}
}

func collectMetrics(serverID string, logger *log.Logger) (*Metric, error) {
	m := &Metric{
		ServerID:  serverID,
		Timestamp: time.Now(),
	}

	// CPU metrics
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU percent: %w", err)
	}
	if len(cpuPercent) > 0 {
		m.CPU = cpuPercent[0]
	}

	// Memory metrics
	memStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("failed to get memory stats: %w", err)
	}
	m.Memory = memStat.UsedPercent

	// Disk metrics
	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, fmt.Errorf("failed to get disk usage: %w", err)
	}
	m.Disk = diskStat.UsedPercent

	// Network metrics
	netStat, err := net.IOCounters(false)
	if err != nil {
		return nil, fmt.Errorf("failed to get network stats: %w", err)
	}
	if len(netStat) > 0 {
		m.NetworkIn = netStat[0].BytesRecv
		m.NetworkOut = netStat[0].BytesSent
	}

	// Process count
	processes, err := process.Processes()
	if err != nil {
		return nil, fmt.Errorf("failed to get process count: %w", err)
	}
	m.Processes = int32(len(processes))

	// Load average
	loadAvg, err := cpu.LoadAvg()
	if err != nil {
		return nil, fmt.Errorf("failed to get load average: %w", err)
	}
	m.LoadAvg = loadAvg.Load1

	return m, nil
}

func sendMetrics(ctx context.Context, apiURL string, m *Metric, logger *log.Logger) error {
	body, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to marshal metrics: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", apiURL+"/metrics", bytes.NewBuffer(body))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("attempt %d: failed to send metrics: %w", attempt, err)
			if attempt < maxRetries {
				logger.Printf("Retrying in %v... %v", retryDelay, lastErr)
				time.Sleep(retryDelay)
				continue
			}
			return lastErr
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("attempt %d: received status code %d", attempt, resp.StatusCode)
			if attempt < maxRetries {
				logger.Printf("Retrying in %v... %v", retryDelay, lastErr)
				time.Sleep(retryDelay)
				continue
			}
			return lastErr
		}

		logger.Printf("Metrics sent successfully - CPU: %.2f%%, Memory: %.2f%%, Disk: %.2f%%", m.CPU, m.Memory, m.Disk)
		return nil
	}

	return lastErr
}
