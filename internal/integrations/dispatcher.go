package integrations

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"jarvis/internal/models"
)

type Dispatcher struct {
	db *sql.DB
}

func NewDispatcher(db *sql.DB) *Dispatcher {
	return &Dispatcher{db: db}
}

func (d *Dispatcher) Ingest(ctx context.Context, event models.IntegrationEvent) error {
	supported := map[string]bool{
		"slack": true, "ms_teams": true, "jira": true,
		"trello": true, "asana": true, "github": true,
	}
	if !supported[event.Provider] {
		return fmt.Errorf("unsupported provider: %s", event.Provider)
	}

	_, err := d.db.ExecContext(ctx, `
		INSERT INTO integration_events (provider, team_id, event_type, payload, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, event.Provider, event.TeamID, event.Type, event.Payload, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("insert integration event: %w", err)
	}
	return nil
}
