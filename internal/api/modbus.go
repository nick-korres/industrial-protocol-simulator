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

// createModbusMachine handles POST /api/v1/modbus/machines
func createModbusMachine(c *gin.Context) {
	var req models.CreateModbusMachineRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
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
	// TODO: Get all Modbus machines from storage

	c.JSON(http.StatusOK, gin.H{
		"machines": []models.Machine{},
	})
}

// getModbusMachine handles GET /api/v1/modbus/machines/:id
func getModbusMachine(c *gin.Context) {
	id := c.Param("id")

	// TODO: Get machine from storage by ID

	c.JSON(http.StatusOK, gin.H{
		"message": "Get Modbus machine",
		"id":      id,
	})
}

// updateModbusMachine handles PATCH /api/v1/modbus/machines/:id
func updateModbusMachine(c *gin.Context) {
	id := c.Param("id")
	var req models.UpdateModbusMachineRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Update machine in storage
	// TODO: Handle status changes (start/stop server)

	c.JSON(http.StatusOK, gin.H{
		"message": "Modbus machine updated",
		"id":      id,
		"request": req,
	})
}

// deleteModbusMachine handles DELETE /api/v1/modbus/machines/:id
func deleteModbusMachine(c *gin.Context) {
	id := c.Param("id")

	// TODO: Stop server if running
	// TODO: Delete machine from storage

	c.JSON(http.StatusOK, gin.H{
		"message": "Modbus machine deleted",
		"id":      id,
	})
}