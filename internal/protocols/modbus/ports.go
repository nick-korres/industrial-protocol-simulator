package modbus

import "github.com/nick-korres/industrial-protocol-simulator/internal/utils"

const (
	// DefaultModbusPort is the standard Modbus TCP port
	DefaultModbusPort = 502
	// PortSearchStart is where we start looking for free ports
	PortSearchStart = 502
	// PortSearchEnd is where we stop looking for free ports
	PortSearchEnd = 600
)

// FindAvailablePort returns an available port based on the request
// If requestedPort is 0 (not specified), searches for next available port starting from DefaultModbusPort (502)
// If requestedPort is specified and available, returns it
// If requestedPort is specified but NOT available, returns an error (does not auto-assign)
func FindAvailablePort(requestedPort int) (int, error) {
	return utils.FindAvailablePort(requestedPort, DefaultModbusPort, PortSearchStart, PortSearchEnd)
}
