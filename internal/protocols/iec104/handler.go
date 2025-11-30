package iec104

import (
	"log"
	"sync"
	"time"

	"github.com/nick-korres/industrial-protocol-simulator/internal/models"
	"github.com/wendy512/go-iecp5/asdu"
)

// commandHandler implements the server.CommandHandler interface
type commandHandler struct {
	machineID     string
	commonAddress asdu.CommonAddr
	objects       []models.IEC104InformationObject
	mu            sync.RWMutex
}

// OnInterrogation handles general interrogation (client requests all data points)
func (h *commandHandler) OnInterrogation(conn asdu.Connect, pack *asdu.ASDU, qoi asdu.QualifierOfInterrogation) error {
	log.Printf("IEC104: General interrogation received for machine %s", h.machineID)

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Send all information objects to the client
	for _, obj := range h.objects {
		if err := h.sendObject(conn, obj); err != nil {
			log.Printf("Failed to send object IOA %d: %v", obj.IOA, err)
		}
	}

	return nil
}

// OnRead handles read requests for specific information objects
func (h *commandHandler) OnRead(conn asdu.Connect, pack *asdu.ASDU, ioa asdu.InfoObjAddr) error {
	log.Printf("IEC104: Read request for IOA %d on machine %s", ioa, h.machineID)

	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Find the object with matching IOA
	for _, obj := range h.objects {
		if asdu.InfoObjAddr(obj.IOA) == ioa {
			if err := h.sendObject(conn, obj); err != nil {
				log.Printf("Failed to send object IOA %d: %v", obj.IOA, err)
			}
			break
		}
	}

	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// OnASDU handles control commands (write operations)
func (h *commandHandler) OnASDU(conn asdu.Connect, pack *asdu.ASDU) error {
	log.Printf("IEC104: Control command received for machine %s (Type: %d)", h.machineID, pack.Type)

	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)

	// Handle different command types
	switch pack.Type {
	case asdu.C_SC_NA_1: // Single command
		cmd := pack.GetSingleCmd()
		log.Printf("IEC104: Single command - IOA: %d, Value: %v", cmd.Ioa, cmd.Value)
		// Echo back the command as confirmation
		_ = asdu.SingleCmd(conn, pack.Type, pack.Coa, pack.CommonAddr, asdu.SingleCommandInfo{
			Ioa:   cmd.Ioa,
			Value: cmd.Value,
			Qoc:   cmd.Qoc,
		})

	case asdu.C_DC_NA_1: // Double command
		cmd := pack.GetDoubleCmd()
		log.Printf("IEC104: Double command - IOA: %d, Value: %v", cmd.Ioa, cmd.Value)
		_ = asdu.DoubleCmd(conn, pack.Type, pack.Coa, pack.CommonAddr, asdu.DoubleCommandInfo{
			Ioa:   cmd.Ioa,
			Value: cmd.Value,
			Qoc:   cmd.Qoc,
		})

	case asdu.C_SE_NC_1: // Set-point command short floating point
		cmd := pack.GetSetpointFloatCmd()
		log.Printf("IEC104: Setpoint command - IOA: %d, Value: %v", cmd.Ioa, cmd.Value)
		_ = asdu.SetpointCmdFloat(conn, pack.Type, pack.Coa, pack.CommonAddr, asdu.SetpointCommandFloatInfo{
			Ioa:   cmd.Ioa,
			Value: cmd.Value,
			Qos:   cmd.Qos,
		})

	default:
		log.Printf("IEC104: Unhandled command type: %d", pack.Type)
	}

	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// OnCounterInterrogation handles counter interrogation requests
func (h *commandHandler) OnCounterInterrogation(conn asdu.Connect, pack *asdu.ASDU, qcc asdu.QualifierCountCall) error {
	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)
	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// OnClockSync handles clock synchronization requests
func (h *commandHandler) OnClockSync(conn asdu.Connect, pack *asdu.ASDU, t time.Time) error {
	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)
	now := time.Now()
	_ = asdu.ClockSynchronizationCmd(conn, asdu.CauseOfTransmission{Cause: asdu.Activation}, h.commonAddress, now)
	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// OnResetProcess handles process reset requests
func (h *commandHandler) OnResetProcess(conn asdu.Connect, pack *asdu.ASDU, qrp asdu.QualifierOfResetProcessCmd) error {
	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)
	_ = asdu.ResetProcessCmd(conn, asdu.CauseOfTransmission{Cause: asdu.Activation}, h.commonAddress, asdu.QPRGeneralRest)
	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// OnDelayAcquisition handles delay acquisition requests
func (h *commandHandler) OnDelayAcquisition(conn asdu.Connect, pack *asdu.ASDU, msec uint16) error {
	_ = pack.SendReplyMirror(conn, asdu.ActivationCon)
	_ = asdu.DelayAcquireCommand(conn, asdu.CauseOfTransmission{Cause: asdu.Activation}, h.commonAddress, msec)
	_ = pack.SendReplyMirror(conn, asdu.ActivationTerm)
	return nil
}

// sendObject sends an information object to the client based on its type
func (h *commandHandler) sendObject(conn asdu.Connect, obj models.IEC104InformationObject) error {
	coa := asdu.CauseOfTransmission{Cause: asdu.InterrogatedByStation}
	ioa := asdu.InfoObjAddr(obj.IOA)

	switch obj.TypeID {
	case models.IEC104TypeSinglePoint:
		value := false
		if v, ok := obj.InitialValue.(bool); ok {
			value = v
		}
		return asdu.Single(conn, false, coa, h.commonAddress, asdu.SinglePointInfo{
			Ioa:   ioa,
			Value: value,
			Qds:   asdu.QDSGood,
		})

	case models.IEC104TypeDoublePoint:
		value := asdu.DPIIndeterminateOrIntermediate
		if v, ok := obj.InitialValue.(string); ok {
			switch v {
			case "off":
				value = asdu.DPIDeterminedOff
			case "on":
				value = asdu.DPIDeterminedOn
			case "intermediate":
				value = asdu.DPIIndeterminateOrIntermediate
			}
		}
		return asdu.Double(conn, false, coa, h.commonAddress, asdu.DoublePointInfo{
			Ioa:   ioa,
			Value: value,
			Qds:   asdu.QDSGood,
		})

	case models.IEC104TypeMeasuredValueShort:
		value := float32(0.0)
		if v, ok := obj.InitialValue.(float64); ok {
			value = float32(v)
		}
		return asdu.MeasuredValueFloat(conn, false, coa, h.commonAddress, asdu.MeasuredValueFloatInfo{
			Ioa:   ioa,
			Value: value,
			Qds:   asdu.QDSGood,
		})

	default:
		log.Printf("IEC104: Unsupported type ID %d for IOA %d", obj.TypeID, obj.IOA)
	}

	return nil
}
