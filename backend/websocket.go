package main

import (
    "encoding/json"
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true // Allow connections from any origin in development
    },
}

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}

type Client struct {
    hub    *Hub
    conn   *websocket.Conn
    send   chan []byte
    userID uuid.UUID
}

type WebSocketMessage struct {
    Type   string      `json:"type"`
    Data   interface{} `json:"data"`
    UserID uuid.UUID   `json:"user_id,omitempty"`
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client] = true
            log.Printf("Client connected. Total: %d", len(h.clients))
            // Update user online status
            DB.Model(&User{}).Where("id = ?", client.userID).Update("is_online", true)

        case client := <-h.unregister:
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
                log.Printf("Client disconnected. Total: %d", len(h.clients))
                // Update user offline status
                DB.Model(&User{}).Where("id = ?", client.userID).Update("is_online", false)
            }

        case message := <-h.broadcast:
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
        }
    }
}

func (c *Client) ReadPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            break
        }

        var wsMsg WebSocketMessage
        if err := json.Unmarshal(message, &wsMsg); err != nil {
            continue
        }

        // Handle different message types
        switch wsMsg.Type {
        case "new_message":
            // Broadcast to all clients
            wsMsg.UserID = c.userID
            broadcastData, _ := json.Marshal(wsMsg)
            c.hub.broadcast <- broadcastData
        }
    }
}

func (c *Client) WritePump() {
    defer c.conn.Close()

    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            c.conn.WriteMessage(websocket.TextMessage, message)
        }
    }
}

// Global hub instance
var hub = NewHub()

func WebSocketHandler(c *gin.Context) {
    // Get user from token
    token := c.Query("token")
    if token == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Token required"})
        return
    }

    claims, err := ValidateToken(token)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
        return
    }

    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Print("Upgrade failed: ", err)
        return
    }

    client := &Client{
        hub:    hub,
        conn:   conn,
        send:   make(chan []byte, 256),
        userID: claims.UserID,
    }

    client.hub.register <- client

    go client.WritePump()
    go client.ReadPump()
}
