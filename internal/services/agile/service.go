package agile

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
	"time"

	"jarvis/internal/models"
	"jarvis/internal/services/ollama"
)

type Service struct {
	db            *sql.DB
	ollamaClient  *ollama.Client
	encryptionKey []byte
	auditLogTable string
}

func NewService(db *sql.DB, ollamaClient *ollama.Client, encryptionKey, auditLogTable string) *Service {
	return &Service{db: db, ollamaClient: ollamaClient, encryptionKey: []byte(encryptionKey), auditLogTable: auditLogTable}
}

func (s *Service) SaveMessage(ctx context.Context, message models.Message) error {
	encrypted, err := s.encrypt(message.Content)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO messages (team_id, user_id, message_type, encrypted_content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, message.TeamID, message.UserID, message.MessageType, encrypted, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}
	return s.writeAuditLog(ctx, message.TeamID, message.UserID, "message_saved", "message persisted in encrypted format")
}

func (s *Service) AutoStandup(ctx context.Context, req models.StandupRequest) (string, error) {
	prompt := fmt.Sprintf("Create async standup prompts for team %s in timezone %s. Members: %s. Context: %s", req.TeamID, req.Timezone, strings.Join(req.Members, ", "), req.Prompt)
	result, err := s.ollamaClient.Generate(ctx, prompt)
	if err != nil {
		return "", err
	}
	_ = s.writeAuditLog(ctx, req.TeamID, "system", "standup_generated", "AI generated standup prompts")
	return result, nil
}

func (s *Service) Summarize(ctx context.Context, req models.SummaryRequest) (string, error) {
	prompt := fmt.Sprintf("Summarize %s updates for team %s with actionable insights and risks. Context: %s", req.Activity, req.TeamID, req.Context)
	result, err := s.ollamaClient.Generate(ctx, prompt)
	if err != nil {
		return "", err
	}
	_ = s.writeAuditLog(ctx, req.TeamID, "system", "summary_generated", req.Activity)
	return result, nil
}

func (s *Service) GeneratePollOptions(ctx context.Context, req models.PollGenerationRequest) (string, error) {
	prompt := fmt.Sprintf("Generate concise poll options for topic '%s' with goal '%s' for distributed agile team %s.", req.Topic, req.Goal, req.TeamID)
	result, err := s.ollamaClient.Generate(ctx, prompt)
	if err != nil {
		return "", err
	}
	_ = s.writeAuditLog(ctx, req.TeamID, "system", "poll_options_generated", req.Topic)
	return result, nil
}

func (s *Service) Sentiment(ctx context.Context, teamID, input string) (string, error) {
	prompt := fmt.Sprintf("Analyze sentiment for this team update and return sentiment, confidence, and suggested action: %s", input)
	result, err := s.ollamaClient.Generate(ctx, prompt)
	if err != nil {
		return "", err
	}
	_ = s.writeAuditLog(ctx, teamID, "system", "sentiment_analyzed", "")
	return result, nil
}

func (s *Service) writeAuditLog(ctx context.Context, teamID, actorID, action, details string) error {
	query := fmt.Sprintf("INSERT INTO %s (team_id, actor_id, action, details, created_at) VALUES (?, ?, ?, ?, ?)", s.auditLogTable)
	_, err := s.db.ExecContext(ctx, query, teamID, actorID, action, details, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("write audit log: %w", err)
	}
	return nil
}

func (s *Service) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("build cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("build gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
