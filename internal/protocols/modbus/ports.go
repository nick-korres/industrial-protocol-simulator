package modbus

import (
	"fmt"
	"net"
)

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
	// If no port specified, search for next available starting from default
	if requestedPort == 0 {
		for port := PortSearchStart; port <= PortSearchEnd; port++ {
			if isPortAvailable(port) {
				return port, nil
			}
		}
		return 0, fmt.Errorf("no available ports found in range %d-%d", PortSearchStart, PortSearchEnd)
	}

	// Port was explicitly requested - only use that port, fail if unavailable
	if isPortAvailable(requestedPort) {
		return requestedPort, nil
	}

	return 0, fmt.Errorf("requested port %d is not available leave undefined to use next available", requestedPort)
}

// isPortAvailable checks if a port is available by attempting to listen on it
func isPortAvailable(port int) bool {
	address := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return false // Port is in use or unavailable
	}
	listener.Close() // Close immediately, we just wanted to check
	return true
}
