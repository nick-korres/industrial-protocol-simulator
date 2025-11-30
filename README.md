# Industrial Protocol Simulator

A REST API-based simulator for industrial communication protocols. Easily create and manage virtual devices for Modbus TCP, OPC UA, and IEC 60870-5-104 protocols.

## Features

- **Multiple Protocol Support**
  - Modbus TCP (Registers: Holding, Input, Coils, Discrete Inputs)
  - OPC UA (Hierarchical nodes with Objects and Variables)
  - IEC 60870-5-104 (Information objects with Single/Double Points and Measured Values)

- **REST API Management**
  - Create, read, update, and delete virtual devices
  - Start/stop protocol servers on demand
  - Hot reload configuration changes
  - Persistent storage with SQLite

- **Developer-Friendly**
  - Auto port allocation within protocol-specific ranges
  - Endpoint URLs in API responses
  - Comprehensive Postman collection
  - Automatic restoration of running devices on startup

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Git

### Installation

1. Clone the repository:
```bash
git clone https://github.com/nick-korres/industrial-protocol-simulator.git
cd industrial-protocol-simulator
```

2. Install dependencies:
```bash
go mod download
```

3. Build the project:
```bash
go build -o simulator ./cmd/server
```

4. Run the simulator:
```bash
./simulator
```

The API server will start on `http://localhost:8080`

## Usage

### API Endpoints

The simulator exposes a REST API on port 8080. All endpoints follow the pattern:
```
http://localhost:8080/api/v1/{protocol}/machines
```

Supported protocols: `modbus`, `opcua`, `iec104`

### Using Postman

Import the `postman_collection.json` file into Postman for ready-to-use examples of all API endpoints.

### Example: Create a Modbus Device

```bash
curl -X POST http://localhost:8080/api/v1/modbus/machines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Factory Line 1",
    "port": 502,
    "unit_id": 1,
    "registers": [
      {
        "address": 100,
        "register_type": "holding_register",
        "data_type": "uint16",
        "name": "Temperature",
        "initial_value": 42,
        "read_only": false
      }
    ]
  }'
```

### Example: Create an OPC UA Device

```bash
curl -X POST http://localhost:8080/api/v1/opcua/machines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Line",
    "port": 4840,
    "namespace": "ProductionLine",
    "nodes": [
      {
        "node_id": "Device1",
        "browse_name": "Device1",
        "node_class": "object"
      },
      {
        "node_id": "Device1.Temperature",
        "browse_name": "Temperature",
        "node_class": "variable",
        "parent_node_id": "Device1",
        "data_type": "Double",
        "initial_value": 23.5
      }
    ]
  }'
```

### Example: Create an IEC 104 Device

```bash
curl -X POST http://localhost:8080/api/v1/iec104/machines \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Substation 1",
    "port": 2404,
    "common_address": 1,
    "objects": [
      {
        "ioa": 100,
        "type_id": 1,
        "name": "Circuit Breaker Status",
        "initial_value": true
      },
      {
        "ioa": 300,
        "type_id": 13,
        "name": "Voltage L1",
        "initial_value": 230.5
      }
    ]
  }'
```

## Connecting Clients

### Modbus TCP
Use any Modbus TCP client (e.g., ModbusPal, pymodbus, QModMaster):
```
Host: localhost
Port: 502 (or as specified in machine)
Unit ID: 1 (or as specified in machine)
```

### OPC UA
Use any OPC UA client (e.g., UAExpert, OPC UA Client GUI):
```
Endpoint: opc.tcp://localhost:4840
```

### IEC 60870-5-104
Use any IEC 104 client (e.g., QTester104, lib60870 test client):
```
Host: localhost
Port: 2404
Common Address: 1 (or as specified in machine)
```

## API Reference

### Common Operations

#### List All Machines
```
GET /api/v1/{protocol}/machines
```

#### Get Machine Details
```
GET /api/v1/{protocol}/machines/{id}
```

#### Update Machine
```
PATCH /api/v1/{protocol}/machines/{id}
Body: { "name": "New Name", "status": "stopped" }
```

#### Delete Machine
```
DELETE /api/v1/{protocol}/machines/{id}
```

### Protocol-Specific Operations

#### Modbus - Manage Registers
```
GET    /api/v1/modbus/machines/{id}/registers
POST   /api/v1/modbus/machines/{id}/registers
DELETE /api/v1/modbus/machines/{id}/registers/{register_type}/{address}
```

#### OPC UA - Manage Nodes
```
GET    /api/v1/opcua/machines/{id}/nodes
POST   /api/v1/opcua/machines/{id}/nodes
DELETE /api/v1/opcua/machines/{id}/nodes/{node_id}
```

#### IEC 104 - Manage Information Objects
```
GET    /api/v1/iec104/machines/{id}/objects
POST   /api/v1/iec104/machines/{id}/objects
DELETE /api/v1/iec104/machines/{id}/objects/{ioa}
```

## Port Ranges

The simulator automatically allocates ports within these ranges:

- **Modbus TCP**: 502-602 (default: 502)
- **OPC UA**: 4840-4940 (default: 4840)
- **IEC 104**: 2404-2504 (default: 2404)

## Data Storage

Configuration and machine state are persisted in `./data/simulator.db` (SQLite).

OPC UA certificates are auto-generated in `./data/pki/`.

## Development

### Project Structure

```
.
├── cmd/server/          # Application entry point
├── internal/
│   ├── api/            # REST API handlers and routes
│   ├── models/         # Data models and request/response types
│   ├── protocols/      # Protocol-specific implementations
│   │   ├── modbus/
│   │   ├── opcua/
│   │   └── iec104/
│   ├── storage/        # Database layer (SQLite)
│   └── utils/          # Shared utilities
└── postman_collection.json  # Postman API collection
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./internal/api
```

### Building for Production

```bash
# Build optimized binary
go build -ldflags="-s -w" -o simulator ./cmd/server

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o simulator-linux ./cmd/server

# Cross-compile for Windows
GOOS=windows GOARCH=amd64 go build -o simulator.exe ./cmd/server
```

## Protocol Details

### Modbus TCP
- Supports all register types (Holding, Input, Coils, Discrete Inputs)
- Multiple data types (uint16, int16, uint32, int32, float32, bool)
- Configurable read-only registers
- Hot reload on register add/delete

### OPC UA
- Hierarchical address space with Objects and Variables
- Flat storage with parent references for efficiency
- Supported data types: Boolean, Int32, Double, String
- Self-signed certificate auto-generation
- Hot reload on node add/delete

### IEC 60870-5-104
- Single Point (Type 1): Boolean values for digital status
- Double Point (Type 3): Three-state values (off/on/intermediate)
- Measured Value Short Float (Type 13): Analog measurements
- General interrogation support
- Command handling (single, double, setpoint)
- Hot reload on information object add/delete

## License

This project is licensed under the MIT License.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## Support

For questions or issues, please open an issue on GitHub.
