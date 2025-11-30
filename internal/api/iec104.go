package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	iec104protocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/iec104"
)

// IEC104MachineResponse extends Machine with IEC 104 specific fields
type IEC104MachineResponse struct {
	*models.Machine
	EndpointURL string `json:"endpoint_url"`
}

// buildIEC104MachineResponse creates a response with endpoint URL
func buildIEC104MachineResponse(machine *models.Machine) IEC104MachineResponse {
	return IEC104MachineResponse{
		Machine:     machine,
		EndpointURL: fmt.Sprintf("iec104://localhost:%d", machine.Port),
	}
}

// validateIOAs checks for duplicate IOAs
func validateIOAs(objects []models.IEC104InformationObject) error {
	seen := make(map[uint32]bool)
	for _, obj := range objects {
		if seen[obj.IOA] {
			return fmt.Errorf("duplicate IOA: %d", obj.IOA)
		}
		seen[obj.IOA] = true
	}
	return nil
}

// createIEC104Machine handles POST /api/v1/iec104/machines
func createIEC104Machine(c *gin.Context) {
	var req models.CreateIEC104MachineRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate no duplicate IOAs
	if err := validateIOAs(req.Objects); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find available port
	availablePort, err := iec104protocol.FindAvailablePort(req.Port)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("no available port: %v", err)})
		return
	}

	// Update request with the actual port we'll use
	req.Port = availablePort

	// Create machine in storage
	machine := &models.Machine{
		Name: req.Name,
		Type: models.ProtocolIEC104,
		Port: availablePort,
	}

	createdMachine, err := store.CreateMachine(machine, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Start IEC 104 server
	if err := iec104Manager.CreateServer(createdMachine.ID, req); err != nil {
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

	log.Printf("Created and started IEC104 machine '%s' (ID: %s) on port %d", createdMachine.Name, createdMachine.ID, createdMachine.Port)

	c.JSON(http.StatusCreated, buildIEC104MachineResponse(createdMachine))
}

// listIEC104Machines handles GET /api/v1/iec104/machines
func listIEC104Machines(c *gin.Context) {
	machines, err := store.ListMachines(models.ProtocolIEC104)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Build response with endpoint URLs
	responses := make([]IEC104MachineResponse, len(machines))
	for i, machine := range machines {
		responses[i] = buildIEC104MachineResponse(machine)
	}

	c.JSON(http.StatusOK, gin.H{
		"machines": responses,
	})
}

// getIEC104Machine handles GET /api/v1/iec104/machines/:id
func getIEC104Machine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	c.JSON(http.StatusOK, buildIEC104MachineResponse(machine))
}

// updateIEC104Machine handles PATCH /api/v1/iec104/machines/:id
func updateIEC104Machine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	var req models.UpdateIEC104MachineRequest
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
				config := loadIEC104Config(c, machine.ID)
				if config == nil {
					return
				}

				config.Port = machine.Port
				if err := iec104Manager.CreateServer(machine.ID, *config); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to start server: %v", err)})
					return
				}
				log.Printf("Started IEC104 machine '%s' (ID: %s)", machine.Name, machine.ID)
			}

		case models.StatusStopped:
			// Stop the server if it's running
			if machine.Status == models.StatusRunning {
				if err := iec104Manager.StopServer(machine.ID); err != nil {
					log.Printf("Warning: Failed to stop IEC104 server for machine %s: %v", machine.ID, err)
				} else {
					log.Printf("Stopped IEC104 machine '%s' (ID: %s)", machine.Name, machine.ID)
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
		log.Printf("Updated IEC104 machine '%s' name (ID: %s)", machine.Name, machine.ID)
	}

	c.JSON(http.StatusOK, buildIEC104MachineResponse(machine))
}

// deleteIEC104Machine handles DELETE /api/v1/iec104/machines/:id
func deleteIEC104Machine(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolIEC104)
	if machine == nil {
		return // Error already sent to client
	}

	// Stop server if running
	if machine.Status == models.StatusRunning {
		if err := iec104Manager.StopServer(machine.ID); err != nil {
			log.Printf("Warning: Failed to stop IEC104 server for machine %s: %v", machine.ID, err)
		} else {
			log.Printf("Stopped IEC104 machine '%s' (ID: %s) before deletion", machine.Name, machine.ID)
		}
	}

	// Delete from storage
	if err := store.DeleteMachine(machine.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete machine"})
		return
	}

	log.Printf("Deleted IEC104 machine '%s' (ID: %s)", machine.Name, machine.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "machine deleted successfully",
	})
}
