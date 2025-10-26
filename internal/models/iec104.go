package models

// IEC104TypeID represents the type identifier for information objects
type IEC104TypeID uint8

const (
	// Monitoring - Process information in monitor direction
	IEC104TypeSinglePoint         IEC104TypeID = 1  // M_SP_NA_1 - Single-point (on/off)
	IEC104TypeDoublePoint         IEC104TypeID = 3  // M_DP_NA_1 - Double-point (4 states)
	IEC104TypeMeasuredValueShort  IEC104TypeID = 13 // M_ME_NC_1 - Short float
	IEC104TypeSinglePointWithTime IEC104TypeID = 30 // M_SP_TB_1 - Single-point with timestamp
	IEC104TypeMeasuredValueWithTime IEC104TypeID = 36 // M_ME_TF_1 - Short float with timestamp

	// Control - Process information in control direction
	IEC104TypeSingleCommand   IEC104TypeID = 45 // C_SC_NA_1 - Single command
	IEC104TypeDoubleCommand   IEC104TypeID = 46 // C_DC_NA_1 - Double command
	IEC104TypeSetpointCommand IEC104TypeID = 50 // C_SE_NC_1 - Setpoint (short float)
)

// IEC104InformationObject defines a data point in an IEC 104 machine
type IEC104InformationObject struct {
	IOA          uint32       `json:"ioa" binding:"required,max=16777215"` // Information Object Address (0-16777215)
	TypeID       IEC104TypeID `json:"type_id" binding:"required"`          // Type identifier
	Name         string       `json:"name" binding:"required"`             // Human-readable name
	InitialValue interface{}  `json:"initial_value"`                       // Initial value (type depends on TypeID)
}

// CreateIEC104MachineRequest represents the API request to create an IEC 104 machine
type CreateIEC104MachineRequest struct {
	BaseMachineRequest
	CommonAddress uint16                    `json:"common_address" binding:"max=65535"` // CASDU - Station address (0-65535)
	Objects       []IEC104InformationObject `json:"objects"`                            // Define information objects
}

// UpdateIEC104MachineRequest represents the API request to update an IEC 104 machine
type UpdateIEC104MachineRequest struct {
	Name          *string        `json:"name,omitempty"`
	Port          *int           `json:"port,omitempty" binding:"omitempty,min=1,max=65535"`
	Status        *MachineStatus `json:"status,omitempty"`
	CommonAddress *uint16        `json:"common_address,omitempty" binding:"omitempty,max=65535"`
}