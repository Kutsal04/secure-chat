package main

import (
    "time"

    "github.com/google/uuid"
)

type User struct {
    ID          uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Username    string     `json:"username" gorm:"unique;not null"`
    Email       string     `json:"email" gorm:"unique;not null"`
    Password    string     `json:"-" gorm:"not null"`
    DisplayName string     `json:"display_name"`
    AvatarURL   string     `json:"avatar_url"`
    IsOnline    bool       `json:"is_online" gorm:"default:false"`
    LastSeen    *time.Time `json:"last_seen"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

type Conversation struct {
    ID           uuid.UUID                 `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Type         string                    `json:"type" gorm:"not null"` // 'direct' or 'group'
    Name         string                    `json:"name"`
    Description  string                    `json:"description"`
    AvatarURL    string                    `json:"avatar_url"`
    CreatedBy    uuid.UUID                 `json:"created_by"`
    CreatedAt    time.Time                 `json:"created_at"`
    UpdatedAt    time.Time                 `json:"updated_at"`
    Participants []ConversationParticipant `json:"participants" gorm:"foreignKey:ConversationID"`
    Messages     []Message                 `json:"messages" gorm:"foreignKey:ConversationID"`
}

type Message struct {
    ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    ConversationID uuid.UUID  `json:"conversation_id" gorm:"not null"`
    SenderID       uuid.UUID  `json:"sender_id" gorm:"not null"`
    Content        string     `json:"content"`
    MessageType    string     `json:"message_type" gorm:"default:'text'"` // 'text', 'image', 'file'
    FileURL        string     `json:"file_url,omitempty"`
    FileName       string     `json:"file_name,omitempty"`
    ReplyToID      *uuid.UUID `json:"reply_to_id,omitempty"`
    EditedAt       *time.Time `json:"edited_at,omitempty"`
    CreatedAt      time.Time  `json:"created_at"`
    Sender         User       `json:"sender" gorm:"foreignKey:SenderID"`
}

type ConversationParticipant struct {
    ID             uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    ConversationID uuid.UUID `json:"conversation_id" gorm:"not null"`
    UserID         uuid.UUID `json:"user_id" gorm:"not null"`
    Role           string    `json:"role" gorm:"default:'member'"` // 'admin', 'member'
    JoinedAt       time.Time `json:"joined_at"`
    User           User      `json:"user" gorm:"foreignKey:UserID"`
}
