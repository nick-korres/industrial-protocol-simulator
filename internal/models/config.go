package models

// BaseMachineRequest contains common fields for all machine creation requests
type BaseMachineRequest struct {
	Name string `json:"name" binding:"required"`
	Port int    `json:"port" binding:"required,min=1,max=65535"`
}

// --- Modbus ---

// CreateModbusMachineRequest represents the API request to create a Modbus machine
type CreateModbusMachineRequest struct {
	BaseMachineRequest
	UnitID uint8 `json:"unit_id" binding:"min=1,max=247"` // Modbus unit/slave ID (1-247), default: 1
}

// UpdateModbusMachineRequest represents the API request to update a Modbus machine
type UpdateModbusMachineRequest struct {
	Name   *string        `json:"name,omitempty"`
	Port   *int           `json:"port,omitempty" binding:"omitempty,min=1,max=65535"`
	Status *MachineStatus `json:"status,omitempty"` // Start/stop the server process
	UnitID *uint8         `json:"unit_id,omitempty" binding:"omitempty,min=1,max=247"`
}

// --- OPC UA ---

// CreateOPCUAMachineRequest represents the API request to create an OPC UA machine
type CreateOPCUAMachineRequest struct {
	BaseMachineRequest
	ServerName      string `json:"server_name" binding:"required"`      // Application name
	Namespace       string `json:"namespace"`                           // Custom namespace URI (optional)
	SecurityEnabled bool   `json:"security_enabled"`                    // Whether to enable security/certificates
}

// UpdateOPCUAMachineRequest represents the API request to update an OPC UA machine
type UpdateOPCUAMachineRequest struct {
	Name            *string        `json:"name,omitempty"`
	Port            *int           `json:"port,omitempty" binding:"omitempty,min=1,max=65535"`
	Status          *MachineStatus `json:"status,omitempty"`
	ServerName      *string        `json:"server_name,omitempty"`
	Namespace       *string        `json:"namespace,omitempty"`
	SecurityEnabled *bool          `json:"security_enabled,omitempty"`
}

// --- IEC 104 ---

// CreateIEC104MachineRequest represents the API request to create an IEC 104 machine
type CreateIEC104MachineRequest struct {
	BaseMachineRequest
	CommonAddress uint16 `json:"common_address" binding:"max=65535"` // CASDU - Station address (0-65535)
}

// UpdateIEC104MachineRequest represents the API request to update an IEC 104 machine
type UpdateIEC104MachineRequest struct {
	Name          *string        `json:"name,omitempty"`
	Port          *int           `json:"port,omitempty" binding:"omitempty,min=1,max=65535"`
	Status        *MachineStatus `json:"status,omitempty"`
	CommonAddress *uint16        `json:"common_address,omitempty" binding:"omitempty,max=65535"`
}
