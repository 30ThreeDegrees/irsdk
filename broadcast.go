package irsdk

import (
	"math"
)

// broadcaster abstracts the platform-specific broadcast mechanism.
type broadcaster interface {
	sendBroadcast(cmd BroadcastCmd, var1, var2, var3 int32) error
}

// BroadcastMsg sends a raw broadcast message to iRacing.
func (c *Connection) BroadcastMsg(cmd BroadcastCmd, var1, var2, var3 int32) error {
	return c.broadcaster.sendBroadcast(cmd, var1, var2, var3)
}

func (c *Connection) CamSwitchPos(position, group, camera int32) error {
	return c.BroadcastMsg(BroadcastCamSwitchPos, position, group, camera)
}

func (c *Connection) CamSwitchNum(carNum string, group, camera int32) error {
	return c.BroadcastMsg(BroadcastCamSwitchNum, padCarNum(carNum), group, camera)
}

func (c *Connection) CamSetState(state CameraState) error {
	return c.BroadcastMsg(BroadcastCamSetState, int32(state), 0, 0)
}

func (c *Connection) ReplaySetPlaySpeed(speed int32, slowMotion bool) error {
	sm := int32(0)
	if slowMotion {
		sm = 1
	}
	return c.BroadcastMsg(BroadcastReplaySetPlaySpeed, speed, sm, 0)
}

func (c *Connection) ReplaySetPlayPosition(mode ReplayPosMode, frameNum int32) error {
	return c.BroadcastMsg(BroadcastReplaySetPlayPosition, int32(mode), frameNum, 0)
}

func (c *Connection) ReplaySearch(mode ReplaySearchMode) error {
	return c.BroadcastMsg(BroadcastReplaySearch, int32(mode), 0, 0)
}

func (c *Connection) ReplaySetState(mode ReplayStateMode) error {
	return c.BroadcastMsg(BroadcastReplaySetState, int32(mode), 0, 0)
}

func (c *Connection) ReplaySearchSessionTime(sessionNum, sessionTimeMs int32) error {
	return c.BroadcastMsg(BroadcastReplaySearchSessionTime, sessionNum, sessionTimeMs, 0)
}

func (c *Connection) SendPitCommand(cmd PitCommand, val int32) error {
	return c.BroadcastMsg(BroadcastPitCommand, int32(cmd), val, 0)
}

func (c *Connection) ChatBegin() error {
	return c.BroadcastMsg(BroadcastChatCommand, int32(ChatCommandModeBeginChat), 0, 0)
}

func (c *Connection) ChatMacro(macroNum int32) error {
	return c.BroadcastMsg(BroadcastChatCommand, int32(ChatCommandModeMacro), macroNum, 0)
}

func (c *Connection) ChatReply() error {
	return c.BroadcastMsg(BroadcastChatCommand, int32(ChatCommandModeReply), 0, 0)
}

func (c *Connection) ChatCancel() error {
	return c.BroadcastMsg(BroadcastChatCommand, int32(ChatCommandModeCancel), 0, 0)
}

func (c *Connection) TelemetryCommand(cmd TelemetryCommand) error {
	return c.BroadcastMsg(BroadcastTelemetryCommand, int32(cmd), 0, 0)
}

func (c *Connection) ReloadAllTextures() error {
	return c.BroadcastMsg(BroadcastReloadTextures, int32(ReloadTexturesModeAll), 0, 0)
}

func (c *Connection) ReloadTexture(carIdx int32) error {
	return c.BroadcastMsg(BroadcastReloadTextures, int32(ReloadTexturesModeCarIdx), carIdx, 0)
}

func (c *Connection) VideoCapture(cmd VideoCaptureMode) error {
	return c.BroadcastMsg(BroadcastVideoCapture, int32(cmd), 0, 0)
}

// FFBCommand sets the max force feedback force. The float32 is
// IEEE 754 bit-cast to int32 for the broadcast message.
func (c *Connection) FFBCommand(maxForce float32) error {
	bits := math.Float32bits(maxForce)
	return c.BroadcastMsg(BroadcastFFBCommand, int32(FFBCommandMaxForce), int32(bits), 0)
}
