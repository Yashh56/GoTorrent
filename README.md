# 💧 GoTorrent: A High-Performance BitTorrent Client in Go

GoTorrent is a robust, feature-rich BitTorrent client built from the ground up in Go. It features a powerful, concurrent backend daemon and can be controlled via a command-line interface (CLI) or a sleek, real-time web dashboard built with React and Next.js.

*The GoTorrent web dashboard provides a real-time view of all active downloads.*

---

## ✨ Features

GoTorrent is a fully functional, multi-featured BitTorrent client with a professional architecture:

- **Client-Server Architecture**: The application is split into a persistent background daemon (`gotorrentd`) that manages all downloads and a lightweight CLI/API client (`gotorrent`) for user interaction.

- **Concurrent Downloads**: The daemon is multi-threaded using goroutines and can download multiple torrents simultaneously with high performance.

- **Database Persistence**: The client remembers torrents and their progress using a built-in SQLite database, allowing downloads to be resumed even after a restart.

- **Full Lifecycle Management**: Users can add, list, pause, resume, and remove torrents via the CLI or API. The remove command also supports an optional `--delete-data` flag.

- **Advanced Hybrid Peer Discovery**: The client discovers peers using a resilient, hybrid approach. It queries traditional Trackers (over both HTTP & UDP) while simultaneously querying the global Distributed Hash Table (DHT) network.

- **Dual Interface**: The daemon can be controlled via both a Command-Line Interface (CLI) and a Web API, which powers a real-time web dashboard.

- **Real-Time Web Dashboard**: A modern, responsive frontend built with Next.js and React that provides a graphical interface for managing torrents and viewing live statistics, with updates pushed in real-time via WebSockets.

---

## 🏗️ System Architecture

GoTorrent uses a decoupled client-server model. The `gotorrentd` daemon is the core of the application, handling all the heavy lifting. The `gotorrent` CLI and the web dashboard act as remote controls, communicating with the daemon via RPC and a REST API, respectively.

![System Architecture](./assets//System%20Architecture.png)


---

## 🛠️ Technology Stack

### Backend

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Core Language** | Go (Golang) | High performance and excellent concurrency model |
| **Database** | SQLite (modernc.org/sqlite) | Embedded, CGO-free database for persistent torrent state |
| **RPC** | net/rpc | Efficient communication between CLI and daemon |
| **HTTP Router** | go-chi/chi | REST API routing |
| **WebSockets** | gorilla/websocket | Real-time updates to the web dashboard |
| **DHT** | anacrolix/dht/v2 | Joining the global BitTorrent DHT network |

### Frontend

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Framework** | React & Next.js | Modern, server-rendered user interface |
| **Language** | TypeScript | Type-safe frontend code |
| **Styling** | Tailwind CSS | Utility-first styling |
| **HTTP Client** | Axios | Making HTTP requests to the backend API |

### DevOps

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Containerization** | Docker | Consistent development and deployment environment |
| **Orchestration** | Docker Compose | Multi-container application management |

---

## 🚀 Getting Started

To get a local copy up and running, follow these simple steps.

### Prerequisites

**Option 1: Docker (Recommended)**
- **Docker**: Version 20.10 or later
- **Docker Compose**: Version 2.0 or later

**Option 2: Manual Installation**
- **Go**: Version 1.18 or later
- **Node.js**: Version 16 or later (for the web dashboard)

---

## 🐳 Quick Start with Docker (Recommended)

The easiest way to run GoTorrent is using Docker Compose, which automatically sets up both the backend and frontend in isolated containers.

### 1. Clone the repository

```bash
git clone https://github.com/Yashh56/GoTorrent.git
cd GoTorrent
```

### 2. Start with Docker Compose

```bash
docker-compose up --build
```

This single command will:
- Build the backend daemon container
- Build the frontend dashboard container
- Start both services with proper networking
- Set up persistent volumes for downloads and database

The services will be available at:
- **Web Dashboard**: `http://localhost:3000`
- **Backend API**: `http://localhost:8080`

### 3. Stop the services

```bash
# Stop and remove containers
docker-compose down

# Stop and remove containers, volumes, and downloaded data
docker-compose down -v
```

### 4. View logs

```bash
# View all logs
docker-compose logs

# View backend logs only
docker-compose logs backend

# View frontend logs only
docker-compose logs frontend

# Follow logs in real-time
docker-compose logs -f
```

---

## 🔧 Manual Installation & Running

If you prefer to run the services without Docker, follow these steps.

### 1. Clone the repository

```bash
git clone https://github.com/Yashh56/GoTorrent.git
cd GoTorrent
```

### 2. Run the Backend Daemon

Open a terminal and start the `gotorrentd` server. This is the core of the application and must be running in the background.

```bash
go run ./cmd/gotorrentd/main.go
```

You should see logs indicating that the database, DHT server, and API server have started.

### 3. Run the Frontend Dashboard

Open a second terminal, navigate to the dashboard directory, install dependencies, and start the development server.

```bash
cd dashboard
npm install
npm run dev
```

Open your browser and navigate to `http://localhost:3000` to see the web interface.

### 4. Use the CLI Client (Optional)

Open a third terminal to use the command-line interface.

```bash
# Add a new torrent
go run ./cmd/gotorrent/main.go add "path/to/your.torrent"

# List all active torrents
go run ./cmd/gotorrent/main.go list

# Pause a torrent
go run ./cmd/gotorrent/main.go pause <torrent-id>

# Resume a torrent
go run ./cmd/gotorrent/main.go resume <torrent-id>

# Remove a torrent
go run ./cmd/gotorrent/main.go remove <torrent-id>

# Remove a torrent and delete its data
go run ./cmd/gotorrent/main.go remove <torrent-id> --delete-data
```

---

## 📂 Project Structure

```
.
├── cmd/
│   ├── gotorrent/      # CLI Client
│   └── gotorrentd/     # Backend Daemon & API Server
├── dashboard/          # React/Next.js Frontend
│   ├── components/     # React components
│   ├── pages/          # Next.js pages
│   └── styles/         # CSS/Tailwind styles
├── pkg/                # Shared Go packages
│   ├── api/            # API server logic
│   ├── daemon/         # Core daemon orchestrator and database store
│   ├── p2p/            # Peer-to-peer download/upload engine
│   ├── torrent/        # .torrent file and magnet link parser
│   └── tracker/        # Client for communicating with trackers
├── docker-compose.yml  # Docker Compose configuration
├── Dockerfile          # Backend Docker image
└── dashboard/
    └── Dockerfile      # Frontend Docker image
```

---

## 📝 API Documentation

The REST API runs on `http://localhost:8080` by default. Key endpoints include:

- `GET /api/torrents` - List all torrents
- `POST /api/torrents` - Add a new torrent
- `GET /api/torrents/:id` - Get torrent details
- `POST /api/torrents/:id/pause` - Pause a torrent
- `POST /api/torrents/:id/resume` - Resume a torrent
- `DELETE /api/torrents/:id` - Remove a torrent
- `WS /ws` - WebSocket endpoint for real-time updates

---

## 🐋 Docker Configuration

### Environment Variables

The Docker setup supports the following environment variables (configured in `docker-compose.yml`):

**Backend:**
- `PORT` - API server port (default: 8080)
- `DOWNLOADS_DIR` - Directory for downloaded files (default: /downloads)
- `DB_PATH` - SQLite database path (default: /data/gotorrent.db)

**Frontend:**
- `NEXT_PUBLIC_API_URL` - Backend API URL (default: http://localhost:8080)

### Volumes

Docker Compose creates persistent volumes for:
- `gotorrent-downloads` - Stores downloaded torrent files
- `gotorrent-data` - Stores the SQLite database

---

## 🤝 Contributing

Contributions are what make the open-source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 📄 License

Distributed under the MIT License. See [License](./LICENSE) file for more information.

---