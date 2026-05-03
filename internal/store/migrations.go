package store

const schema = `
CREATE TABLE IF NOT EXISTS connections (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	host        TEXT NOT NULL,
	port        INTEGER NOT NULL DEFAULT 22,
	user        TEXT NOT NULL,
	password    BLOB,
	key_path    TEXT,
	kind        TEXT NOT NULL DEFAULT 'ssh',
	wsl_distro  TEXT NOT NULL DEFAULT '',
	env         TEXT NOT NULL DEFAULT 'dev',
	group_name  TEXT,
	created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS quick_commands (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	label         TEXT NOT NULL,
	command       TEXT NOT NULL,
	connection_id INTEGER REFERENCES connections(id),
	sort_order    INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS command_history (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	command       TEXT NOT NULL,
	command_hash  TEXT NOT NULL,
	connection_id INTEGER REFERENCES connections(id),
	host_key      TEXT NOT NULL,
	executed_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
	last_used_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
	use_count     INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_command_history_host ON command_history(host_key);
CREATE INDEX IF NOT EXISTS idx_command_history_connection ON command_history(connection_id);
CREATE INDEX IF NOT EXISTS idx_command_history_last_used ON command_history(last_used_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_command_history_unique ON command_history(host_key, command_hash);

CREATE TABLE IF NOT EXISTS app_settings (
	key           TEXT PRIMARY KEY,
	value         TEXT NOT NULL,
	updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
