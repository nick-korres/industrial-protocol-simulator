package api

import (
	"fmt"
	"log"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	modbusprotocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/modbus"
	opcuaprotocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/opcua"
	"github.com/nick-korres/industrial-protocol-simulator/internal/storage"
)

var (
	store         *storage.SQLiteStore
	modbusManager *modbusprotocol.ServerManager
	opcuaManager  *opcuaprotocol.ServerManager
)

// Initialize initializes the API dependencies (storage and all protocol managers)
func Initialize(dbPath string) error {
	var err error
	store, err = storage.NewSQLiteStore(dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}

	// Initialize Modbus
	modbusManager = modbusprotocol.NewServerManager()
	modbusManager.SetErrorCallback(func(machineID string, err error) {
		log.Printf("Modbus server failed for machine %s, updating status to error", machineID)
		store.UpdateMachineStatus(machineID, models.StatusError)
	})

	// Load and restart previously running Modbus machines
	machines, err := store.ListMachines(models.ProtocolModbus)
	if err != nil {
		log.Printf("Warning: Failed to load existing Modbus machines: %v", err)
	} else {
		for _, machine := range machines {
			if machine.Status == models.StatusRunning {
				var config models.CreateModbusMachineRequest
				if err := store.GetMachineConfig(machine.ID, &config); err != nil {
					log.Printf("Warning: Failed to load config for Modbus machine %s: %v", machine.ID, err)
					continue
				}
				config.Port = machine.Port
				if err := modbusManager.CreateServer(machine.ID, config); err != nil {
					log.Printf("Warning: Failed to restart Modbus machine %s: %v", machine.ID, err)
					store.UpdateMachineStatus(machine.ID, models.StatusError)
				} else {
					log.Printf("Restored Modbus machine '%s' (ID: %s) on port %d", machine.Name, machine.ID, machine.Port)
				}
			}
		}
	}

	// Initialize OPC UA
	opcuaManager = opcuaprotocol.NewServerManager()
	opcuaManager.SetErrorCallback(func(machineID string, err error) {
		log.Printf("OPC UA server failed for machine %s, updating status to error", machineID)
		store.UpdateMachineStatus(machineID, models.StatusError)
	})

	// Load and restart previously running OPC UA machines
	opcuaMachines, err := store.ListMachines(models.ProtocolOPCUA)
	if err != nil {
		log.Printf("Warning: Failed to load existing OPC UA machines: %v", err)
	} else {
		for _, machine := range opcuaMachines {
			if machine.Status == models.StatusRunning {
				var config models.CreateOPCUAMachineRequest
				if err := store.GetMachineConfig(machine.ID, &config); err != nil {
					log.Printf("Warning: Failed to load config for OPC UA machine %s: %v", machine.ID, err)
					continue
				}
				config.Port = machine.Port
				if err := opcuaManager.CreateServer(machine.ID, config); err != nil {
					log.Printf("Warning: Failed to restart OPC UA machine %s: %v", machine.ID, err)
					store.UpdateMachineStatus(machine.ID, models.StatusError)
				} else {
					log.Printf("Restored OPC UA machine '%s' (ID: %s) on port %d", machine.Name, machine.ID, machine.Port)
				}
			}
		}
	}

	return nil
}

// Shutdown gracefully shuts down all services
func Shutdown() error {
	// Stop all running servers
	machines, err := store.ListMachines("")
	if err == nil {
		for _, machine := range machines {
			switch machine.Type {
			case models.ProtocolModbus:
				if machine.Status == models.StatusRunning {
					modbusManager.StopServer(machine.ID)
				}
			case models.ProtocolOPCUA:
				if machine.Status == models.StatusRunning {
					opcuaManager.StopServer(machine.ID)
				}
			}
		}
	}

	// Close database connection
	return store.Close()
}
