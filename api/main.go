package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Metric struct {
	ServerID string  `json:"server_id"`
	CPU      float64 `json:"cpu"`
	Memory   float64 `json:"memory"`
}

func main() {
	db, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	r := gin.Default()

	r.POST("/metrics", func(c *gin.Context) {
		var m Metric
		if err := c.ShouldBindJSON(&m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		_, err := db.Exec(ctx,
			"INSERT INTO metrics(server_id, cpu, memory, created_at) VALUES ($1,$2,$3,$4)",
			m.ServerID, m.CPU, m.Memory, time.Now(),
		)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		// push to queue
		rdb.Publish(ctx, "metrics", m.ServerID)

		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "up"})
	})

	r.Run(":8080")
}