package iec104

import "github.com/nick-korres/industrial-protocol-simulator/internal/utils"

const (
	// DefaultIEC104Port is the standard IEC 104 port
	DefaultIEC104Port = 2404
	// PortSearchStart is where we start looking for free ports
	PortSearchStart = 2404
	// PortSearchEnd is where we stop looking for free ports
	PortSearchEnd = 2504
)

// FindAvailablePort returns an available port based on the request
// If requestedPort is 0 (not specified), searches for next available port starting from DefaultIEC104Port (2404)
// If requestedPort is specified and available, returns it
// If requestedPort is specified but NOT available, returns an error (does not auto-assign)
func FindAvailablePort(requestedPort int) (int, error) {
	return utils.FindAvailablePort(requestedPort, DefaultIEC104Port, PortSearchStart, PortSearchEnd)
}
