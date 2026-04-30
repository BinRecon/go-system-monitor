# 🚀 Go System Monitoring

A lightweight distributed system monitoring solution built with Go. This project is designed to collect, process, and visualize server performance metrics in real time.

---

## 🧩 Architecture Overview

This project follows a microservices-based architecture:

```
                +----------------------+
                |   Web Dashboard UI   |
                +----------+-----------+
                           |
                    REST / GraphQL API
                           |
        +------------------+------------------+
        |                                     |
+-------v--------+                   +--------v--------+
|   API Server   |                   |  Alert Engine   |
|   (Go)         |                   |  (Go Worker)    |
+-------+--------+                   +--------+--------+
        |                                     |
        |                                     |
+-------v--------+                   +--------v--------+
|   PostgreSQL   |                   |   Redis Queue   |
+----------------+                   +-----------------+

        ^
        |
+-------+--------+
| Agent (Go)     |
| Runs on nodes  |
+----------------+
```

### 🔹 Components

* **Agent**

  * Runs on target servers
  * Collects system metrics (CPU, RAM, Disk, etc.)
  * Sends data to API

* **API**

  * Receives metrics from agents
  * Stores data into database
  * Provides endpoints for data access

* **Worker**

  * Background processing
  * Can be extended for alerting, aggregation, etc.

* **Database**

  * Stores monitoring data
  * Initialized via `init.sql`

---

## 📁 Project Structure

```
go-system-monitor/
│
├── agent/
│   ├── main.go
│   └── go.mod
│
├── api/
│   ├── main.go
│   └── go.mod
│
├── worker/
│   ├── main.go
│   └── go.mod
│
├── docker-compose.yml
├── init.sql
└── README.md
```

---

## ⚙️ Requirements

* Go 1.20+
* Docker & Docker Compose

---

## 🐳 Run with Docker

```bash
docker-compose up --build
```

This will:

* Start API service
* Start Worker service
* Initialize database

---

## ▶️ Run Manually

### Run API

```bash
cd api
go run main.go
```

### Run Agent

```bash
cd agent
go run main.go
```

### Run Worker

```bash
cd worker
go run main.go
```

---

## 📡 Example Flow

1. Agent collects system metrics
2. Sends HTTP request to API
3. API stores data in database
4. Worker processes data (optional future features)

---

## 🔧 Future Improvements

* 📊 Dashboard (Grafana / custom UI)
* 🚨 Alerting system (CPU spike, memory usage, etc.)
* 🔐 Authentication & API security
* 📈 Historical graph visualization
* 🧠 AI-based anomaly detection

---

## 🤝 Contributing

Pull requests are welcome! For major changes, please open an issue first to discuss what you would like to change.

---

## 📜 License

This project is open-source and available under the MIT License.

---

## 👨‍💻 Author

**Shuvo Halder**

GitHub: [https://github.com/shuvo-halder](https://github.com/shuvo-halder)

---

## ⭐ Support

If you like this project, give it a ⭐ on GitHub!
