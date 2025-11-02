package api

import (
	"testing"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

func TestValidateRegisterAddresses(t *testing.T) {
	tests := []struct {
		name        string
		registers   []models.ModbusRegister
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid registers with unique addresses",
			registers: []models.ModbusRegister{
				{RegisterType: "coil", Address: 0, DataType: "bool", Name: "coil0"},
				{RegisterType: "coil", Address: 1, DataType: "bool", Name: "coil1"},
				{RegisterType: "holding_register", Address: 0, DataType: "uint16", Name: "hold0"},
				{RegisterType: "holding_register", Address: 1, DataType: "uint16", Name: "hold1"},
			},
			expectError: false,
		},
		{
			name: "duplicate address in same register type",
			registers: []models.ModbusRegister{
				{RegisterType: "coil", Address: 0, DataType: "bool", Name: "coil0"},
				{RegisterType: "coil", Address: 0, DataType: "bool", Name: "coil0_dup"},
			},
			expectError: true,
			errorMsg:    "duplicate address 0 in coil",
		},
		{
			name: "duplicate address in holding registers",
			registers: []models.ModbusRegister{
				{RegisterType: "holding_register", Address: 100, DataType: "uint16", Name: "hold100"},
				{RegisterType: "holding_register", Address: 100, DataType: "uint16", Name: "hold100_dup"},
			},
			expectError: true,
			errorMsg:    "duplicate address 100 in holding_register",
		},
		{
			name: "same address in different register types (valid)",
			registers: []models.ModbusRegister{
				{RegisterType: "coil", Address: 0, DataType: "bool", Name: "coil0"},
				{RegisterType: "discrete_input", Address: 0, DataType: "bool", Name: "disc0"},
				{RegisterType: "holding_register", Address: 0, DataType: "uint16", Name: "hold0"},
				{RegisterType: "input_register", Address: 0, DataType: "uint16", Name: "input0"},
			},
			expectError: false,
		},
		{
			name:        "empty register list",
			registers:   []models.ModbusRegister{},
			expectError: false,
		},
		{
			name: "single register",
			registers: []models.ModbusRegister{
				{RegisterType: "holding_register", Address: 42, DataType: "uint16", Name: "answer"},
			},
			expectError: false,
		},
		{
			name: "multiple duplicates",
			registers: []models.ModbusRegister{
				{RegisterType: "coil", Address: 5, DataType: "bool", Name: "coil5_1"},
				{RegisterType: "coil", Address: 5, DataType: "bool", Name: "coil5_2"},
				{RegisterType: "coil", Address: 5, DataType: "bool", Name: "coil5_3"},
			},
			expectError: true,
			errorMsg:    "duplicate address 5 in coil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegisterAddresses(tt.registers)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
			}
		})
	}
}