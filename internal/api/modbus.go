package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// createModbusMachine handles POST /api/v1/modbus/machines
func createModbusMachine(c *gin.Context) {
	var req models.CreateModbusMachineRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Create machine in storage
	// TODO: Start Modbus server if needed

	c.JSON(http.StatusCreated, gin.H{
		"message": "Modbus machine created",
		"request": req,
	})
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