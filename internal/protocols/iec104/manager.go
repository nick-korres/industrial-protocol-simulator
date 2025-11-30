package iec104

import (
	"fmt"
	"log"
	"sync"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	"github.com/wendy512/go-iecp5/asdu"
	iec104server "github.com/wendy512/iec104/server"
)

// ServerManager manages IEC 104 server instances
type ServerManager struct {
	servers       map[string]*iec104server.Server // machineID -> server instance
	mu            sync.RWMutex
	errorCallback func(machineID string, err error) // Callback for server errors
}


// NewServerManager creates a new IEC 104 server manager
func NewServerManager() *ServerManager {
	return &ServerManager{
		servers: make(map[string]*iec104server.Server),
	}
}

// SetErrorCallback sets a callback function to handle server errors
func (m *ServerManager) SetErrorCallback(callback func(machineID string, err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorCallback = callback
}

// CreateServer creates and starts an IEC 104 server for a machine
func (m *ServerManager) CreateServer(machineID string, config models.CreateIEC104MachineRequest) error{
	m.mu.Lock()
	defer m.mu.Unlock()
	// Check if server already exists
	if _, exists := m.servers[machineID]; exists {
		return fmt.Errorf("server already exists for machine: %s", machineID)
	}


	// Set server configuration
	settings := iec104server.NewSettings()
	settings.Host = "0.0.0.0"
	settings.Port = config.Port

	// Supports larger address spaces
	settings.Params = asdu.ParamsWide

	// Create command handler with the config (stores objects and CommonAddress)
	handler := &commandHandler{
		machineID:     machineID,
		commonAddress: asdu.CommonAddr(config.CommonAddress),
		objects:       config.Objects,
	}

	// Create server
	srv := iec104server.New(settings, handler)

	// Set connection handlers
	srv.SetOnConnectionHandler(func(conn asdu.Connect) {
		log.Printf("Client connected to IEC104 machine %s", machineID)
	})

	srv.SetConnectionLostHandler(func(conn asdu.Connect) {
		log.Printf("Client disconnected from IEC104 machine %s", machineID)
	})

	// Start server
	srv.Start()

	// Store server in map
	m.servers[machineID] = srv

	log.Printf("Created and started IEC104 server for machine %s on port %d", machineID, config.Port)

	return nil
}

// StopServer stops an IEC 104 server for a machine
func (m *ServerManager) StopServer(machineID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	srv, exists := m.servers[machineID]
	if !exists {
		return fmt.Errorf("server not found for machine: %s", machineID)
	}

	// Stop the server
	srv.Stop()

	// Remove from map
	delete(m.servers, machineID)

	log.Printf("Stopped IEC104 server for machine %s", machineID)

	return nil
}

// GetServer retrieves a server instance (for potential future use)
func (m *ServerManager) GetServer(machineID string) (*iec104server.Server, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	srv, exists := m.servers[machineID]
	if !exists {
		return nil, fmt.Errorf("server not found for machine: %s", machineID)
	}

	return srv, nil
}

// RestartServer stops and restarts an IEC 104 server with new configuration (hot reload)
func (m *ServerManager) RestartServer(machineID string, config models.CreateIEC104MachineRequest) error {
	log.Printf("Restarting IEC104 server for machine %s with updated configuration", machineID)

	// Stop existing server
	if err := m.StopServer(machineID); err != nil {
		return fmt.Errorf("failed to stop server during restart: %w", err)
	}

	// Create new server with updated config
	if err := m.CreateServer(machineID, config); err != nil {
		return fmt.Errorf("failed to start server during restart: %w", err)
	}

	log.Printf("Successfully restarted IEC104 server for machine %s", machineID)
	return nil
}
