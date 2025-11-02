package opcua

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"os"
	"sync"
	"time"

	"github.com/awcullen/opcua/server"
	"github.com/awcullen/opcua/ua"
	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
)

// ServerManager manages OPC UA server instances
type ServerManager struct {
	servers       map[string]*server.Server // machineID -> server instance
	mu            sync.RWMutex
	errorCallback func(machineID string, err error) // Callback for server errors
}

// NewServerManager creates a new OPC UA server manager
func NewServerManager() *ServerManager {
	// Ensure PKI directory exists for certificates (in data directory)
	os.MkdirAll("./data/pki", 0755)

	// Generate self-signed certificate if it doesn't exist
	certPath := "./data/pki/server.crt"
	keyPath := "./data/pki/server.key"

	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		if err := generateSelfSignedCert(certPath, keyPath); err != nil {
			log.Printf("Warning: Failed to generate self-signed certificate: %v", err)
		} else {
			log.Printf("Generated self-signed certificate for OPC UA server")
		}
	}

	return &ServerManager{
		servers: make(map[string]*server.Server),
	}
}

// generateSelfSignedCert creates a self-signed certificate for testing
func generateSelfSignedCert(certPath, keyPath string) error {
	// Generate private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate private key: %w", err)
	}

	// Create certificate template
	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour) // Valid for 1 year

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return fmt.Errorf("failed to generate serial number: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Industrial Protocol Simulator"},
			CommonName:   "localhost",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	// Create self-signed certificate
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return fmt.Errorf("failed to create certificate: %w", err)
	}

	// Write certificate to file
	certOut, err := os.Create(certPath)
	if err != nil {
		return fmt.Errorf("failed to create cert file: %w", err)
	}
	defer certOut.Close()

	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		return fmt.Errorf("failed to write certificate: %w", err)
	}

	// Write private key to file
	keyOut, err := os.Create(keyPath)
	if err != nil {
		return fmt.Errorf("failed to create key file: %w", err)
	}
	defer keyOut.Close()

	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	if err := pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privateKeyBytes}); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	return nil
}

// SetErrorCallback sets a callback function to handle server errors
func (m *ServerManager) SetErrorCallback(callback func(machineID string, err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorCallback = callback
}

// CreateServer creates and starts an OPC UA server for a machine
func (m *ServerManager) CreateServer(machineID string, config models.CreateOPCUAMachineRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if server already exists
	if _, exists := m.servers[machineID]; exists {
		return fmt.Errorf("server already exists for machine: %s", machineID)
	}

	// Build endpoint URL
	endpoint := fmt.Sprintf("opc.tcp://localhost:%d", config.Port)

	// Create server configuration with security disabled for simplicity
	srv, err := server.New(
		ua.ApplicationDescription{
			ApplicationURI: fmt.Sprintf("urn:%s", config.ServerName),
			ProductURI:     "urn:industrial-protocol-simulator",
			ApplicationName: ua.LocalizedText{
				Text:   config.ServerName,
				Locale: "en",
			},
			ApplicationType:     ua.ApplicationTypeServer,
			GatewayServerURI:    "",
			DiscoveryProfileURI: "",
			DiscoveryURLs:       []string{endpoint},
		},
		"./data/pki/server.crt",
		"./data/pki/server.key",
		endpoint,
		server.WithAnonymousIdentity(true),       // Allow anonymous access
		server.WithSecurityPolicyNone(true),      // No security policy
		server.WithInsecureSkipVerify(),          // Skip certificate verification
	)

	if err != nil {
		return fmt.Errorf("failed to create OPC UA server: %w", err)
	}

	// Get namespace manager
	nm := srv.NamespaceManager()

	// Register custom namespace if provided
	var nsIndex uint16 = 2 // Default to namespace 2 (0=OPC UA, 1=Server)
	if config.Namespace != "" {
		nsIndex = nm.Add(config.Namespace)
	}

	// Add nodes to the address space
	if err := m.addNodesToServer(srv, nm, nsIndex, config.Nodes); err != nil {
		return fmt.Errorf("failed to add nodes: %w", err)
	}

	// Start server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Printf("OPC UA server error for machine %s: %v", machineID, err)

			// Call error callback if set
			m.mu.RLock()
			callback := m.errorCallback
			m.mu.RUnlock()

			if callback != nil {
				callback(machineID, err)
			}
		}
	}()

	// Store the server instance
	m.servers[machineID] = srv

	return nil
}

// StopServer stops an OPC UA server
func (m *ServerManager) StopServer(machineID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	srv, exists := m.servers[machineID]
	if !exists {
		return fmt.Errorf("server not found for machine: %s", machineID)
	}

	// Close the server
	if err := srv.Close(); err != nil {
		return fmt.Errorf("failed to close server: %w", err)
	}

	// Remove from map
	delete(m.servers, machineID)

	return nil
}

// GetServer retrieves a server instance (for node operations via API)
func (m *ServerManager) GetServer(machineID string) (*server.Server, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	srv, exists := m.servers[machineID]
	if !exists {
		return nil, fmt.Errorf("server not found for machine: %s", machineID)
	}

	return srv, nil
}

// addNodesToServer adds nodes to the OPC UA server address space
func (m *ServerManager) addNodesToServer(srv *server.Server, nm *server.NamespaceManager, nsIndex uint16, nodes []models.OPCUANode) error {
	// Create a map for quick parent lookup
	nodeMap := make(map[string]ua.NodeID)

	// Objects folder ID (standard OPC UA node)
	objectsFolder := ua.ParseNodeID("i=85")

	// Add nodes in order (parents before children)
	for _, node := range nodes {
		// Parse node ID
		nodeID := parseNodeID(node.NodeID, nsIndex)
		nodeMap[node.NodeID] = nodeID

		// Determine parent node ID
		var parentID ua.NodeID
		if node.ParentNodeID == "" {
			// Root under Objects folder
			parentID = objectsFolder
		} else {
			var ok bool
			parentID, ok = nodeMap[node.ParentNodeID]
			if !ok {
				return fmt.Errorf("parent node %s not found for node %s (ensure parents are defined before children)", node.ParentNodeID, node.NodeID)
			}
		}

		switch node.NodeClass {
		case models.OPCUANodeClassObject:
			// Create object node with reference to parent
			objNode := server.NewObjectNode(
				srv,
				nodeID,
				ua.NewQualifiedName(nsIndex, node.BrowseName),
				ua.NewLocalizedText("", node.BrowseName),
				ua.NewLocalizedText("", ""),
				nil, // rolePermissions
				[]ua.Reference{
					{
						ReferenceTypeID: ua.ParseNodeID("i=35"), // Organizes
						IsInverse:       true,
						TargetID:        ua.NewExpandedNodeID(parentID),
					},
					{
						ReferenceTypeID: ua.ParseNodeID("i=40"), // HasTypeDefinition
						IsInverse:       false,
						TargetID:        ua.NewExpandedNodeID(ua.ParseNodeID("i=58")), // BaseObjectType
					},
				},
				0, // eventNotifier
			)

			if err := nm.AddNode(objNode); err != nil {
				return fmt.Errorf("failed to add object node %s: %w", node.NodeID, err)
			}

		case models.OPCUANodeClassVariable:
			// Parse data type and initial value
			dataTypeID, value, err := m.parseVariableData(node)
			if err != nil {
				return fmt.Errorf("failed to parse variable data for %s: %w", node.NodeID, err)
			}

			// Create variable node with reference to parent
			varNode := server.NewVariableNode(
				srv,
				nodeID,
				ua.NewQualifiedName(nsIndex, node.BrowseName),
				ua.NewLocalizedText("", node.BrowseName),
				ua.NewLocalizedText("", ""),
				nil, // rolePermissions
				[]ua.Reference{
					{
						ReferenceTypeID: ua.ParseNodeID("i=47"), // HasComponent
						IsInverse:       true,
						TargetID:        ua.NewExpandedNodeID(parentID),
					},
					{
						ReferenceTypeID: ua.ParseNodeID("i=40"), // HasTypeDefinition
						IsInverse:       false,
						TargetID:        ua.NewExpandedNodeID(ua.ParseNodeID("i=63")), // BaseDataVariableType
					},
				},
				value,
				dataTypeID,
				ua.ValueRankScalar,
				nil,                                                   // arrayDimensions
				ua.AccessLevelsCurrentRead|ua.AccessLevelsCurrentWrite, // read/write access
				0,                                                      // minimumSamplingInterval
				false,                                                  // historizing
				nil,                                                    // historian
			)

			if err := nm.AddNode(varNode); err != nil {
				return fmt.Errorf("failed to add variable node %s: %w", node.NodeID, err)
			}
		}
	}

	return nil
}

// parseNodeID converts string node ID to ua.NodeID
func parseNodeID(nodeIDStr string, defaultNS uint16) ua.NodeID {
	// Try to parse the node ID string (e.g., "ns=2;s=Temperature" or "i=1001")
	parsed := ua.ParseNodeID(nodeIDStr)

	// If parsing returns a simple string without namespace prefix, create NodeID with default namespace
	if _, ok := parsed.(ua.NodeIDString); !ok {
		// If it's not already a NodeIDString, treat as string in default namespace
		return ua.NewNodeIDString(defaultNS, nodeIDStr)
	}

	return parsed
}

// parseVariableData converts OPC UA data type and initial value to UA types
func (m *ServerManager) parseVariableData(node models.OPCUANode) (ua.NodeID, ua.DataValue, error) {
	var dataTypeID ua.NodeID
	var value interface{}

	// Map data type to OPC UA type ID and parse initial value
	switch node.DataType {
	case models.OPCUABoolean:
		dataTypeID = ua.ParseNodeID("i=1") // Boolean
		if val, ok := node.InitialValue.(bool); ok {
			value = val
		} else {
			value = false
		}

	case models.OPCUAByte:
		dataTypeID = ua.ParseNodeID("i=3") // Byte
		if val, ok := node.InitialValue.(float64); ok {
			value = byte(val)
		} else {
			value = byte(0)
		}

	case models.OPCUAInt16:
		dataTypeID = ua.ParseNodeID("i=4") // Int16
		if val, ok := node.InitialValue.(float64); ok {
			value = int16(val)
		} else {
			value = int16(0)
		}

	case models.OPCUAUInt16:
		dataTypeID = ua.ParseNodeID("i=5") // UInt16
		if val, ok := node.InitialValue.(float64); ok {
			value = uint16(val)
		} else {
			value = uint16(0)
		}

	case models.OPCUAInt32:
		dataTypeID = ua.ParseNodeID("i=6") // Int32
		if val, ok := node.InitialValue.(float64); ok {
			value = int32(val)
		} else {
			value = int32(0)
		}

	case models.OPCUAUInt32:
		dataTypeID = ua.ParseNodeID("i=7") // UInt32
		if val, ok := node.InitialValue.(float64); ok {
			value = uint32(val)
		} else {
			value = uint32(0)
		}

	case models.OPCUAFloat:
		dataTypeID = ua.ParseNodeID("i=10") // Float
		if val, ok := node.InitialValue.(float64); ok {
			value = float32(val)
		} else {
			value = float32(0)
		}

	case models.OPCUADouble:
		dataTypeID = ua.ParseNodeID("i=11") // Double
		if val, ok := node.InitialValue.(float64); ok {
			value = val
		} else {
			value = float64(0)
		}

	case models.OPCUAString:
		dataTypeID = ua.ParseNodeID("i=12") // String
		if val, ok := node.InitialValue.(string); ok {
			value = val
		} else {
			value = ""
		}

	case models.OPCUADateTime:
		dataTypeID = ua.ParseNodeID("i=13") // DateTime
		value = time.Now()

	default:
		return nil, ua.DataValue{}, fmt.Errorf("unsupported data type: %s", node.DataType)
	}

	return dataTypeID, ua.NewDataValue(value, 0, time.Time{}, 0, time.Time{}, 0), nil
}
