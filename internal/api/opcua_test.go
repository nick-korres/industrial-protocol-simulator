package api

import (
	"testing"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

func TestValidateNodeIDs(t *testing.T) {
	tests := []struct {
		name    string
		nodes   []models.OPCUANode
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty nodes list",
			nodes:   []models.OPCUANode{},
			wantErr: false,
		},
		{
			name: "single node",
			nodes: []models.OPCUANode{
				{NodeID: "Device1", BrowseName: "Device1", NodeClass: models.OPCUANodeClassObject},
			},
			wantErr: false,
		},
		{
			name: "multiple unique nodes",
			nodes: []models.OPCUANode{
				{NodeID: "Device1", BrowseName: "Device1", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Device2", BrowseName: "Device2", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Temperature", BrowseName: "Temperature", NodeClass: models.OPCUANodeClassVariable},
			},
			wantErr: false,
		},
		{
			name: "duplicate node IDs",
			nodes: []models.OPCUANode{
				{NodeID: "Device1", BrowseName: "Device1", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Device1", BrowseName: "DifferentName", NodeClass: models.OPCUANodeClassObject},
			},
			wantErr: true,
			errMsg:  "duplicate node ID: Device1",
		},
		{
			name: "duplicate in middle of list",
			nodes: []models.OPCUANode{
				{NodeID: "Device1", BrowseName: "Device1", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Device2", BrowseName: "Device2", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Device1", BrowseName: "Device1Copy", NodeClass: models.OPCUANodeClassObject},
			},
			wantErr: true,
			errMsg:  "duplicate node ID: Device1",
		},
		{
			name: "multiple duplicates - first one reported",
			nodes: []models.OPCUANode{
				{NodeID: "Node1", BrowseName: "Node1", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Node2", BrowseName: "Node2", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Node1", BrowseName: "Node1Dup", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Node2", BrowseName: "Node2Dup", NodeClass: models.OPCUANodeClassObject},
			},
			wantErr: true,
			errMsg:  "duplicate node ID: Node1",
		},
		{
			name: "hierarchical nodes with unique IDs",
			nodes: []models.OPCUANode{
				{NodeID: "Device1", BrowseName: "Device1", NodeClass: models.OPCUANodeClassObject},
				{NodeID: "Device1.Temperature", BrowseName: "Temperature", NodeClass: models.OPCUANodeClassVariable, ParentNodeID: "Device1"},
				{NodeID: "Device1.Pressure", BrowseName: "Pressure", NodeClass: models.OPCUANodeClassVariable, ParentNodeID: "Device1"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateNodeIDs(tt.nodes)
			if tt.wantErr {
				if err == nil {
					t.Errorf("validateNodeIDs() expected error but got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("validateNodeIDs() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("validateNodeIDs() unexpected error = %v", err)
				}
			}
		})
	}
}
