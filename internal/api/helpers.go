package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// validateMachine retrieves and validates a machine exists and matches the expected protocol type
// Returns the machine if valid, or nil if validation failed (error response already sent to client)
func validateMachine(c *gin.Context, protocolType models.ProtocolType) *models.Machine {
	id := c.Param("id")

	// Get machine from storage
	machine, err := store.GetMachine(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "machine not found"})
		return nil
	}

	// Verify protocol type matches
	if machine.Type != protocolType {
		c.JSON(http.StatusNotFound, gin.H{"error": "machine not found"})
		return nil
	}

	return machine
}

// loadModbusConfig loads the Modbus configuration for a machine
// Returns the config if successful, or nil if loading failed (error response already sent to client)
func loadModbusConfig(c *gin.Context, machineID string) *models.CreateModbusMachineRequest {
	var config models.CreateModbusMachineRequest
	if err := store.GetMachineConfig(machineID, &config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load machine config"})
		return nil
	}
	return &config
}

// loadOPCUAConfig loads the OPC UA configuration for a machine
// Returns the config if successful, or nil if loading failed (error response already sent to client)
func loadOPCUAConfig(c *gin.Context, machineID string) *models.CreateOPCUAMachineRequest {
	var config models.CreateOPCUAMachineRequest
	if err := store.GetMachineConfig(machineID, &config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load machine config"})
		return nil
	}
	return &config
}

// loadIEC104Config loads the IEC 104 configuration for a machine
// Returns the config if successful, or nil if loading failed (error response already sent to client)
func loadIEC104Config(c *gin.Context, machineID string) *models.CreateIEC104MachineRequest {
	var config models.CreateIEC104MachineRequest
	if err := store.GetMachineConfig(machineID, &config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load machine config"})
		return nil
	}
	return &config
}