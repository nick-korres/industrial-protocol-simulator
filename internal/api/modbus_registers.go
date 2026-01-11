package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	modbusprotocol "github.com/nick-korres/industrial-protocol-simulator/internal/protocols/modbus"
	"github.com/nick-korres/industrial-protocol-simulator/internal/simulations"
)

// getModbusRegisters handles GET /api/v1/modbus/machines/:id/registers
func getModbusRegisters(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return
	}

	config := loadModbusConfig(c, machine.ID)
	if config == nil {
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"registers": config.Registers,
	})
}

// addModbusRegisters handles POST /api/v1/modbus/machines/:id/registers
func addModbusRegisters(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return // Error already sent to client
	}

	var req struct {
		Registers []models.ModbusRegister `json:"registers" binding:"required,dive"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config := loadModbusConfig(c, machine.ID)
	if config == nil {
		return
	}

	// Validate new registers don't duplicate existing ones
	existingKeys := make(map[string]bool)
	for _, reg := range config.Registers {
		key := fmt.Sprintf("%s:%d", reg.RegisterType, reg.Address)
		existingKeys[key] = true
	}

	for _, reg := range req.Registers {
		key := fmt.Sprintf("%s:%d", reg.RegisterType, reg.Address)
		if existingKeys[key] {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("register already exists: address %d in %s", reg.Address, reg.RegisterType)})
			return
		}
	}

	// Validate no duplicates within new registers
	if err := validateRegisterAddresses(req.Registers); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add new registers to config
	config.Registers = append(config.Registers, req.Registers...)

	// Update config in database
	if err := store.UpdateMachineConfig(machine.ID, config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update machine config"})
		return
	}

	// Hot reload: Update running server if machine is running
	if machine.Status == models.StatusRunning {
		server, err := modbusManager.GetServer(machine.ID)
		simEngine, engineErr := modbusManager.GetSimulationEngine(machine.ID)
		if err == nil {
			// Add new registers to the running server
			for _, reg := range req.Registers {

				if err := modbusprotocol.SetRegisterValue(server, reg); err != nil {
					log.Printf("Warning: Failed to set register value: %v", err)
				}
				// If simulation is configured, add to engine
				if reg.Simulation != nil && engineErr == nil {
					key := fmt.Sprintf("%s:%d", reg.RegisterType, reg.Address)
					strategy := simulations.CreateStrategy(*reg.Simulation)
					if strategy != nil {
						simEngine.AddStrategy(key, strategy)
					}
				}
			}
			log.Printf("Hot-reloaded %d new registers for machine '%s' (ID: %s)", len(req.Registers), machine.Name, machine.ID)
		} else {
			log.Printf("Warning: Machine marked as running but server not found: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   fmt.Sprintf("added %d register(s)", len(req.Registers)),
		"registers": req.Registers,
	})
}

// deleteModbusRegister handles DELETE /api/v1/modbus/machines/:id/registers/:register_type/:address
func deleteModbusRegister(c *gin.Context) {
	machine := validateMachine(c, models.ProtocolModbus)
	if machine == nil {
		return // Error already sent to client
	}

	registerType := models.ModbusRegisterType(c.Param("register_type"))
	address := c.Param("address")

	// Parse address
	var addr uint16
	if _, err := fmt.Sscanf(address, "%d", &addr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid address"})
		return
	}

	config := loadModbusConfig(c, machine.ID)
	if config == nil {
		return
	}

	// Find and remove the register
	found := false
	newRegisters := make([]models.ModbusRegister, 0, len(config.Registers))
	for _, reg := range config.Registers {
		if reg.RegisterType == registerType && reg.Address == addr {
			found = true
			continue // Skip this register (delete it)
		}
		newRegisters = append(newRegisters, reg)
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "register not found"})
		return
	}

	// Update config in database
	config.Registers = newRegisters
	if err := store.UpdateMachineConfig(machine.ID, config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update machine config"})
		return
	}

	// Hot reload: Clear register in running server if machine is running
	if machine.Status == models.StatusRunning {
		server, err := modbusManager.GetServer(machine.ID)
		simEngine, engineErr := modbusManager.GetSimulationEngine(machine.ID)
		if engineErr == nil {
			// Remove from simulation engine if exists
			key := fmt.Sprintf("%s:%d", registerType, addr)
			simEngine.RemoveStrategy(key)
		}

		if err == nil {
			// Clear the register value (set to 0/false)
			switch registerType {
			case models.ModbusCoil:
				server.Coils[addr] = 0
			case models.ModbusDiscreteInput:
				server.DiscreteInputs[addr] = 0
			case models.ModbusHoldingRegister:
				server.HoldingRegisters[addr] = 0
			case models.ModbusInputRegister:
				server.InputRegisters[addr] = 0
			}
			log.Printf("Hot-removed register %s:%d from machine '%s' (ID: %s)", registerType, addr, machine.Name, machine.ID)
		} else {
			log.Printf("Warning: Machine marked as running but server not found: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "register deleted successfully",
	})
}
