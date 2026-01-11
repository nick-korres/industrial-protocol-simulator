package models

import "time"

// ProtocolType represents the industrial protocol type
type ProtocolType string

const (
	ProtocolModbus ProtocolType = "modbus"
	ProtocolOPCUA  ProtocolType = "opcua"
	ProtocolIEC104 ProtocolType = "iec104"
)

// MachineStatus represents the current state of a machine
type MachineStatus string

const (
	StatusStopped MachineStatus = "stopped"
	StatusRunning MachineStatus = "running"
	StatusError   MachineStatus = "error"
)

// Machine represents a simulated industrial device (protocol-agnostic metadata)
type Machine struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Type      ProtocolType  `json:"type"`
	Port      int           `json:"port"`
	Status    MachineStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// BaseMachineRequest contains common fields for all machine creation requests
type BaseMachineRequest struct {
	Name string `json:"name" binding:"required"`
	Port int    `json:"port" binding:"required,min=1,max=65535"`
}

type SimulationType string

const (
	SimulationTypeNone   SimulationType = "none"
	SimulationTypeStatic SimulationType = "static"
	SimulationTypeRandom SimulationType = "random"
)

type SimulationConfig struct {
	Type        string  `json:"type" binding:"required,oneof=none static random"`
	StaticValue *uint16 `json:"staticValue,omitempty"`
	Min         *uint16 `json:"min,omitempty"` // For random simulation
	Max         *uint16 `json:"max,omitempty"` // For random simulation
}
