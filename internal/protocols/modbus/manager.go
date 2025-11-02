package modbus

import (
	"fmt"
	"log"
	"sync"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	"github.com/tbrandon/mbserver"
)

// ServerManager manages Modbus server instances
type ServerManager struct {
	servers       map[string]*mbserver.Server // machineID -> server instance
	mu            sync.RWMutex
	errorCallback func(machineID string, err error) // Callback for server errors
}

// NewServerManager creates a new Modbus server manager
func NewServerManager() *ServerManager {
	return &ServerManager{
		servers: make(map[string]*mbserver.Server),
	}
}

// SetErrorCallback sets a callback function to handle server errors
func (m *ServerManager) SetErrorCallback(callback func(machineID string, err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorCallback = callback
}

// CreateServer creates and starts a Modbus server for a machine
func (m *ServerManager) CreateServer(machineID string, config models.CreateModbusMachineRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if server already exists
	if _, exists := m.servers[machineID]; exists {
		return fmt.Errorf("server already exists for machine: %s", machineID)
	}

	// Create new Modbus server
	server := mbserver.NewServer()

	// Initialize registers from configuration
	for _, reg := range config.Registers {
		if err := SetRegisterValue(server, reg); err != nil {
			return fmt.Errorf("failed to set register: %w", err)
		}
	}

	// Start listening on the configured port in a separate goroutine
	address := fmt.Sprintf(":%d", config.Port)
	go func() {
		if err := server.ListenTCP(address); err != nil {
			log.Printf("Modbus server error for machine %s: %v", machineID, err)

			// Call error callback if set
			m.mu.RLock()
			callback := m.errorCallback
			m.mu.RUnlock()

			if callback != nil {
				callback(machineID, err)
			}
		}
	}()

	// Store the server instance
	m.servers[machineID] = server

	return nil
}

// StopServer stops a Modbus server
func (m *ServerManager) StopServer(machineID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	server, exists := m.servers[machineID]
	if !exists {
		return fmt.Errorf("server not found for machine: %s", machineID)
	}

	// Close the server
	server.Close()

	// Remove from map
	delete(m.servers, machineID)

	return nil
}

// GetServer retrieves a server instance (for reading/writing registers via API)
func (m *ServerManager) GetServer(machineID string) (*mbserver.Server, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	server, exists := m.servers[machineID]
	if !exists {
		return nil, fmt.Errorf("server not found for machine: %s", machineID)
	}

	return server, nil
}

// SetRegisterValue initializes a register with its configured value
func SetRegisterValue(server *mbserver.Server, reg models.ModbusRegister) error {
	switch reg.RegisterType {
	case models.ModbusCoil, models.ModbusDiscreteInput:
		// Bool value for coils/discrete inputs
		if val, ok := reg.InitialValue.(bool); ok {
			if reg.RegisterType == models.ModbusCoil {
				server.Coils[reg.Address] = boolToByte(val)
			} else {
				server.DiscreteInputs[reg.Address] = boolToByte(val)
			}
		}

	case models.ModbusHoldingRegister, models.ModbusInputRegister:
		// Numeric value for registers
		var value uint16
		switch v := reg.InitialValue.(type) {
		case float64: // JSON numbers come as float64
			value = uint16(v)
		case int:
			value = uint16(v)
		case uint16:
			value = v
		default:
			value = 0
		}

		if reg.RegisterType == models.ModbusHoldingRegister {
			server.HoldingRegisters[reg.Address] = value
		} else {
			server.InputRegisters[reg.Address] = value
		}
	}

	return nil
}

// boolToByte converts a bool to the byte value used by mbserver
func boolToByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}