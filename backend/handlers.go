package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RegisterRequest struct {
    Username    string `json:"username" binding:"required,min=3,max=50"`
    Email       string `json:"email" binding:"required,email"`
    Password    string `json:"password" binding:"required,min=6"`
    DisplayName string `json:"display_name"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type SendMessageRequest struct {
    ConversationID uuid.UUID `json:"conversation_id" binding:"required"`
    Content        string    `json:"content" binding:"required"`
    MessageType    string    `json:"message_type"`
}

type CreateConversationRequest struct {
    Type           string      `json:"type" binding:"required"` // 'direct' or 'group'
    Name           string      `json:"name"`
    ParticipantIDs []uuid.UUID `json:"participant_ids" binding:"required"`
}

func RegisterHandler(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check if user exists
    var existingUser User
    if err := DB.Where("email = ? OR username = ?", req.Email, req.Username).First(&existingUser).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
        return
    }

    // Hash password
    hashedPassword, err := HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }

    // Create user
    user := User{
        Username:    req.Username,
        Email:       req.Email,
        Password:    hashedPassword,
        DisplayName: req.DisplayName,
        IsOnline:    false,
    }

    if err := DB.Create(&user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }

    // Generate token
    token, err := GenerateToken(user.ID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "User created successfully",
        "token":   token,
        "user":    user,
    })
}

func LoginHandler(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Find user
    var user User
    if err := DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Check password
    if !CheckPassword(req.Password, user.Password) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Update online status
    DB.Model(&user).Update("is_online", true)

    // Generate token
    token, err := GenerateToken(user.ID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Login successful",
        "token":   token,
        "user":    user,
    })
}

func GetMeHandler(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)

    var user User
    if err := DB.First(&user, "id = ?", userID).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        } else {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
        }
        return
    }

    c.JSON(http.StatusOK, gin.H{"user": user})
}

func GetConversationsHandler(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)

    var conversations []Conversation
    err := DB.Joins("JOIN conversation_participants ON conversation_participants.conversation_id = conversations.id").
        Where("conversation_participants.user_id = ?", userID).
        Preload("Participants.User").
        Find(&conversations).Error

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch conversations"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

func CreateConversationHandler(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)

    var req CreateConversationRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Create conversation
    conversation := Conversation{
        Type:      req.Type,
        Name:      req.Name,
        CreatedBy: userID,
    }

    if err := DB.Create(&conversation).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create conversation"})
        return
    }

    // Add participants (including creator)
    allParticipants := append(req.ParticipantIDs, userID)
    for _, participantID := range allParticipants {
        participant := ConversationParticipant{
            ConversationID: conversation.ID,
            UserID:         participantID,
            Role:           "member",
        }
        if participantID == userID {
            participant.Role = "admin"
        }
        DB.Create(&participant)
    }

    c.JSON(http.StatusCreated, gin.H{
        "message":      "Conversation created successfully",
        "conversation": conversation,
    })
}

func GetMessagesHandler(c *gin.Context) {
    conversationID := c.Param("id")
    userID := c.MustGet("user_id").(uuid.UUID)

    // Check if user is participant
    var participant ConversationParticipant
    if err := DB.Where("conversation_id = ? AND user_id = ?", conversationID, userID).First(&participant).Error; err != nil {
        c.JSON(http.StatusForbidden, gin.H{"error": "Not a participant in this conversation"})
        return
    }

    var messages []Message
    err := DB.Where("conversation_id = ?", conversationID).
        Preload("Sender").
        Order("created_at ASC").
        Find(&messages).Error

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch messages"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"messages": messages})
}

func SendMessageHandler(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)

    var req SendMessageRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check if user is participant
    var participant ConversationParticipant
    if err := DB.Where("conversation_id = ? AND user_id = ?", req.ConversationID, userID).First(&participant).Error; err != nil {
        c.JSON(http.StatusForbidden, gin.H{"error": "Not a participant in this conversation"})
        return
    }

    // Create message
    message := Message{
        ConversationID: req.ConversationID,
        SenderID:       userID,
        Content:        req.Content,
        MessageType:    "text",
    }

    if err := DB.Create(&message).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
        return
    }

    // Load sender info
    DB.Preload("Sender").First(&message, "id = ?", message.ID)

    c.JSON(http.StatusCreated, gin.H{
        "message": "Message sent successfully",
        "data":    message,
    })
}
