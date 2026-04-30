package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
	db, _ := pgxpool.New(ctx, os.Getenv("DB_URL"))

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	sub := rdb.Subscribe(ctx, "metrics")

	for msg := range sub.Channel() {
		serverID := msg.Payload

		var cpu float64

		err := db.QueryRow(ctx,
			`SELECT cpu FROM metrics 
             WHERE server_id=$1 
             ORDER BY created_at DESC LIMIT 1`,
			serverID,
		).Scan(&cpu)

		if err != nil {
			continue
		}

		if cpu > 80 {
			sendAlert(fmt.Sprintf("🔥 High CPU on %s: %.2f%%", serverID, cpu))
		}
	}
}

func sendAlert(msg string) {
	token := os.Getenv("TELEGRAM_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/sendMessage?chat_id=%s&text=%s",
		token, chatID, msg,
	)

	_, err := http.Get(url)
	if err != nil {
		log.Println(err)
	}
}