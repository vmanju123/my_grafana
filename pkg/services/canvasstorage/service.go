package canvasstorage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/registry"
	"github.com/grafana/grafana/pkg/setting"
	_ "github.com/mattn/go-sqlite3"
)

type CanvasState struct {
	DashboardUID string                 `json:"dashboardUid"`
	PanelID      string                 `json:"panelId"`
	Layer        int                    `json:"layer"`
	Data         map[string]interface{} `json:"data"`
	Timestamp    int64                  `json:"timestamp"`
}

type StorageRequest struct {
	DashboardUID string                 `json:"dashboardUid"`
	PanelID      string                 `json:"panelId"`
	Layer        int                    `json:"layer"`
	Data         map[string]interface{} `json:"data"`
}

type StorageResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type CanvasStorageService struct {
	Cfg *setting.Cfg `inject:""`
	log log.Logger
	db  *sql.DB
}

var canvasStorageService *CanvasStorageService

func init() {
	registry.RegisterService(&CanvasStorageService{})
}

// GetCanvasStorageService returns the canvas storage service instance
func GetCanvasStorageService() *CanvasStorageService {
	return canvasStorageService
}

func (s *CanvasStorageService) Init() error {
	s.log = log.New("canvasstorage")

	// Initialize the separate SQLite database
	if err := s.initDatabase(); err != nil {
		return fmt.Errorf("failed to initialize canvas storage database: %w", err)
	}

	// Set the global service instance
	canvasStorageService = s

	s.log.Info("Canvas storage service initialized successfully")
	return nil
}

func (s *CanvasStorageService) initDatabase() error {
	dbPath := s.getDBPath()

	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	var err error
	s.db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Create table if it doesn't exist
	createTable := `
	CREATE TABLE IF NOT EXISTS canvas_states (
		dashboard_uid TEXT NOT NULL,
		panel_id TEXT NOT NULL,
		layer INTEGER NOT NULL,
		data TEXT NOT NULL,
		timestamp INTEGER NOT NULL,
		PRIMARY KEY (dashboard_uid, panel_id, layer)
	);
	`

	if _, err := s.db.Exec(createTable); err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	s.log.Info("Canvas storage database initialized", "path", dbPath)
	return nil
}

func (s *CanvasStorageService) getDBPath() string {
	// Use Grafana's data path + canvas storage subdirectory
	dataPath := s.Cfg.DataPath
	if dataPath == "" {
		dataPath = "./data"
	}
	return filepath.Join(dataPath, "canvas_storage.db")
}

// Save stores canvas state data
func (s *CanvasStorageService) Save(req *StorageRequest) error {
	// Convert data to JSON string
	dataJSON, err := json.Marshal(req.Data)
	if err != nil {
		return fmt.Errorf("failed to serialize data: %w", err)
	}

	// Save to database
	query := `INSERT OR REPLACE INTO canvas_states (dashboard_uid, panel_id, layer, data, timestamp) VALUES (?, ?, ?, ?, ?)`
	_, err = s.db.Exec(query, req.DashboardUID, req.PanelID, req.Layer, string(dataJSON), time.Now().Unix())
	if err != nil {
		return fmt.Errorf("failed to save data: %w", err)
	}

	return nil
}

// Load retrieves canvas state data
func (s *CanvasStorageService) Load(dashboardUID, panelID string, layer int) (*CanvasState, error) {
	// Load from database
	var dataJSON string
	var timestamp int64
	query := `SELECT data, timestamp FROM canvas_states WHERE dashboard_uid = ? AND panel_id = ? AND layer = ?`
	err := s.db.QueryRow(query, dashboardUID, panelID, layer).Scan(&dataJSON, &timestamp)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No data found
		}
		return nil, fmt.Errorf("failed to load data: %w", err)
	}

	// Parse the JSON data
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataJSON), &data); err != nil {
		return nil, fmt.Errorf("failed to parse stored data: %w", err)
	}

	response := &CanvasState{
		DashboardUID: dashboardUID,
		PanelID:      panelID,
		Layer:        layer,
		Data:         data,
		Timestamp:    timestamp,
	}

	return response, nil
}

// Clear removes canvas state data
func (s *CanvasStorageService) Clear(dashboardUID, panelID string, layer int) error {
	// Delete from database
	query := `DELETE FROM canvas_states WHERE dashboard_uid = ? AND panel_id = ? AND layer = ?`
	_, err := s.db.Exec(query, dashboardUID, panelID, layer)
	if err != nil {
		return fmt.Errorf("failed to clear data: %w", err)
	}

	return nil
}

// Health checks if the service is healthy
func (s *CanvasStorageService) Health() error {
	if s.db == nil {
		return fmt.Errorf("database not initialized")
	}

	// Test database connection
	if err := s.db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	return nil
}

// ListDashboards returns all unique dashboard UIDs in the database
func (s *CanvasStorageService) ListDashboards() ([]string, error) {
	if s.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	query := `SELECT DISTINCT dashboard_uid FROM canvas_states ORDER BY dashboard_uid`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query dashboards: %w", err)
	}
	defer rows.Close()

	var dashboards []string
	for rows.Next() {
		var dashboardUID string
		if err := rows.Scan(&dashboardUID); err != nil {
			return nil, fmt.Errorf("failed to scan dashboard UID: %w", err)
		}
		dashboards = append(dashboards, dashboardUID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return dashboards, nil
}

// Close closes the database connection
func (s *CanvasStorageService) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
