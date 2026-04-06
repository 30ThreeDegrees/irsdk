package irsdk

import (
	"math"
	"testing"
)

// mockBroadcaster records broadcast messages for testing.
type mockBroadcaster struct {
	calls []broadcastCall
}

type broadcastCall struct {
	cmd  BroadcastCmd
	var1 int32
	var2 int32
	var3 int32
}

func (m *mockBroadcaster) sendBroadcast(cmd BroadcastCmd, var1, var2, var3 int32) error {
	m.calls = append(m.calls, broadcastCall{cmd, var1, var2, var3})
	return nil
}

// newTestConnectionWithBroadcaster creates a Connection that uses a mock broadcaster.
func newTestConnectionWithBroadcaster() (*Connection, *mockBroadcaster) {
	mock := &mockBroadcaster{}
	c := &Connection{
		broadcaster: mock,
	}
	return c, mock
}

func TestCamSwitchPos(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	if err := c.CamSwitchPos(3, 1, 2); err != nil {
		t.Fatal(err)
	}
	if len(mock.calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.calls))
	}
	call := mock.calls[0]
	if call.cmd != BroadcastCamSwitchPos || call.var1 != 3 || call.var2 != 1 || call.var3 != 2 {
		t.Errorf("CamSwitchPos call = %+v", call)
	}
}

func TestCamSwitchNum(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	if err := c.CamSwitchNum("42", 1, 0); err != nil {
		t.Fatal(err)
	}
	call := mock.calls[0]
	if call.cmd != BroadcastCamSwitchNum || call.var1 != 42 {
		t.Errorf("CamSwitchNum call = %+v", call)
	}
}

func TestCamSwitchNumLeadingZero(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.CamSwitchNum("01", 1, 0)
	call := mock.calls[0]
	// padCarNum("01") should encode leading zeros
	if call.var1 == 1 {
		t.Error("CamSwitchNum('01') should encode leading zero, got plain 1")
	}
}

func TestCamSetState(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.CamSetState(CameraStateUIHidden)
	call := mock.calls[0]
	if call.cmd != BroadcastCamSetState || call.var1 != int32(CameraStateUIHidden) {
		t.Errorf("CamSetState call = %+v", call)
	}
}

func TestReplaySetPlaySpeed(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySetPlaySpeed(2, true)
	call := mock.calls[0]
	if call.cmd != BroadcastReplaySetPlaySpeed || call.var1 != 2 || call.var2 != 1 {
		t.Errorf("ReplaySetPlaySpeed call = %+v", call)
	}
}

func TestReplaySetPlaySpeedNoSlowMo(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySetPlaySpeed(1, false)
	call := mock.calls[0]
	if call.var2 != 0 {
		t.Errorf("slowMotion=false should send 0, got %d", call.var2)
	}
}

func TestReplaySetPlayPosition(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySetPlayPosition(ReplayPosModeEnd, 1000)
	call := mock.calls[0]
	if call.cmd != BroadcastReplaySetPlayPosition || call.var1 != int32(ReplayPosModeEnd) || call.var2 != 1000 {
		t.Errorf("ReplaySetPlayPosition call = %+v", call)
	}
}

func TestReplaySearch(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySearch(ReplaySearchModeNextIncident)
	call := mock.calls[0]
	if call.cmd != BroadcastReplaySearch || call.var1 != int32(ReplaySearchModeNextIncident) {
		t.Errorf("ReplaySearch call = %+v", call)
	}
}

func TestSendPitCommand(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.SendPitCommand(PitCommandFuel, 50)
	call := mock.calls[0]
	if call.cmd != BroadcastPitCommand || call.var1 != int32(PitCommandFuel) || call.var2 != 50 {
		t.Errorf("SendPitCommand call = %+v", call)
	}
}

func TestChatBegin(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ChatBegin()
	call := mock.calls[0]
	if call.cmd != BroadcastChatCommand || call.var1 != int32(ChatCommandModeBeginChat) {
		t.Errorf("ChatBegin call = %+v", call)
	}
}

func TestChatMacro(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ChatMacro(5)
	call := mock.calls[0]
	if call.cmd != BroadcastChatCommand || call.var1 != int32(ChatCommandModeMacro) || call.var2 != 5 {
		t.Errorf("ChatMacro call = %+v", call)
	}
}

func TestChatReply(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ChatReply()
	call := mock.calls[0]
	if call.cmd != BroadcastChatCommand || call.var1 != int32(ChatCommandModeReply) {
		t.Errorf("ChatReply call = %+v", call)
	}
}

func TestChatCancel(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ChatCancel()
	call := mock.calls[0]
	if call.cmd != BroadcastChatCommand || call.var1 != int32(ChatCommandModeCancel) {
		t.Errorf("ChatCancel call = %+v", call)
	}
}

func TestTelemetryCommandStart(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.TelemetryCommand(TelemetryCommandStart)
	call := mock.calls[0]
	if call.cmd != BroadcastTelemetryCommand || call.var1 != int32(TelemetryCommandStart) {
		t.Errorf("TelemetryCommand call = %+v", call)
	}
}

func TestReloadAllTextures(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReloadAllTextures()
	call := mock.calls[0]
	if call.cmd != BroadcastReloadTextures || call.var1 != int32(ReloadTexturesModeAll) {
		t.Errorf("ReloadAllTextures call = %+v", call)
	}
}

func TestReloadTexture(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReloadTexture(7)
	call := mock.calls[0]
	if call.cmd != BroadcastReloadTextures || call.var1 != int32(ReloadTexturesModeCarIdx) || call.var2 != 7 {
		t.Errorf("ReloadTexture call = %+v", call)
	}
}

func TestVideoCapture(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.VideoCapture(VideoCaptureModeScreenshot)
	call := mock.calls[0]
	if call.cmd != BroadcastVideoCapture || call.var1 != int32(VideoCaptureModeScreenshot) {
		t.Errorf("VideoCapture call = %+v", call)
	}
}

func TestFFBCommand(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.FFBCommand(12.5)
	call := mock.calls[0]
	if call.cmd != BroadcastFFBCommand || call.var1 != int32(FFBCommandMaxForce) {
		t.Errorf("FFBCommand cmd/var1 = %+v", call)
	}
	// var2 should be IEEE 754 bit-cast of 12.5
	expectedBits := int32(math.Float32bits(12.5))
	if call.var2 != expectedBits {
		t.Errorf("FFBCommand var2 = %d, want %d (float32bits of 12.5)", call.var2, expectedBits)
	}
}

func TestReplaySearchSessionTime(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySearchSessionTime(2, 30000)
	call := mock.calls[0]
	if call.cmd != BroadcastReplaySearchSessionTime || call.var1 != 2 || call.var2 != 30000 {
		t.Errorf("ReplaySearchSessionTime call = %+v", call)
	}
}

func TestReplaySetState(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.ReplaySetState(ReplayStateModeEraseTape)
	call := mock.calls[0]
	if call.cmd != BroadcastReplaySetState || call.var1 != int32(ReplayStateModeEraseTape) {
		t.Errorf("ReplaySetState call = %+v", call)
	}
}

func TestBroadcastMsg(t *testing.T) {
	c, mock := newTestConnectionWithBroadcaster()
	c.BroadcastMsg(BroadcastCmd(99), 1, 2, 3)
	call := mock.calls[0]
	if call.cmd != 99 || call.var1 != 1 || call.var2 != 2 || call.var3 != 3 {
		t.Errorf("BroadcastMsg raw call = %+v", call)
	}
}
