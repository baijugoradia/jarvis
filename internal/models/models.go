package models

import "time"

type MessageType string

const (
	MessageTypeText   MessageType = "text"
	MessageTypeAudio  MessageType = "audio"
	MessageTypeVoice  MessageType = "voice"
	MessageTypeVideo  MessageType = "video"
	MessageTypeScreen MessageType = "screen_share"
)

type Message struct {
	ID          int64       `json:"id"`
	TeamID      string      `json:"team_id"`
	UserID      string      `json:"user_id"`
	MessageType MessageType `json:"message_type"`
	Content     string      `json:"content"`
	CreatedAt   time.Time   `json:"created_at"`
}

type StandupRequest struct {
	TeamID   string   `json:"team_id"`
	Members  []string `json:"members"`
	Timezone string   `json:"timezone"`
	Prompt   string   `json:"prompt"`
}

type SummaryRequest struct {
	TeamID   string `json:"team_id"`
	Activity string `json:"activity"`
	Context  string `json:"context"`
}

type PollGenerationRequest struct {
	TeamID string `json:"team_id"`
	Topic  string `json:"topic"`
	Goal   string `json:"goal"`
}

type IntegrationEvent struct {
	Provider string `json:"provider"`
	TeamID   string `json:"team_id"`
	Type     string `json:"type"`
	Payload  string `json:"payload"`
}
