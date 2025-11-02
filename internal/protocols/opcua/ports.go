package opcua

import "github.com/nick-korres/industrial-protocol-simulator/internal/utils"

const (
	// DefaultOPCUAPort is the standard OPC UA port
	DefaultOPCUAPort = 4840
	// PortSearchStart is where we start looking for free ports
	PortSearchStart = 4840
	// PortSearchEnd is where we stop looking for free ports
	PortSearchEnd = 4940
)

// FindAvailablePort returns an available port based on the request
// If requestedPort is 0 (not specified), searches for next available port starting from DefaultOPCUAPort (4840)
// If requestedPort is specified and available, returns it
// If requestedPort is specified but NOT available, returns an error (does not auto-assign)
func FindAvailablePort(requestedPort int) (int, error) {
	return utils.FindAvailablePort(requestedPort, DefaultOPCUAPort, PortSearchStart, PortSearchEnd)
}