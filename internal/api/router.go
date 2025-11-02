package api

import "github.com/gin-gonic/gin"

// SetupRouter creates and configures the API router
func SetupRouter() *gin.Engine {
	router := gin.Default()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Modbus routes
		modbus := v1.Group("/modbus")
		{
			modbus.POST("/machines", createModbusMachine)
			modbus.GET("/machines", listModbusMachines)
			modbus.GET("/machines/:id", getModbusMachine)
			modbus.PATCH("/machines/:id", updateModbusMachine)
			modbus.DELETE("/machines/:id", deleteModbusMachine)

			// Register configuration routes
			modbus.GET("/machines/:id/registers", getModbusRegisters)
			modbus.POST("/machines/:id/registers", addModbusRegisters)
			modbus.DELETE("/machines/:id/registers/:register_type/:address", deleteModbusRegister)
		}

		// OPC UA routes
		opcua := v1.Group("/opcua")
		{
			opcua.POST("/machines", createOPCUAMachine)
			opcua.GET("/machines", listOPCUAMachines)
			opcua.GET("/machines/:id", getOPCUAMachine)
			opcua.PATCH("/machines/:id", updateOPCUAMachine)
			opcua.DELETE("/machines/:id", deleteOPCUAMachine)

			// Node configuration routes
			opcua.GET("/machines/:id/nodes", getOPCUANodes)
			opcua.POST("/machines/:id/nodes", addOPCUANodes)
			opcua.DELETE("/machines/:id/nodes/:node_id", deleteOPCUANode)
		}

		// IEC 104 routes (placeholder for future implementation)
		iec104 := v1.Group("/iec104")
		{
			iec104.POST("/machines", notImplemented)
		}
	}

	return router
}

// notImplemented returns a 501 Not Implemented response
func notImplemented(c *gin.Context) {
	c.JSON(501, gin.H{"error": "Not implemented yet"})
}