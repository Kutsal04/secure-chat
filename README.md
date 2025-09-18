# Messaging App

A real-time messaging application built with Go (backend) and Next.js (frontend).

## Features

- Real-time messaging with WebSockets
- User authentication (JWT)
- Group conversations
- Modern, responsive UI
- Docker support

## Tech Stack

**Backend:**
- Go with Gin framework
- PostgreSQL database
- WebSocket for real-time communication
- JWT authentication

**Frontend:**
- Next.js (React)
- Tailwind CSS
- WebSocket client
- Responsive design

## Quick Start

### With Docker (Recommended)

1. Clone the repository
2. Run the application:
   ```bash
   docker-compose up --build
   ```
3. Open http://localhost:3000 in your browser

### Manual Setup

**Prerequisites:**
- Go 1.21+
- Node.js 18+
- PostgreSQL

**Backend:**
```bash
cd backend
cp .env.example .env
# Update .env with your database credentials
go mod tidy
go run .
```

**Frontend:**
```bash
cd frontend
cp .env.local.example .env.local
npm install
npm run dev
```

## Usage

1. Register a new account or login
2. Create a new conversation
3. Start messaging in real-time!

## Project Structure

```
messaging-app/
├── backend/          # Go backend server
├── frontend/         # Next.js frontend
├── docker-compose.yml
└── README.md
```

## API Endpoints

- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/me` - Get current user
- `GET /api/conversations` - Get user conversations
- `POST /api/conversations` - Create conversation
- `GET /api/conversations/:id/messages` - Get messages
- `POST /api/messages` - Send message
- `GET /ws` - WebSocket connection

## Environment Variables

**Backend (.env):**
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=messaging_app
DB_SSL_MODE=disable
JWT_SECRET=your-super-secret-key
PORT=8080
GIN_MODE=debug
CORS_ORIGINS=http://localhost:3000
```

**Frontend (.env.local):**
```
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_WS_URL=ws://localhost:8080
```
