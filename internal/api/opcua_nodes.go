package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// getOPCUANodes handles GET /api/v1/opcua/machines/:id/nodes
func getOPCUANodes(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return
	}

	config := loadOPCUAConfig(c, machine.ID)
	if config == nil {
		return
	}

	c.JSON(http.StatusOK, gin.H{"nodes": config.Nodes})
}

// addOPCUANodes handles POST /api/v1/opcua/machines/:id/nodes
func addOPCUANodes(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return
	}

	var req struct {
		Nodes []models.OPCUANode `json:"nodes" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Load current config
	config := loadOPCUAConfig(c, machine.ID)
	if config == nil {
		return
	}

	// Check for duplicate node IDs (existing + new)
	allNodes := append(config.Nodes, req.Nodes...)
	if err := validateNodeIDs(allNodes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add new nodes to config
	config.Nodes = allNodes

	// Save updated config
	if err := store.UpdateMachineConfig(machine.ID, *config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update config"})
		return
	}

	// Hot reload: restart server if running
	if machine.Status == models.StatusRunning {
		// Stop server
		if err := opcuaManager.StopServer(machine.ID); err != nil {
			log.Printf("Warning: Failed to stop OPC UA server during hot reload: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reload server"})
			return
		}

		// Restart with new config
		config.Port = machine.Port
		if err := opcuaManager.CreateServer(machine.ID, *config); err != nil {
			log.Printf("Error: Failed to restart OPC UA server after adding nodes: %v", err)
			store.UpdateMachineStatus(machine.ID, models.StatusError)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "nodes added but server failed to restart"})
			return
		}

		log.Printf("Hot reloaded OPC UA machine '%s' (ID: %s) with %d new nodes", machine.Name, machine.ID, len(req.Nodes))
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("added %d nodes successfully", len(req.Nodes)),
		"nodes":   config.Nodes,
	})
}

// deleteOPCUANode handles DELETE /api/v1/opcua/machines/:id/nodes/:node_id
func deleteOPCUANode(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return
	}

	nodeID := c.Param("node_id")

	// Load current config
	config := loadOPCUAConfig(c, machine.ID)
	if config == nil {
		return
	}

	// Find and remove the node
	found := false
	newNodes := make([]models.OPCUANode, 0, len(config.Nodes))
	for _, node := range config.Nodes {
		if node.NodeID != nodeID {
			newNodes = append(newNodes, node)
		} else {
			found = true
		}
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "node not found"})
		return
	}

	config.Nodes = newNodes

	// Save updated config
	if err := store.UpdateMachineConfig(machine.ID, *config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update config"})
		return
	}

	// Hot reload: restart server if running
	if machine.Status == models.StatusRunning {
		// Stop server
		if err := opcuaManager.StopServer(machine.ID); err != nil {
			log.Printf("Warning: Failed to stop OPC UA server during hot reload: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reload server"})
			return
		}

		// Restart with new config
		config.Port = machine.Port
		if err := opcuaManager.CreateServer(machine.ID, *config); err != nil {
			log.Printf("Error: Failed to restart OPC UA server after deleting node: %v", err)
			store.UpdateMachineStatus(machine.ID, models.StatusError)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "node deleted but server failed to restart"})
			return
		}

		log.Printf("Hot reloaded OPC UA machine '%s' (ID: %s) after deleting node %s", machine.Name, machine.ID, nodeID)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "node deleted successfully",
	})
}
