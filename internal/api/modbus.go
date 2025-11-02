package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	modbusprotocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/modbus"
	"github.com/nick-korres/industrial-protocol-simulator/internal/storage"
)

var (
	store         *storage.SQLiteStore
	modbusManager *modbusprotocol.ServerManager
)

// Initialize initializes the API dependencies
func Initialize(dbPath string) error {
	var err error
	store, err = storage.NewSQLiteStore(dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}

	modbusManager = modbusprotocol.NewServerManager()

	// Set error callback to update machine status on server failures
	modbusManager.SetErrorCallback(func(machineID string, err error) {
		log.Printf("Server failed for machine %s, updating status to error", machineID)
		store.UpdateMachineStatus(machineID, models.StatusError)
	})

	// Load and restart previously running machines
	machines, err := store.ListMachines(models.ProtocolModbus)
	if err != nil {
		log.Printf("Warning: Failed to load existing machines: %v", err)
	} else {
		for _, machine := range machines {
			if machine.Status == models.StatusRunning {
				var config models.CreateModbusMachineRequest
				if err := store.GetMachineConfig(machine.ID, &config); err != nil {
					log.Printf("Warning: Failed to load config for machine %s: %v", machine.ID, err)
					continue
				}
				config.Port = machine.Port
				if err := modbusManager.CreateServer(machine.ID, config); err != nil {
					log.Printf("Warning: Failed to restart machine %s: %v", machine.ID, err)
					store.UpdateMachineStatus(machine.ID, models.StatusError)
				} else {
					log.Printf("Restored Modbus machine '%s' (ID: %s) on port %d", machine.Name, machine.ID, machine.Port)
				}
			}
		}
	}

	return nil
}

// Shutdown gracefully shuts down all services
func Shutdown() error {
	// Stop all running Modbus servers
	machines, err := store.ListMachines("")
	if err == nil {
		for _, machine := range machines {
			if machine.Type == models.ProtocolModbus && machine.Status == models.StatusRunning {
				modbusManager.StopServer(machine.ID)
			}
		}
	}

	// Close database connection
	return store.Close()
}

// validateRegisterAddresses checks for duplicate addresses within the same register type
func validateRegisterAddresses(registers []models.ModbusRegister) error {
	seen := make(map[string]bool)
	for _, reg := range registers {
		key := fmt.Sprintf("%s:%d", reg.RegisterType, reg.Address)
		if seen[key] {
			return fmt.Errorf("duplicate address %d in %s", reg.Address, reg.RegisterType)
		}
		seen[key] = true
	}
	return nil
}

// createModbusMachine handles POST /api/v1/modbus/machines
func createModbusMachine(c *gin.Context) {
	var req models.CreateModbusMachineRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate no duplicate register addresses
	if err := validateRegisterAddresses(req.Registers); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find available port (uses requested port or finds next available)
	availablePort, err := modbusprotocol.FindAvailablePort(req.Port)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("no available port: %v", err)})
		return
	}

	// Update request with the actual port we'll use
	req.Port = availablePort

	// Create machine in storage
	machine := &models.Machine{
		Name: req.Name,
		Type: models.ProtocolModbus,
		Port: availablePort,
	}

	createdMachine, err := store.CreateMachine(machine, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Start Modbus server
	if err := modbusManager.CreateServer(createdMachine.ID, req); err != nil {
		// Rollback: delete machine from storage
		store.DeleteMachine(createdMachine.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to start server: %v", err)})
		return
	}

	// Update machine status to running
	store.UpdateMachineStatus(createdMachine.ID, models.StatusRunning)
	createdMachine.Status = models.StatusRunning // Update in-memory copy for response

	log.Printf("Created Modbus machine '%s' (ID: %s) on port %d", createdMachine.Name, createdMachine.ID, createdMachine.Port)

	c.JSON(http.StatusCreated, createdMachine)
}

// listModbusMachines handles GET /api/v1/modbus/machines
func listModbusMachines(c *gin.Context) {
	machines, err := store.ListMachines(models.ProtocolModbus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"machines": machines,
	})
}

// getModbusMachine handles GET /api/v1/modbus/machines/:id
func getModbusMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return // Error already sent to client
	}

	c.JSON(http.StatusOK, machine)
}

// updateModbusMachine handles PATCH /api/v1/modbus/machines/:id
func updateModbusMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return // Error already sent to client
	}

	var req models.UpdateModbusMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle status changes
	if req.Status != nil && *req.Status != machine.Status {
		newStatus := *req.Status

		switch newStatus {
		case models.StatusRunning:
			// Start the server if it's not running
			if machine.Status != models.StatusRunning {
				// Load config and start server
				config := loadModbusConfig(c, machine.ID)
				if config == nil {
					return
				}

				config.Port = machine.Port
				if err := modbusManager.CreateServer(machine.ID, *config); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to start server: %v", err)})
					return
				}
				log.Printf("Started Modbus machine '%s' (ID: %s)", machine.Name, machine.ID)
			}

		case models.StatusStopped:
			// Stop the server if it's running
			if machine.Status == models.StatusRunning {
				if err := modbusManager.StopServer(machine.ID); err != nil {
					log.Printf("Warning: Failed to stop server for machine %s: %v", machine.ID, err)
				} else {
					log.Printf("Stopped Modbus machine '%s' (ID: %s)", machine.Name, machine.ID)
				}
			}

		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status value"})
			return
		}

		// Update status in database
		if err := store.UpdateMachineStatus(machine.ID, newStatus); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
			return
		}
		machine.Status = newStatus
	}

	// Update name if provided
	if req.Name != nil && *req.Name != machine.Name {
		if err := store.UpdateMachineName(machine.ID, *req.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update machine name"})
			return
		}
		machine.Name = *req.Name
		log.Printf("Updated machine '%s' name (ID: %s)", machine.Name, machine.ID)
	}

	// Update unit_id if provided
	if req.UnitID != nil {
		config := loadModbusConfig(c, machine.ID)
		if config == nil {
			return
		}

		// Update unit_id in config
		config.UnitID = *req.UnitID

		// Save updated config
		if err := store.UpdateMachineConfig(machine.ID, *config); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update unit_id"})
			return
		}

		log.Printf("Updated machine '%s' unit_id to %d (ID: %s)", machine.Name, *req.UnitID, machine.ID)

		// Note: unit_id change requires server restart to take effect
		// If server is running, warn the user
		if machine.Status == models.StatusRunning {
			log.Printf("Warning: unit_id change for machine '%s' will not take effect until server is restarted", machine.Name)
		}
	}

	c.JSON(http.StatusOK, machine)
}

// deleteModbusMachine handles DELETE /api/v1/modbus/machines/:id
func deleteModbusMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return // Error already sent to client
	}

	// Stop server if running
	if machine.Status == models.StatusRunning {
		if err := modbusManager.StopServer(machine.ID); err != nil {
			log.Printf("Warning: Failed to stop server for machine %s: %v", machine.ID, err)
		} else {
			log.Printf("Stopped Modbus machine '%s' (ID: %s) before deletion", machine.Name, machine.ID)
		}
	}

	// Delete from storage
	if err := store.DeleteMachine(machine.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete machine"})
		return
	}

	log.Printf("Deleted Modbus machine '%s' (ID: %s)", machine.Name, machine.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "machine deleted successfully",
	})
}
