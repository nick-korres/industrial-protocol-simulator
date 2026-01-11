package models

// ModbusRegisterType represents the type of Modbus address space
type ModbusRegisterType string

const (
	ModbusCoil            ModbusRegisterType = "coil"             // Read/write bits (function codes 01, 05, 15)
	ModbusDiscreteInput   ModbusRegisterType = "discrete_input"   // Read-only bits (function code 02)
	ModbusInputRegister   ModbusRegisterType = "input_register"   // Read-only 16-bit (function code 04)
	ModbusHoldingRegister ModbusRegisterType = "holding_register" // Read/write 16-bit (function codes 03, 06, 16)
)

// ModbusDataType represents how register values are interpreted
type ModbusDataType string

const (
	ModbusBool    ModbusDataType = "bool"    // For coils/discrete inputs
	ModbusUint16  ModbusDataType = "uint16"  // Single register (0-65535)
	ModbusInt16   ModbusDataType = "int16"   // Single register (-32768 to 32767)
	ModbusUint32  ModbusDataType = "uint32"  // Two registers
	ModbusInt32   ModbusDataType = "int32"   // Two registers
	ModbusFloat32 ModbusDataType = "float32" // Two registers (IEEE-754)
)

// ModbusRegister defines a register/coil in a Modbus machine
type ModbusRegister struct {
	Address      uint16             `json:"address" binding:"required,max=65535"`
	RegisterType ModbusRegisterType `json:"register_type" binding:"required"`
	DataType     ModbusDataType     `json:"data_type" binding:"required"`
	Name         string             `json:"name" binding:"required"`
	InitialValue interface{}        `json:"initial_value"` // Type depends on DataType
	ReadOnly     bool               `json:"read_only"`     // Override default read/write permissions
	Simulation   *SimulationConfig  `json:"simulation,omitempty"`
}

// CreateModbusMachineRequest represents the API request to create a Modbus machine
type CreateModbusMachineRequest struct {
	BaseMachineRequest
	UnitID    uint8            `json:"unit_id" binding:"min=1,max=247"` // Modbus unit/slave ID (1-247), default: 1
	Registers []ModbusRegister `json:"registers"`                       // Define available registers
}

// UpdateModbusMachineRequest represents the API request to update a Modbus machine
type UpdateModbusMachineRequest struct {
	Name   *string        `json:"name,omitempty"`
	Port   *int           `json:"port,omitempty" binding:"omitempty,min=1,max=65535"`
	Status *MachineStatus `json:"status,omitempty"` // Start/stop the server process
	UnitID *uint8         `json:"unit_id,omitempty" binding:"omitempty,min=1,max=247"`
}
