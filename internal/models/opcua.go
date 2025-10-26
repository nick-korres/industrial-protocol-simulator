package models

// OPCUANodeClass represents the class of an OPC UA node
type OPCUANodeClass string

const (
	OPCUANodeClassObject   OPCUANodeClass = "Object"   // Container for variables/objects
	OPCUANodeClassVariable OPCUANodeClass = "Variable" // Holds data values
)

// OPCUADataType represents OPC UA built-in data types
type OPCUADataType string

const (
	OPCUABoolean  OPCUADataType = "Boolean"  // true/false
	OPCUAByte     OPCUADataType = "Byte"     // 0-255
	OPCUAInt16    OPCUADataType = "Int16"    // -32768 to 32767
	OPCUAUInt16   OPCUADataType = "UInt16"   // 0-65535
	OPCUAInt32    OPCUADataType = "Int32"    // 32-bit signed
	OPCUAUInt32   OPCUADataType = "UInt32"   // 32-bit unsigned
	OPCUAFloat    OPCUADataType = "Float"    // 32-bit float
	OPCUADouble   OPCUADataType = "Double"   // 64-bit float
	OPCUAString   OPCUADataType = "String"   // UTF-8 string
	OPCUADateTime OPCUADataType = "DateTime" // Timestamp
)

// OPCUANode defines a node in the OPC UA address space
type OPCUANode struct {
	NodeID       string         `json:"node_id" binding:"required"`       // e.g., "ns=2;i=1001" or "ns=2;s=Temperature"
	BrowseName   string         `json:"browse_name" binding:"required"`   // Human-readable name
	NodeClass    OPCUANodeClass `json:"node_class" binding:"required"`    // "Object" or "Variable"
	ParentNodeID string         `json:"parent_node_id"`                   // Parent node (empty = root Objects folder)

	// For Variable nodes only
	DataType     OPCUADataType `json:"data_type,omitempty"`     // Type of value (required if NodeClass=Variable)
	InitialValue interface{}   `json:"initial_value,omitempty"` // Initial value (for Variable nodes)
}

// CreateOPCUAMachineRequest represents the API request to create an OPC UA machine
type CreateOPCUAMachineRequest struct {
	BaseMachineRequest
	ServerName      string      `json:"server_name" binding:"required"` // Application name
	Namespace       string      `json:"namespace"`                      // Custom namespace URI (optional)
	SecurityEnabled bool        `json:"security_enabled"`               // Whether to enable security/certificates
	Nodes           []OPCUANode `json:"nodes"`                          // Define node hierarchy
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