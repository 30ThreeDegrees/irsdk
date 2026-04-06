package irsdk

import "fmt"

const (
	memMapFileSize = 1164 * 1024
	memMapFileName = "Local\\IRSDKMemMapFileName"
	maxBufs        = 3
	maxString      = 32
	maxDesc        = 64
)

// VarType identifies the C type of a telemetry variable in shared memory.
type VarType int32

const (
	VarTypeChar     VarType = iota // 1 byte
	VarTypeBool                    // 1 byte
	VarTypeInt                     // 4 bytes
	VarTypeBitField                // 4 bytes
	VarTypeFloat                   // 4 bytes
	VarTypeDouble                  // 8 bytes
)

func (v VarType) String() string {
	switch v {
	case VarTypeChar:
		return "char"
	case VarTypeBool:
		return "bool"
	case VarTypeInt:
		return "int"
	case VarTypeBitField:
		return "bitfield"
	case VarTypeFloat:
		return "float"
	case VarTypeDouble:
		return "double"
	default:
		return fmt.Sprintf("VarType(%d)", int(v))
	}
}

func (v VarType) byteSize() int32 {
	switch v {
	case VarTypeChar, VarTypeBool:
		return 1
	case VarTypeInt, VarTypeBitField, VarTypeFloat:
		return 4
	case VarTypeDouble:
		return 8
	default:
		return 0
	}
}

// irValue constrains numeric types extracted from shared memory.
type irValue interface {
	int32 | float32 | float64 | bool
}

// Header is the main shared memory header at offset 0.
type Header struct {
	Version           int32
	Status            int32
	TickRate          int32
	SessionInfoUpdate int32
	SessionInfoLen    int32
	SessionInfoOffset int32
	NumVars           int32
	VarOffsetHeader   int32
	NumBuf            int32
	BufLen            int32
	Pad               [2]int32
	VarBufs           [maxBufs]VarBuffer
}

// VarHeader describes a single telemetry variable in shared memory.
type VarHeader struct {
	Type        VarType
	Offset      int32
	Count       int32
	CountAsTime bool
	Pad         [3]byte
	Name        [maxString]byte
	Desc        [maxDesc]byte
	Unit        [maxString]byte
}

// VarBuffer is a triple-buffered data region in shared memory.
type VarBuffer struct {
	TickCount int32
	BufOffset int32
	Pad       [2]int32
}

// MMap is the raw shared memory byte slice.
type MMap []byte

// SessionState indicates the current session phase.
type SessionState int32

const (
	SessionStateInvalid    SessionState = iota
	SessionStateGetInCar
	SessionStateWarmup
	SessionStateParadeLaps
	SessionStateRacing
	SessionStateCheckered
	SessionStateCoolDown
)

func (s SessionState) String() string {
	names := [...]string{"Invalid", "GetInCar", "Warmup", "ParadeLaps", "Racing", "Checkered", "CoolDown"}
	if int(s) >= 0 && int(s) < len(names) {
		return names[s]
	}
	return fmt.Sprintf("SessionState(%d)", int(s))
}

// TrackLocation indicates the car's general location on track.
type TrackLocation int32

const (
	TrackLocationNotInWorld      TrackLocation = iota - 1
	TrackLocationOffTrack
	TrackLocationInPitStall
	TrackLocationApproachingPits
	TrackLocationOnTrack
)

func (t TrackLocation) String() string {
	names := map[TrackLocation]string{
		TrackLocationNotInWorld:      "NotInWorld",
		TrackLocationOffTrack:        "OffTrack",
		TrackLocationInPitStall:      "InPitStall",
		TrackLocationApproachingPits: "ApproachingPits",
		TrackLocationOnTrack:         "OnTrack",
	}
	if s, ok := names[t]; ok {
		return s
	}
	return fmt.Sprintf("TrackLocation(%d)", int(t))
}

// TrackSurface identifies the surface type the car is on.
type TrackSurface int32

const (
	TrackSurfaceNotInWorld  TrackSurface = iota - 1
	TrackSurfaceUndefined
	TrackSurfaceAsphalt1
	TrackSurfaceAsphalt2
	TrackSurfaceAsphalt3
	TrackSurfaceAsphalt4
	TrackSurfaceConcrete1
	TrackSurfaceConcrete2
	TrackSurfaceRacingDirt1
	TrackSurfaceRacingDirt2
	TrackSurfacePaint1
	TrackSurfacePaint2
	TrackSurfaceRumble1
	TrackSurfaceRumble2
	TrackSurfaceRumble3
	TrackSurfaceRumble4
	TrackSurfaceGrass1
	TrackSurfaceGrass2
	TrackSurfaceGrass3
	TrackSurfaceGrass4
	TrackSurfaceDirt1
	TrackSurfaceDirt2
	TrackSurfaceDirt3
	TrackSurfaceDirt4
	TrackSurfaceSand
	TrackSurfaceGravel1
	TrackSurfaceGravel2
	TrackSurfaceGrasscrete
	TrackSurfaceAstroturf
)

// TrackWetness indicates the current track moisture level.
type TrackWetness int32

const (
	TrackWetnessUnknown        TrackWetness = iota
	TrackWetnessDry
	TrackWetnessMostlyDry
	TrackWetnessVeryLightlyWet
	TrackWetnessLightlyWet
	TrackWetnessModeratelyWet
	TrackWetnessVeryWet
	TrackWetnessExtremeWet
)

func (w TrackWetness) String() string {
	names := [...]string{"Unknown", "Dry", "MostlyDry", "VeryLightlyWet", "LightlyWet", "ModeratelyWet", "VeryWet", "ExtremeWet"}
	if int(w) >= 0 && int(w) < len(names) {
		return names[w]
	}
	return fmt.Sprintf("TrackWetness(%d)", int(w))
}

// Flags represents session flags as a bitfield.
type Flags int64

const (
	FlagCheckered     Flags = 1 << iota
	FlagWhite
	FlagGreen
	FlagYellow
	FlagRed
	FlagBlue
	FlagDebris
	FlagCrossed
	FlagYellowWaving
	FlagOneLapToGreen
	FlagGreenHeld
	FlagTenToGo
	FlagFiveToGo
	FlagRandomWaving
	FlagCaution
	FlagCautionWaving

	FlagBlack      Flags = 0x010000
	FlagDisqualify Flags = 0x020000
	FlagServicible Flags = 0x040000
	FlagFurled     Flags = 0x080000
	FlagRepair     Flags = 0x100000

	FlagStartHidden Flags = 0x10000000
	FlagStartReady  Flags = 0x20000000
	FlagStartSet    Flags = 0x40000000
	FlagStartGo     Flags = 0x80000000
)

type CameraState uint32

const (
	CameraStateIsSessionScreen       CameraState = 0x0001
	CameraStateIsScenicActive        CameraState = 0x0002
	CameraStateCamToolActive         CameraState = 0x0004
	CameraStateUIHidden              CameraState = 0x0008
	CameraStateUseAutoShotSelection  CameraState = 0x0010
	CameraStateUseTemporaryEdits     CameraState = 0x0020
	CameraStateUseKeyAcceleration    CameraState = 0x0040
	CameraStateUseKey10xAcceleration CameraState = 0x0080
	CameraStateUseMouseAimMode       CameraState = 0x0100
)

type EngineWarnings uint32

const (
	EngineWarningWaterTemp       EngineWarnings = 0x01
	EngineWarningFuelPressure    EngineWarnings = 0x02
	EngineWarningOilPressure     EngineWarnings = 0x04
	EngineWarningEngineStalled   EngineWarnings = 0x08
	EngineWarningPitSpeedLimiter EngineWarnings = 0x10
	EngineWarningRevLimiter      EngineWarnings = 0x20
)

type PitSvFlags uint32

const (
	PitSvFlagLFTireChange PitSvFlags = 0x01
	PitSvFlagRFTireChange PitSvFlags = 0x02
	PitSvFlagLRTireChange PitSvFlags = 0x04
	PitSvFlagRRTireChange PitSvFlags = 0x08
	PitSvFlagFuelFill     PitSvFlags = 0x10
	PitSvFlagWindshield   PitSvFlags = 0x20
	PitSvFlagFastRepair   PitSvFlags = 0x40
)

type BroadcastCmd int32

const (
	BroadcastCamSwitchPos            BroadcastCmd = iota
	BroadcastCamSwitchNum
	BroadcastCamSetState
	BroadcastReplaySetPlaySpeed
	BroadcastReplaySetPlayPosition
	BroadcastReplaySearch
	BroadcastReplaySetState
	BroadcastReloadTextures
	BroadcastChatCommand
	BroadcastPitCommand
	BroadcastTelemetryCommand
	BroadcastFFBCommand
	BroadcastReplaySearchSessionTime
	BroadcastVideoCapture
)

type PitCommand uint32

const (
	PitCommandClear      PitCommand = iota
	PitCommandWS
	PitCommandFuel
	PitCommandLF
	PitCommandRF
	PitCommandLR
	PitCommandRR
	PitCommandClearTires
	PitCommandFR
	PitCommandClearWS
	PitCommandClearFR
	PitCommandClearFuel
)

type TelemetryCommand uint32

const (
	TelemetryCommandStop TelemetryCommand = iota
	TelemetryCommandStart
	TelemetryCommandRestart
)

type ChatCommandMode uint32

const (
	ChatCommandModeMacro     ChatCommandMode = iota
	ChatCommandModeBeginChat
	ChatCommandModeReply
	ChatCommandModeCancel
)

type ReplayPosMode uint32

const (
	ReplayPosModeBegin ReplayPosMode = iota
	ReplayPosModeCurrent
	ReplayPosModeEnd
)

type ReplaySearchMode uint32

const (
	ReplaySearchModeStart ReplaySearchMode = iota
	ReplaySearchModeEnd
	ReplaySearchModePrevSession
	ReplaySearchModeNextSession
	ReplaySearchModePrevLap
	ReplaySearchModeNextLap
	ReplaySearchModePrevFrame
	ReplaySearchModeNextFrame
	ReplaySearchModePrevIncident
	ReplaySearchModeNextIncident
)

type ReplayStateMode uint32

const (
	ReplayStateModeEraseTape ReplayStateMode = iota
)

type ReloadTexturesMode uint32

const (
	ReloadTexturesModeAll    ReloadTexturesMode = iota
	ReloadTexturesModeCarIdx
)

type VideoCaptureMode uint32

const (
	VideoCaptureModeScreenshot    VideoCaptureMode = iota
	VideoCaptureModeStartCapture
	VideoCaptureModeStopCapture
	VideoCaptureModeToggleCapture
	VideoCaptureModeShowTimer
	VideoCaptureModeHideTimer
)

type FFBCommand uint32

const (
	FFBCommandMaxForce FFBCommand = iota
)
