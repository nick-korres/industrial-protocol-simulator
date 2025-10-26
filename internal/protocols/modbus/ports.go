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

// FindAvailablePort returns an available port, starting from the given port or default
// If requestedPort is 0, starts from DefaultModbusPort (502)
// If requestedPort is specified and available, returns it
// Otherwise searches for next available port
func FindAvailablePort(requestedPort int) (int, error) {
	// If no port specified, start from default
	if requestedPort == 0 {
		requestedPort = DefaultModbusPort
	}

	// Try the requested port first
	if isPortAvailable(requestedPort) {
		return requestedPort, nil
	}

	// If requested port is taken, search for next available
	for port := requestedPort + 1; port <= PortSearchEnd; port++ {
		if isPortAvailable(port) {
			return port, nil
		}
	}

	// Also try from start if we haven't checked there yet
	if requestedPort > PortSearchStart {
		for port := PortSearchStart; port < requestedPort; port++ {
			if isPortAvailable(port) {
				return port, nil
			}
		}
	}

	return 0, fmt.Errorf("no available ports found in range %d-%d", PortSearchStart, PortSearchEnd)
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