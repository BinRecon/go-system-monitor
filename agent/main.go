package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type Metric struct {
	ServerID string  `json:"server_id"`
	CPU      float64 `json:"cpu"`
	Memory   float64 `json:"memory"`
}

func main() {
	serverID := os.Getenv("SERVER_ID")
	api := os.Getenv("API_URL")

	for {
		cpuPercent, _ := cpu.Percent(0, false)
		memStat, _ := mem.VirtualMemory()

		m := Metric{
			ServerID: serverID,
			CPU:      cpuPercent[0],
			Memory:   memStat.UsedPercent,
		}

		body, _ := json.Marshal(m)
		http.Post(api+"/metrics", "application/json", bytes.NewBuffer(body))

		time.Sleep(10 * time.Second)
	}
}