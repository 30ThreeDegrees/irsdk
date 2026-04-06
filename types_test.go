package irsdk

import "testing"

func TestVarTypeString(t *testing.T) {
	tests := []struct {
		v    VarType
		want string
	}{
		{VarTypeChar, "char"},
		{VarTypeBool, "bool"},
		{VarTypeInt, "int"},
		{VarTypeBitField, "bitfield"},
		{VarTypeFloat, "float"},
		{VarTypeDouble, "double"},
		{VarType(99), "VarType(99)"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("VarType(%d).String() = %q, want %q", int(tt.v), got, tt.want)
		}
	}
}

func TestVarTypeByteSize(t *testing.T) {
	tests := []struct {
		v    VarType
		want int32
	}{
		{VarTypeChar, 1},
		{VarTypeBool, 1},
		{VarTypeInt, 4},
		{VarTypeBitField, 4},
		{VarTypeFloat, 4},
		{VarTypeDouble, 8},
		{VarType(99), 0},
	}
	for _, tt := range tests {
		if got := tt.v.byteSize(); got != tt.want {
			t.Errorf("VarType(%d).byteSize() = %d, want %d", int(tt.v), got, tt.want)
		}
	}
}

func TestSessionStateString(t *testing.T) {
	tests := []struct {
		s    SessionState
		want string
	}{
		{SessionStateInvalid, "Invalid"},
		{SessionStateGetInCar, "GetInCar"},
		{SessionStateRacing, "Racing"},
		{SessionStateCoolDown, "CoolDown"},
		{SessionState(99), "SessionState(99)"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("SessionState(%d).String() = %q, want %q", int(tt.s), got, tt.want)
		}
	}
}

func TestTrackLocationString(t *testing.T) {
	tests := []struct {
		v    TrackLocation
		want string
	}{
		{TrackLocationNotInWorld, "NotInWorld"},
		{TrackLocationOffTrack, "OffTrack"},
		{TrackLocationOnTrack, "OnTrack"},
		{TrackLocation(99), "TrackLocation(99)"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("TrackLocation(%d).String() = %q, want %q", int(tt.v), got, tt.want)
		}
	}
}

func TestTrackWetnessString(t *testing.T) {
	tests := []struct {
		v    TrackWetness
		want string
	}{
		{TrackWetnessUnknown, "Unknown"},
		{TrackWetnessDry, "Dry"},
		{TrackWetnessExtremeWet, "ExtremeWet"},
		{TrackWetness(99), "TrackWetness(99)"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("TrackWetness(%d).String() = %q, want %q", int(tt.v), got, tt.want)
		}
	}
}

func TestFlagConstants(t *testing.T) {
	// Verify flag values match iRacing SDK spec
	if FlagCheckered != 0x0001 {
		t.Errorf("FlagCheckered = 0x%X, want 0x0001", int64(FlagCheckered))
	}
	if FlagBlack != 0x010000 {
		t.Errorf("FlagBlack = 0x%X, want 0x010000", int64(FlagBlack))
	}
	if FlagStartGo != 0x80000000 {
		t.Errorf("FlagStartGo = 0x%X, want 0x80000000", int64(FlagStartGo))
	}
}

func TestTrackSurfaceRange(t *testing.T) {
	// TrackSurfaceNotInWorld = -1, TrackSurfaceAstroturf = 27
	if TrackSurfaceNotInWorld != -1 {
		t.Errorf("TrackSurfaceNotInWorld = %d, want -1", int(TrackSurfaceNotInWorld))
	}
	if TrackSurfaceAstroturf != 27 {
		t.Errorf("TrackSurfaceAstroturf = %d, want 27", int(TrackSurfaceAstroturf))
	}
}

func TestBroadcastCmdConstants(t *testing.T) {
	// Verify the enum ordering matches iRacing SDK
	if BroadcastCamSwitchPos != 0 {
		t.Errorf("BroadcastCamSwitchPos = %d, want 0", int(BroadcastCamSwitchPos))
	}
	if BroadcastVideoCapture != 13 {
		t.Errorf("BroadcastVideoCapture = %d, want 13", int(BroadcastVideoCapture))
	}
}

func TestPitCommandConstants(t *testing.T) {
	if PitCommandClear != 0 {
		t.Errorf("PitCommandClear = %d, want 0", int(PitCommandClear))
	}
	if PitCommandClearFuel != 11 {
		t.Errorf("PitCommandClearFuel = %d, want 11", int(PitCommandClearFuel))
	}
}
