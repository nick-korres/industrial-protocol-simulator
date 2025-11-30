package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// getIEC104Objects handles GET /api/v1/iec104/machines/:id/objects
func getIEC104Objects(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	// Load machine configuration from storage
	config := loadIEC104Config(c, machine.ID)
	if config == nil {
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"objects": config.Objects,
	})
}

// AddIEC104ObjectsRequest represents the request body for adding information objects
type AddIEC104ObjectsRequest struct {
	Objects []models.IEC104InformationObject `json:"objects" binding:"required,min=1"`
}

// addIEC104Objects handles POST /api/v1/iec104/machines/:id/objects
func addIEC104Objects(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	var req AddIEC104ObjectsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Load current configuration
	config := loadIEC104Config(c, machine.ID)
	if config == nil {
		return
	}

	// Check for duplicate IOAs in new objects
	if err := validateIOAs(req.Objects); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check for conflicts with existing IOAs
	existingIOAs := make(map[uint32]bool)
	for _, obj := range config.Objects {
		existingIOAs[obj.IOA] = true
	}

	for _, newObj := range req.Objects {
		if existingIOAs[newObj.IOA] {
			c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("IOA %d already exists", newObj.IOA)})
			return
		}
	}

	// Add new objects to configuration
	config.Objects = append(config.Objects, req.Objects...)

	// Update configuration in database
	if err := store.UpdateMachineConfig(machine.ID, config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update machine configuration"})
		return
	}

	// Hot reload: restart server with new configuration if it's running
	if machine.Status == models.StatusRunning {
		if err := iec104Manager.RestartServer(machine.ID, *config); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to reload server: %v", err)})
			return
		}
		log.Printf("Reloaded IEC104 machine '%s' (ID: %s) with %d new objects", machine.Name, machine.ID, len(req.Objects))
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("added %d objects successfully", len(req.Objects)),
		"objects": config.Objects,
	})
}

// deleteIEC104Object handles DELETE /api/v1/iec104/machines/:id/objects/:ioa
func deleteIEC104Object(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	// Parse IOA from URL parameter
	var ioaParam struct {
		IOA uint32 `uri:"ioa" binding:"required"`
	}
	if err := c.ShouldBindUri(&ioaParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IOA"})
		return
	}
	ioa := ioaParam.IOA

	// Load current configuration
	config := loadIEC104Config(c, machine.ID)
	if config == nil {
		return
	}

	// Find and remove the object with the specified IOA
	found := false
	newObjects := make([]models.IEC104InformationObject, 0, len(config.Objects)-1)
	for _, obj := range config.Objects {
		if obj.IOA == ioa {
			found = true
			continue
		}
		newObjects = append(newObjects, obj)
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("object with IOA %d not found", ioa)})
		return
	}

	// Update configuration
	config.Objects = newObjects

	// Update configuration in database
	if err := store.UpdateMachineConfig(machine.ID, config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update machine configuration"})
		return
	}

	// Hot reload: restart server with new configuration if it's running
	if machine.Status == models.StatusRunning {
		if err := iec104Manager.RestartServer(machine.ID, *config); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to reload server: %v", err)})
			return
		}
		log.Printf("Reloaded IEC104 machine '%s' (ID: %s) after deleting object IOA %d", machine.Name, machine.ID, ioa)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("deleted object with IOA %d successfully", ioa),
	})
}
