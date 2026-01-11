package modbus

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	"github.com/nick-korres/industrial-protocol-simulator/internal/simulations"
	"github.com/tbrandon/mbserver"
)

// ServerManager manages Modbus server instances
type ServerManager struct {
	servers       map[string]*mbserver.Server // machineID -> server instance
	mu            sync.RWMutex
	simEngines    map[string]*simulations.Engine    // machineID -> simulation engine
	errorCallback func(machineID string, err error) // Callback for server errors
}

// NewServerManager creates a new Modbus server manager
func NewServerManager() *ServerManager {
	return &ServerManager{
		servers:    make(map[string]*mbserver.Server),
		simEngines: make(map[string]*simulations.Engine),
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

	updateFunc := func(key string, strategy simulations.SimStrategy) {
		parsedKey := strings.Split(key, ":")
		if len(parsedKey) != 2 {
			log.Printf("Invalid simulation key format: %s", key)
			return
		}
		registerType := parsedKey[0]                                 // e.g., "holding_register"
		address, parseErr := strconv.ParseUint(parsedKey[1], 10, 32) // e.g., "100"

		if parseErr != nil {
			log.Printf("Invalid address in simulation key: %s", key)
			return
		}

		// Calculate new value
		newValue := strategy.Calculate()

		// Update based on register type
		switch models.ModbusRegisterType(registerType) {
		case models.ModbusHoldingRegister:
			server.HoldingRegisters[uint16(address)] = uint16(newValue)
		case models.ModbusInputRegister:
			server.InputRegisters[uint16(address)] = uint16(newValue)
		// For now, skip coils and discrete inputs (they're bools, not numbers)
		default:
			log.Printf("Unsupported register type for simulation: %s", registerType)
		}
	}

	engine := simulations.NewEngine(1*time.Second, updateFunc)

	simConfig := map[string]simulations.SimStrategy{}

	// Store the engine
	m.simEngines[machineID] = engine

	// Initialize registers from configuration
	for _, reg := range config.Registers {
		if err := SetRegisterValue(server, reg); err != nil {
			return fmt.Errorf("failed to set register: %w", err)
		}
		// If simulation is configured, add to engine
		if reg.Simulation != nil {
			key := fmt.Sprintf("%s:%d", reg.RegisterType, reg.Address)
			strategy := simulations.CreateStrategy(*reg.Simulation)
			if strategy != nil {
				simConfig[key] = strategy
			}
		}
	}

	engine.SetStrategies(simConfig)
	engine.Start()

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

	// Stop simulation engine if exists
	if engine, ok := m.simEngines[machineID]; ok {
		engine.Stop()
		delete(m.simEngines, machineID)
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

func (m *ServerManager) GetSimulationEngine(machineID string) (*simulations.Engine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	engine, exists := m.simEngines[machineID]
	if !exists {
		return nil, fmt.Errorf("simulation engine not found for machine: %s", machineID)
	}

	return engine, nil
}
