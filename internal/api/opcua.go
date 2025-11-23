package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	opcuaprotocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/opcua"
)

// OPCUAMachineResponse extends Machine with OPC UA specific fields
type OPCUAMachineResponse struct {
	*models.Machine
	EndpointURL string `json:"endpoint_url"`
}

// buildOPCUAMachineResponse creates a response with endpoint URL
func buildOPCUAMachineResponse(machine *models.Machine) OPCUAMachineResponse {
	return OPCUAMachineResponse{
		Machine:     machine,
		EndpointURL: fmt.Sprintf("opc.tcp://localhost:%d", machine.Port),
	}
}

// validateNodeIDs checks for duplicate node IDs
func validateNodeIDs(nodes []models.OPCUANode) error {
	seen := make(map[string]bool)
	for _, node := range nodes {
		if seen[node.NodeID] {
			return fmt.Errorf("duplicate node ID: %s", node.NodeID)
		}
		seen[node.NodeID] = true
	}
	return nil
}

// createOPCUAMachine handles POST /api/v1/opcua/machines
func createOPCUAMachine(c *gin.Context) {
	var req models.CreateOPCUAMachineRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate no duplicate node IDs
	if err := validateNodeIDs(req.Nodes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find available port (uses requested port or finds next available)
	availablePort, err := opcuaprotocol.FindAvailablePort(req.Port)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("no available port: %v", err)})
		return
	}

	// Update request with the actual port we'll use
	req.Port = availablePort

	// Create machine in storage
	machine := &models.Machine{
		Name: req.Name,
		Type: models.ProtocolOPCUA,
		Port: availablePort,
	}

	createdMachine, err := store.CreateMachine(machine, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Start OPC UA server
	if err := opcuaManager.CreateServer(createdMachine.ID, req); err != nil {
		// Rollback: delete machine from storage
		store.DeleteMachine(createdMachine.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to start server: %v", err)})
		return
	}

	// Update machine status to running
	if err := store.UpdateMachineStatus(createdMachine.ID, models.StatusRunning); err != nil {
		log.Printf("Warning: Failed to update machine status: %v", err)
	}
	createdMachine.Status = models.StatusRunning

	log.Printf("Created and started OPC UA machine '%s' (ID: %s) on port %d", createdMachine.Name, createdMachine.ID, createdMachine.Port)

	c.JSON(http.StatusCreated, buildOPCUAMachineResponse(createdMachine))
}

// listOPCUAMachines handles GET /api/v1/opcua/machines
func listOPCUAMachines(c *gin.Context) {
	machines, err := store.ListMachines(models.ProtocolOPCUA)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Build response with endpoint URLs
	responses := make([]OPCUAMachineResponse, len(machines))
	for i, machine := range machines {
		responses[i] = buildOPCUAMachineResponse(machine)
	}

	c.JSON(http.StatusOK, gin.H{
		"machines": responses,
	})
}

// getOPCUAMachine handles GET /api/v1/opcua/machines/:id
func getOPCUAMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return // Error already sent to client
	}

	c.JSON(http.StatusOK, buildOPCUAMachineResponse(machine))
}

// updateOPCUAMachine handles PATCH /api/v1/opcua/machines/:id
func updateOPCUAMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return // Error already sent to client
	}

	var req models.UpdateOPCUAMachineRequest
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
				config := loadOPCUAConfig(c, machine.ID)
				if config == nil {
					return
				}

				config.Port = machine.Port
				if err := opcuaManager.CreateServer(machine.ID, *config); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to start server: %v", err)})
					return
				}
				log.Printf("Started OPC UA machine '%s' (ID: %s)", machine.Name, machine.ID)
			}

		case models.StatusStopped:
			// Stop the server if it's running
			if machine.Status == models.StatusRunning {
				if err := opcuaManager.StopServer(machine.ID); err != nil {
					log.Printf("Warning: Failed to stop OPC UA server for machine %s: %v", machine.ID, err)
				} else {
					log.Printf("Stopped OPC UA machine '%s' (ID: %s)", machine.Name, machine.ID)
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
		log.Printf("Updated OPC UA machine '%s' name (ID: %s)", machine.Name, machine.ID)
	}

	c.JSON(http.StatusOK, buildOPCUAMachineResponse(machine))
}

// deleteOPCUAMachine handles DELETE /api/v1/opcua/machines/:id
func deleteOPCUAMachine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolOPCUA)
	if machine == nil {
		return // Error already sent to client
	}

	// Stop server if running
	if machine.Status == models.StatusRunning {
		if err := opcuaManager.StopServer(machine.ID); err != nil {
			log.Printf("Warning: Failed to stop OPC UA server for machine %s: %v", machine.ID, err)
		} else {
			log.Printf("Stopped OPC UA machine '%s' (ID: %s) before deletion", machine.Name, machine.ID)
		}
	}

	// Delete from storage
	if err := store.DeleteMachine(machine.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete machine"})
		return
	}

	log.Printf("Deleted OPC UA machine '%s' (ID: %s)", machine.Name, machine.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "machine deleted successfully",
	})
}
