CREATE TABLE IF NOT EXISTS messages (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  team_id VARCHAR(64) NOT NULL,
  user_id VARCHAR(64) NOT NULL,
  message_type ENUM('text', 'audio', 'voice', 'video', 'screen_share') NOT NULL,
  encrypted_content TEXT NOT NULL,
  created_at DATETIME NOT NULL,
  INDEX idx_messages_team_created_at (team_id, created_at)
);

CREATE TABLE IF NOT EXISTS integration_events (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  provider ENUM('slack', 'ms_teams', 'jira', 'trello', 'asana', 'github') NOT NULL,
  team_id VARCHAR(64) NOT NULL,
  event_type VARCHAR(128) NOT NULL,
  payload JSON NOT NULL,
  created_at DATETIME NOT NULL,
  INDEX idx_integration_events_team_created_at (team_id, created_at)
);

CREATE TABLE IF NOT EXISTS audit_logs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  team_id VARCHAR(64) NOT NULL,
  actor_id VARCHAR(64) NOT NULL,
  action VARCHAR(64) NOT NULL,
  details TEXT,
  created_at DATETIME NOT NULL,
  INDEX idx_audit_logs_team_created_at (team_id, created_at)
);
