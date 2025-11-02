package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// SQLiteStore provides SQLite-based persistent storage for machines
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates a new SQLite storage instance
func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	store := &SQLiteStore{db: db}

	// Create tables
	if err := store.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

// initSchema creates the database tables
func (s *SQLiteStore) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS machines (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		port INTEGER NOT NULL,
		status TEXT NOT NULL,
		config TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_machines_type ON machines(type);
	CREATE INDEX IF NOT EXISTS idx_machines_status ON machines(status);
	`

	_, err := s.db.Exec(schema)
	return err
}

// CreateMachine stores a new machine
// config parameter is the protocol-specific config (validated by API layer)
func (s *SQLiteStore) CreateMachine(machine *models.Machine, config interface{}) (*models.Machine, error) {
	machine.ID = uuid.New().String()
	machine.CreatedAt = time.Now()
	machine.UpdatedAt = time.Now()
	machine.Status = models.StatusStopped

	// Serialize config to JSON (already validated by Gin binding tags)
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `
		INSERT INTO machines (id, name, type, port, status, config, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.Exec(query,
		machine.ID,
		machine.Name,
		machine.Type,
		machine.Port,
		machine.Status,
		string(configJSON),
		machine.CreatedAt,
		machine.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to insert machine: %w", err)
	}

	return machine, nil
}

// GetMachine retrieves a machine by ID
func (s *SQLiteStore) GetMachine(id string) (*models.Machine, error) {
	query := `
		SELECT id, name, type, port, status, created_at, updated_at
		FROM machines
		WHERE id = ?
	`

	machine := &models.Machine{}
	err := s.db.QueryRow(query, id).Scan(
		&machine.ID,
		&machine.Name,
		&machine.Type,
		&machine.Port,
		&machine.Status,
		&machine.CreatedAt,
		&machine.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("machine not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query machine: %w", err)
	}

	return machine, nil
}

// GetMachineConfig retrieves the protocol-specific config for a machine
// configPtr should be a pointer to the appropriate type (e.g., *CreateModbusMachineRequest)
func (s *SQLiteStore) GetMachineConfig(id string, configPtr interface{}) error {
	query := `SELECT config FROM machines WHERE id = ?`

	var configJSON string
	err := s.db.QueryRow(query, id).Scan(&configJSON)
	if err == sql.ErrNoRows {
		return fmt.Errorf("machine not found: %s", id)
	}
	if err != nil {
		return fmt.Errorf("failed to query config: %w", err)
	}

	if err := json.Unmarshal([]byte(configJSON), configPtr); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return nil
}

// ListMachines returns all machines of a specific type (or all if type is empty)
func (s *SQLiteStore) ListMachines(protocolType models.ProtocolType) ([]*models.Machine, error) {
	var query string
	var args []interface{}

	if protocolType == "" {
		query = `SELECT id, name, type, port, status, created_at, updated_at FROM machines ORDER BY created_at DESC`
	} else {
		query = `SELECT id, name, type, port, status, created_at, updated_at FROM machines WHERE type = ? ORDER BY created_at DESC`
		args = append(args, protocolType)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query machines: %w", err)
	}
	defer rows.Close()

	var machines []*models.Machine
	for rows.Next() {
		machine := &models.Machine{}
		err := rows.Scan(
			&machine.ID,
			&machine.Name,
			&machine.Type,
			&machine.Port,
			&machine.Status,
			&machine.CreatedAt,
			&machine.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan machine: %w", err)
		}
		machines = append(machines, machine)
	}

	return machines, nil
}

// UpdateMachineStatus updates just the status of a machine
func (s *SQLiteStore) UpdateMachineStatus(id string, status models.MachineStatus) error {
	query := `UPDATE machines SET status = ?, updated_at = ? WHERE id = ?`

	result, err := s.db.Exec(query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("machine not found: %s", id)
	}

	return nil
}

// UpdateMachinePort updates the port for a machine
func (s *SQLiteStore) UpdateMachinePort(id string, port int) error {
	query := `UPDATE machines SET port = ?, updated_at = ? WHERE id = ?`

	result, err := s.db.Exec(query, port, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update port: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("machine not found: %s", id)
	}

	return nil
}

// UpdateMachineName updates the name of a machine
func (s *SQLiteStore) UpdateMachineName(id string, name string) error {
	query := `UPDATE machines SET name = ?, updated_at = ? WHERE id = ?`

	result, err := s.db.Exec(query, name, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update name: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("machine not found: %s", id)
	}

	return nil
}

// UpdateMachineConfig updates the protocol-specific config for a machine
func (s *SQLiteStore) UpdateMachineConfig(id string, config interface{}) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `UPDATE machines SET config = ?, updated_at = ? WHERE id = ?`

	result, err := s.db.Exec(query, string(configJSON), time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update config: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("machine not found: %s", id)
	}

	return nil
}

// DeleteMachine removes a machine
func (s *SQLiteStore) DeleteMachine(id string) error {
	query := `DELETE FROM machines WHERE id = ?`

	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete machine: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("machine not found: %s", id)
	}

	return nil
}

// Close closes the database connection
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}