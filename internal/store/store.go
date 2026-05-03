package store

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

type Connection struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password,omitempty"`
	KeyPath   string `json:"keyPath"`
	Kind      string `json:"kind"`
	WSLDistro string `json:"wslDistro"`
	Env       string `json:"env"`
	GroupName string `json:"groupName"`
}

type QuickCommand struct {
	ID           int64  `json:"id"`
	Label        string `json:"label"`
	Command      string `json:"command"`
	ConnectionID *int64 `json:"connectionId,omitempty"`
	SortOrder    int    `json:"sortOrder"`
}

type Store struct {
	db *sql.DB
}

func ensureConnectionColumns(db *sql.DB) error {
	for _, stmt := range []string{
		`ALTER TABLE connections ADD COLUMN kind TEXT NOT NULL DEFAULT 'ssh'`,
		`ALTER TABLE connections ADD COLUMN wsl_distro TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := db.Exec(stmt); err != nil && !isDuplicateColumnError(err) {
			return err
		}
	}
	return nil
}

func ensureCommandHistorySchema(db *sql.DB) error {
	// 第一步：检查 command_history 表是否存在
	tableExists := false
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='command_history'`).Scan(new(string))
	if err == nil {
		tableExists = true
	} else if err != sql.ErrNoRows {
		return err
	}

	if !tableExists {
		// 表不存在，直接创建新表
		_, err := db.Exec(`CREATE TABLE command_history (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			command       TEXT NOT NULL,
			command_hash  TEXT NOT NULL DEFAULT '',
			connection_id INTEGER REFERENCES connections(id),
			host_key      TEXT NOT NULL DEFAULT '',
			executed_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			last_used_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			use_count     INTEGER DEFAULT 1
		)`)
		if err != nil {
			return err
		}
		return createCommandHistoryIndexes(db)
	}

	// 第二步：检查表是否有所有需要的列
	hasHostKey := false
	hasCommandHash := false
	hasLastUsedAt := false
	hasUseCount := false

	rows, err := db.Query(`PRAGMA table_info(command_history)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dfltValue interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
			return err
		}
		switch strings.ToLower(name) {
		case "host_key":
			hasHostKey = true
		case "command_hash":
			hasCommandHash = true
		case "last_used_at":
			hasLastUsedAt = true
		case "use_count":
			hasUseCount = true
		}
	}

	// 所有列都已存在，只需要确保索引存在
	if hasHostKey && hasCommandHash && hasLastUsedAt && hasUseCount {
		return createCommandHistoryIndexes(db)
	}

	// 第三步：需要迁移 - 创建新表并迁移数据
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 删除可能存在的临时表
	_, _ = tx.Exec(`DROP TABLE IF EXISTS command_history_new`)

	// 创建新表
	_, err = tx.Exec(`CREATE TABLE command_history_new (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		command       TEXT NOT NULL,
		command_hash  TEXT NOT NULL DEFAULT '',
		connection_id INTEGER REFERENCES connections(id),
		host_key      TEXT NOT NULL DEFAULT '',
		executed_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_used_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		use_count     INTEGER DEFAULT 1
	)`)
	if err != nil {
		return err
	}

	// 尝试从旧表迁移数据
	// 构建列映射：旧表有哪些列，就迁移哪些列
	// 先获取旧表的列名
	oldColumns := make([]string, 0)
	oldRows, err := tx.Query(`PRAGMA table_info(command_history)`)
	if err != nil {
		return err
	}
	for oldRows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dfltValue interface{}
		var pk int
		if err := oldRows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
			oldRows.Close()
			return err
		}
		oldColumns = append(oldColumns, name)
	}
	oldRows.Close()

	// 构建迁移的列列表（新表和旧表都有的列）
	migrateColumns := make([]string, 0)
	validColumn := map[string]bool{
		"id":            true,
		"command":       true,
		"command_hash":  true,
		"connection_id": true,
		"host_key":      true,
		"executed_at":   true,
		"last_used_at":  true,
		"use_count":     true,
	}

	for _, col := range oldColumns {
		if validColumn[col] {
			migrateColumns = append(migrateColumns, col)
		}
	}

	// 执行数据迁移
	if len(migrateColumns) > 0 {
		colList := strings.Join(migrateColumns, ", ")
		_, err = tx.Exec(`INSERT INTO command_history_new (` + colList + `)
			SELECT ` + colList + ` FROM command_history`)
		if err != nil {
			return fmt.Errorf("migrate data failed: %w", err)
		}
	}

	// 删除旧表
	_, err = tx.Exec(`DROP TABLE command_history`)
	if err != nil {
		return err
	}

	// 重命名新表
	_, err = tx.Exec(`ALTER TABLE command_history_new RENAME TO command_history`)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// 创建索引
	return createCommandHistoryIndexes(db)
}

func createCommandHistoryIndexes(db *sql.DB) error {
	// 先检查索引是否存在，如果不存在再创建
	for _, stmt := range []string{
		`CREATE INDEX IF NOT EXISTS idx_command_history_host ON command_history(host_key)`,
		`CREATE INDEX IF NOT EXISTS idx_command_history_connection ON command_history(connection_id)`,
		`CREATE INDEX IF NOT EXISTS idx_command_history_last_used ON command_history(last_used_at)`,
	} {
		// 检查索引是否存在，避免在旧版 sqlite 上执行 IF NOT EXISTS 时可能的列检查问题
		_, err := db.Exec(stmt)
		if err != nil {
			lowerErr := strings.ToLower(err.Error())
			if strings.Contains(lowerErr, "index") &&
				(strings.Contains(lowerErr, "already exists") ||
					strings.Contains(lowerErr, "duplicate")) {
				continue
			}
			return err
		}
	}
	return nil
}

func ensureAppSettingsTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS app_settings (
		key           TEXT PRIMARY KEY,
		value         TEXT NOT NULL,
		updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func isDuplicateColumnError(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "duplicate column") ||
		strings.Contains(lower, "duplicate column name") ||
		strings.Contains(lower, "already exists:") ||
		(strings.Contains(lower, "no such column") == false &&
			strings.Contains(lower, "column") && strings.Contains(lower, "exists"))
}

func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	if err := ensureConnectionColumns(db); err != nil {
		db.Close()
		return nil, err
	}

	if err := ensureAppSettingsTable(db); err != nil {
		db.Close()
		return nil, err
	}

	if err := ensureCommandHistorySchema(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) SaveConnection(c Connection) (int64, error) {
	if c.Kind == "" {
		c.Kind = "ssh"
	}
	if c.ID > 0 {
		_, err := s.db.Exec(
			`UPDATE connections
			 SET name=?,host=?,port=?,user=?,password=?,key_path=?,kind=?,wsl_distro=?,env=?,group_name=?,updated_at=CURRENT_TIMESTAMP
			 WHERE id=?`,
			c.Name, c.Host, c.Port, c.User, c.Password, c.KeyPath, c.Kind, c.WSLDistro, c.Env, c.GroupName, c.ID,
		)
		if err != nil {
			return 0, err
		}
		return c.ID, nil
	}
	res, err := s.db.Exec(
		`INSERT INTO connections (name,host,port,user,password,key_path,kind,wsl_distro,env,group_name)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		c.Name, c.Host, c.Port, c.User, c.Password, c.KeyPath, c.Kind, c.WSLDistro, c.Env, c.GroupName,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetConnection(id int64) (Connection, error) {
	var c Connection
	row := s.db.QueryRow(
		`SELECT id,name,host,port,user,COALESCE(password,''),COALESCE(key_path,''),COALESCE(kind,'ssh'),COALESCE(wsl_distro,''),env,COALESCE(group_name,'')
		 FROM connections WHERE id=?`, id,
	)
	return c, row.Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.User, &c.Password, &c.KeyPath, &c.Kind, &c.WSLDistro, &c.Env, &c.GroupName)
}

func (s *Store) ListConnections() ([]Connection, error) {
	rows, err := s.db.Query(
		`SELECT id,name,host,port,user,COALESCE(password,''),COALESCE(key_path,''),COALESCE(kind,'ssh'),COALESCE(wsl_distro,''),env,COALESCE(group_name,'')
		 FROM connections ORDER BY group_name, name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.User, &c.Password, &c.KeyPath, &c.Kind, &c.WSLDistro, &c.Env, &c.GroupName); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) DeleteConnection(id int64) error {
	_, err := s.db.Exec(`DELETE FROM connections WHERE id=?`, id)
	return err
}

func (s *Store) DeleteDemoData() error {
	_, err := s.db.Exec(
		`DELETE FROM connections
		 WHERE name IN ('prod-web-01','prod-web-02','stg-web-01','dev-local')
		    OR (user='deploy' AND host IN ('10.0.1.10','10.0.1.11','10.0.2.10'))`,
	)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		`DELETE FROM quick_commands
		 WHERE (label='tail logs' AND command='tail -f /var/log/app.log')
		    OR (label='disk usage' AND command='df -h')
		    OR (label='htop' AND command='htop')
		    OR (label='git status' AND command='git status')`,
	)
	return err
}

func (s *Store) ListQuickCommands() ([]QuickCommand, error) {
	rows, err := s.db.Query(
		`SELECT id,label,command,connection_id,sort_order FROM quick_commands ORDER BY sort_order`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuickCommand
	for rows.Next() {
		var q QuickCommand
		if err := rows.Scan(&q.ID, &q.Label, &q.Command, &q.ConnectionID, &q.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *Store) SaveQuickCommand(q QuickCommand) error {
	if q.ID > 0 {
		_, err := s.db.Exec(
			`UPDATE quick_commands SET label=?,command=?,connection_id=?,sort_order=? WHERE id=?`,
			q.Label, q.Command, q.ConnectionID, q.SortOrder, q.ID,
		)
		return err
	}
	_, err := s.db.Exec(
		`INSERT INTO quick_commands (label,command,connection_id,sort_order) VALUES (?,?,?,?)`,
		q.Label, q.Command, q.ConnectionID, q.SortOrder,
	)
	return err
}

func (s *Store) DeleteQuickCommand(id int64) error {
	_, err := s.db.Exec(`DELETE FROM quick_commands WHERE id=?`, id)
	return err
}

func (s *Store) ReassignQuickCommands(fromID int64, toID int64) error {
	_, err := s.db.Exec(
		`UPDATE quick_commands SET connection_id=? WHERE connection_id=?`,
		toID, fromID,
	)
	return err
}

func (s *Store) AttachOrphanQuickCommands(toID int64) error {
	_, err := s.db.Exec(
		`UPDATE quick_commands
		 SET connection_id=?
		 WHERE connection_id IS NOT NULL
		   AND connection_id NOT IN (SELECT id FROM connections)`,
		toID,
	)
	return err
}

type CommandHistory struct {
	ID           int64  `json:"id"`
	Command      string `json:"command"`
	ConnectionID int64  `json:"connectionId"`
	HostKey      string `json:"hostKey"`
	ExecutedAt   string `json:"executedAt"`
	LastUsedAt   string `json:"lastUsedAt"`
	UseCount     int    `json:"useCount"`
}

type CommandHistorySettings struct {
	MaxHistoryItems     int  `json:"maxHistoryItems"`
	ShareAcrossHosts    bool `json:"shareAcrossHosts"`
	AutocompleteEnabled bool `json:"autocompleteEnabled"`
}

const DefaultMaxHistoryItems = 200

func (s *Store) GetCommandHistorySettings() CommandHistorySettings {
	settings := CommandHistorySettings{
		MaxHistoryItems:     DefaultMaxHistoryItems,
		ShareAcrossHosts:    false,
		AutocompleteEnabled: true,
	}

	row := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = 'history:maxItems'`)
	var maxItems string
	if err := row.Scan(&maxItems); err == nil {
		if n, ok := parseInt(maxItems); ok && n > 0 {
			settings.MaxHistoryItems = n
		}
	}

	row = s.db.QueryRow(`SELECT value FROM app_settings WHERE key = 'history:shareAcrossHosts'`)
	var share string
	if err := row.Scan(&share); err == nil {
		settings.ShareAcrossHosts = share == "true" || share == "1"
	}

	row = s.db.QueryRow(`SELECT value FROM app_settings WHERE key = 'history:autocompleteEnabled'`)
	var enabled string
	if err := row.Scan(&enabled); err == nil {
		settings.AutocompleteEnabled = enabled != "false" && enabled != "0"
	}

	return settings
}

func (s *Store) SaveCommandHistorySettings(settings CommandHistorySettings) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT OR REPLACE INTO app_settings (key, value, updated_at)
		VALUES ('history:maxItems', ?, CURRENT_TIMESTAMP)`,
		formatInt(settings.MaxHistoryItems))
	if err != nil {
		return err
	}

	shareVal := "false"
	if settings.ShareAcrossHosts {
		shareVal = "true"
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO app_settings (key, value, updated_at)
		VALUES ('history:shareAcrossHosts', ?, CURRENT_TIMESTAMP)`,
		shareVal)
	if err != nil {
		return err
	}

	enabledVal := "true"
	if !settings.AutocompleteEnabled {
		enabledVal = "false"
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO app_settings (key, value, updated_at)
		VALUES ('history:autocompleteEnabled', ?, CURRENT_TIMESTAMP)`,
		enabledVal)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) SaveCommandHistoryItem(command string, connectionID int64, hostKey string) error {
	if command == "" {
		return nil
	}
	command = normalizeCommand(command)
	if command == "" || len(command) < 2 {
		return nil
	}

	cmdHash := commandHash(command)
	settings := s.GetCommandHistorySettings()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existingID int64
	err = tx.QueryRow(`SELECT id FROM command_history
		WHERE host_key = ? AND command = ?`,
		hostKey, command).Scan(&existingID)

	if err == nil {
		_, err = tx.Exec(`UPDATE command_history
			SET last_used_at = CURRENT_TIMESTAMP,
				use_count = use_count + 1,
				connection_id = ?
			WHERE id = ?`,
			connectionID, existingID)
	} else if err == sql.ErrNoRows {
		_, err = tx.Exec(`INSERT INTO command_history
			(command, command_hash, connection_id, host_key, executed_at, last_used_at, use_count)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1)`,
			command, cmdHash, connectionID, hostKey)
	}

	if err != nil {
		return err
	}

	err = s.pruneOldHistoryTx(tx, hostKey, settings.MaxHistoryItems, settings.ShareAcrossHosts)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) GetCommandSuggestions(prefix string, connectionID int64, hostKey string, limit int) ([]CommandHistory, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	settings := s.GetCommandHistorySettings()
	prefix = normalizeCommand(prefix)

	var rows *sql.Rows
	var err error

	if settings.ShareAcrossHosts {
		rows, err = s.db.Query(`
			SELECT id, command, connection_id, host_key, executed_at, last_used_at, use_count
			FROM command_history
			WHERE command LIKE ?
			ORDER BY use_count DESC, last_used_at DESC
			LIMIT ?`,
			prefix+"%", limit)
	} else {
		rows, err = s.db.Query(`
			SELECT id, command, connection_id, host_key, executed_at, last_used_at, use_count
			FROM command_history
			WHERE host_key = ? AND command LIKE ?
			ORDER BY use_count DESC, last_used_at DESC
			LIMIT ?`,
			hostKey, prefix+"%", limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CommandHistory
	for rows.Next() {
		var item CommandHistory
		err := rows.Scan(
			&item.ID, &item.Command, &item.ConnectionID, &item.HostKey,
			&item.ExecutedAt, &item.LastUsedAt, &item.UseCount,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetRecentCommandHistory(hostKey string, limit int) ([]CommandHistory, error) {
	if limit <= 0 {
		limit = 20
	}

	settings := s.GetCommandHistorySettings()
	var rows *sql.Rows
	var err error

	if settings.ShareAcrossHosts {
		rows, err = s.db.Query(`
			SELECT id, command, connection_id, host_key, executed_at, last_used_at, use_count
			FROM command_history
			ORDER BY last_used_at DESC
			LIMIT ?`, limit)
	} else {
		rows, err = s.db.Query(`
			SELECT id, command, connection_id, host_key, executed_at, last_used_at, use_count
			FROM command_history
			WHERE host_key = ?
			ORDER BY last_used_at DESC
			LIMIT ?`, hostKey, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CommandHistory
	for rows.Next() {
		var item CommandHistory
		err := rows.Scan(
			&item.ID, &item.Command, &item.ConnectionID, &item.HostKey,
			&item.ExecutedAt, &item.LastUsedAt, &item.UseCount,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ClearCommandHistory(hostKey string) error {
	settings := s.GetCommandHistorySettings()
	if settings.ShareAcrossHosts {
		_, err := s.db.Exec(`DELETE FROM command_history`)
		return err
	}
	_, err := s.db.Exec(`DELETE FROM command_history WHERE host_key = ?`, hostKey)
	return err
}

func (s *Store) pruneOldHistoryTx(tx *sql.Tx, hostKey string, maxItems int, shareAcrossHosts bool) error {
	if maxItems <= 0 {
		maxItems = DefaultMaxHistoryItems
	}

	var count int
	var err error

	if shareAcrossHosts {
		err = tx.QueryRow(`SELECT COUNT(*) FROM command_history`).Scan(&count)
	} else {
		err = tx.QueryRow(`SELECT COUNT(*) FROM command_history WHERE host_key = ?`, hostKey).Scan(&count)
	}

	if err != nil {
		return err
	}

	if count <= maxItems {
		return nil
	}

	overage := count - maxItems + 10

	if shareAcrossHosts {
		_, err = tx.Exec(`
			DELETE FROM command_history
			WHERE id IN (
				SELECT id FROM command_history
				ORDER BY last_used_at ASC
				LIMIT ?
			)`, overage)
	} else {
		_, err = tx.Exec(`
			DELETE FROM command_history
			WHERE host_key = ? AND id IN (
				SELECT id FROM command_history
				WHERE host_key = ?
				ORDER BY last_used_at ASC
				LIMIT ?
			)`, hostKey, hostKey, overage)
	}

	return err
}

func normalizeCommand(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	cmd = strings.TrimLeft(cmd, " ")
	cmd = strings.ReplaceAll(cmd, "\r", "")
	cmd = strings.ReplaceAll(cmd, "\n", "")
	return cmd
}

func commandHash(cmd string) string {
	h := fnv1aHash(cmd)
	return formatInt(h)
}

func fnv1aHash(s string) int {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime64
	}
	return int(h & 0x7FFFFFFFFFFFFFFF)
}

func parseInt(s string) (int, bool) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err == nil
}

func formatInt(n int) string {
	return fmt.Sprintf("%d", n)
}
