package irsdk

import (
	"testing"

	"gopkg.in/yaml.v3"
)

const testSessionYAML = `
WeekendInfo:
  TrackName: spa
  TrackID: 313
  TrackDisplayName: Circuit de Spa-Francorchamps
  TrackDisplayShortName: Spa
  TrackConfigName: Grand Prix Pit
  TrackLength: 7.00 km
  TrackLengthOfficial: 7.00 km
  TrackType: road course
  TrackDirection: neutral
  TrackCity: Francorchamps
  TrackCountry: Belgium
  TrackAltitude: 415.37 m
  TrackLatitude: 50.437222 m
  TrackLongitude: 5.971389 m
  TrackNorthOffset: 4.3976 rad
  TrackNumTurns: 21
  TrackPitSpeedLimit: 60.00 kph
  TrackWeatherType: 0 Specified / Generated
  TrackSkies: Partly Cloudy
  TrackSurfaceTemp: 36.11 C
  TrackAirTemp: 25.56 C
  TrackAirPressure: 28.39 Hg
  TrackWindVel: 1.79 m/s
  TrackWindDir: 3.49 rad
  TrackRelativeHumidity: 55 %
  TrackFogLevel: 0 %
  TrackCleanup: 0
  TrackDynamicTrack: 1
  TrackVersion: 2024.04.09.01
  SeriesID: 123
  SeasonID: 456
  SessionID: 789
  SubSessionID: 101112
  LeagueID: 0
  Official: 1
  RaceWeek: 3
  EventType: Race
  Category: Road
  SimMode: full
  TeamRacing: 0
  MinDrivers: 1
  MaxDrivers: 1
  DCRuleSet: None
  QualifierMustStartRace: 0
  NumCarClasses: 1
  NumCarTypes: 1
  HeatRacing: 0
  BuildType: Release
  BuildTarget: Members
  BuildVersion: 2024.05.21.01
  WeekendOptions:
    NumStarters: 43
    StartingGrid: single file
    QualifyScoring: best lap
    CourseCautions: off
    StandingStart: 0
    ShortParadeLap: 0
    Restarts: single file
    WeatherType: 0 Specified / Generated
    WeatherTemp: 25.56 C
    WindDirection: S
    WindSpeed: 1.79 m/s
    Skies: Partly Cloudy
    RelativeHumidity: 55 %
    FogLevel: 0 %
    TimeOfDay: 2:00 pm
    NightMode: variable
    IsFixedSetup: 0
    IncidentLimit: unlimited
    FastRepairsLimit: unlimited
    GreenWhiteCheckeredLimit: 0
    HardcoreLevel: 1
    HasOpenRegistration: 0
    NumJokerLaps: 0
    CommercialMode: consumer
    Unofficial: 0
    EarthRotationSpeedupFactor: 1
    StrictLapsChecking: default
  TelemetryOptions:
    TelemetryDiskFile: ""
DriverInfo:
  DriverCarIdx: 0
  DriverUserID: 123456
  DriverIncidentCount: 2
  DriverCarEngCylinderCount: 6
  DriverCarFuelMaxLtr: 110.0
  DriverCarFuelKgPerLtr: 0.75
  DriverCarMaxFuelPct: 1.000
  DriverCarEstLapTime: 136.5
  DriverCarIdleRPM: 800.0
  DriverCarRedLine: 7500.0
  DriverCarSLFirstRPM: 6000.0
  DriverCarSLShiftRPM: 6800.0
  DriverCarSLLastRPM: 7200.0
  DriverCarSLBlinkRPM: 7400.0
  DriverCarGearNumForward: 6
  DriverCarGearNeutral: 1
  DriverCarGearReverse: 1
  DriverCarIsElectric: 0
  DriverCarVersion: 2024.05.01.01
  DriverPitTrkPct: 0.148
  DriverHeadPosX: -0.120
  DriverHeadPosY: 0.300
  DriverHeadPosZ: 0.500
  DriverSetupName: baseline.sto
  DriverSetupIsModified: 1
  DriverSetupLoadTypeName: user
  DriverSetupPassedTech: 1
  PaceCarIdx: -1
  DriverTires:
  - TireIndex: 0
    TireCompoundType: Dry
  Drivers:
  - CarIdx: 0
    UserName: John Racer
    AbbrevName: Racer, J
    Initials: JR
    UserID: 123456
    TeamID: 0
    TeamName: John Racer
    CarNumber: "42"
    CarNumberRaw: 42
    CarPath: gt3_merc
    CarClassID: 1
    CarID: 132
    CarIsPaceCar: 0
    CarIsAI: 0
    CarIsElectric: 0
    CarScreenName: Mercedes-AMG GT3
    CarScreenNameShort: AMG GT3
    CarClassShortName: GT3
    CarClassRelSpeed: 100
    CarClassLicenseLevel: 0
    CarClassMaxFuelPct: "1.000 %"
    CarClassWeightPenalty: "0.000 kg"
    CarClassPowerAdjust: "0.000 %"
    CarClassDryTireSetLimit: "0 /0"
    CarClassColor: 16777215
    CarClassEstLapTime: 136.5
    IRating: 2500
    LicLevel: 20
    LicSubLevel: 499
    LicString: A 4.99
    LicColor: 0
    IsSpectator: 0
    CarDesignStr: "1,ffffff,111111,111111"
    HelmetDesignStr: "1,ffffff,111111,111111"
    SuitDesignStr: "1,ffffff,111111,111111"
    CarNumberDesignStr: "0,0,ffffff,777777,000000"
    BodyType: 0
    FaceType: 0
    HelmetType: 0
    CarSponsor_1: 0
    CarSponsor_2: 0
    ClubName: DE-AT-CH
    ClubID: 42
    DivisionID: 1
    DivisionName: Division 1
    CurDriverIncidentCount: 2
    TeamIncidentCount: 2
  - CarIdx: 1
    UserName: Jane Speed
    AbbrevName: Speed, J
    Initials: JS
    UserID: 654321
    TeamID: 0
    TeamName: Jane Speed
    CarNumber: "7"
    CarNumberRaw: 7
    CarPath: gt3_merc
    CarClassID: 1
    CarID: 132
    CarIsPaceCar: 0
    CarIsAI: 0
    CarIsElectric: 0
    CarScreenName: Mercedes-AMG GT3
    CarScreenNameShort: AMG GT3
    CarClassShortName: GT3
    CarClassRelSpeed: 100
    CarClassLicenseLevel: 0
    CarClassMaxFuelPct: "1.000 %"
    CarClassWeightPenalty: "0.000 kg"
    CarClassPowerAdjust: "0.000 %"
    CarClassDryTireSetLimit: "0 /0"
    CarClassColor: 16777215
    CarClassEstLapTime: 136.5
    IRating: 3100
    LicLevel: 20
    LicSubLevel: 499
    LicString: A 4.99
    LicColor: 0
    IsSpectator: 0
    CarDesignStr: "1,ffffff,111111,111111"
    HelmetDesignStr: "1,ffffff,111111,111111"
    SuitDesignStr: "1,ffffff,111111,111111"
    CarNumberDesignStr: "0,0,ffffff,777777,000000"
    BodyType: 0
    FaceType: 0
    HelmetType: 0
    CarSponsor_1: 0
    CarSponsor_2: 0
    ClubName: DE-AT-CH
    ClubID: 42
    DivisionID: 1
    DivisionName: Division 1
    CurDriverIncidentCount: 0
    TeamIncidentCount: 0
SessionInfo:
  Sessions:
  - SessionNum: 0
    SessionLaps: unlimited
    SessionTime: 600.0000 sec
    SessionNumLapsToAvg: 0
    SessionType: Practice
    SessionTrackRubberState: moderate usage
    SessionName: PRACTICE
    SessionSubType: ""
    SessionSkipped: 0
    SessionRunGroupsUsed: 0
    SessionEnforceTireCompoundChange: 0
    ResultsAverageLapTime: -1.0
    ResultsNumCautionFlags: 0
    ResultsNumCautionLaps: 0
    ResultsNumLeadChanges: 0
    ResultsLapsComplete: 0
    ResultsOfficial: 0
  - SessionNum: 1
    SessionLaps: unlimited
    SessionTime: 480.0000 sec
    SessionNumLapsToAvg: 5
    SessionType: Qualifying
    SessionTrackRubberState: moderate usage
    SessionName: QUALIFY
    SessionSubType: ""
    SessionSkipped: 0
    SessionRunGroupsUsed: 0
    SessionEnforceTireCompoundChange: 0
    ResultsAverageLapTime: -1.0
    ResultsNumCautionFlags: 0
    ResultsNumCautionLaps: 0
    ResultsNumLeadChanges: 0
    ResultsLapsComplete: 0
    ResultsOfficial: 0
  - SessionNum: 2
    SessionLaps: "30"
    SessionTime: 86400.0000 sec
    SessionNumLapsToAvg: 5
    SessionType: Race
    SessionTrackRubberState: moderate usage
    SessionName: RACE
    SessionSubType: ""
    SessionSkipped: 0
    SessionRunGroupsUsed: 0
    SessionEnforceTireCompoundChange: 0
    ResultsAverageLapTime: -1.0
    ResultsNumCautionFlags: 0
    ResultsNumCautionLaps: 0
    ResultsNumLeadChanges: 0
    ResultsLapsComplete: 0
    ResultsOfficial: 0
CameraInfo:
  Groups:
  - GroupNum: 1
    GroupName: Nose
    Cameras:
    - CameraNum: 1
      CameraName: CamNose
  - GroupNum: 2
    GroupName: Chase
    Cameras:
    - CameraNum: 1
      CameraName: CamChase
RadioInfo:
  SelectedRadioNum: 0
  Radios:
  - RadioNum: 0
    HopCount: 2
    NumFrequencies: 7
    TunedToFrequencyNum: 0
    ScanningIsOn: 1
    Frequencies:
    - FrequencyNum: 0
      FrequencyName: "@ALLTEAMS"
      Priority: 12
      CarIdx: -1
      EntryIdx: -1
      ClubID: 0
      CanScan: 1
      CanSquawk: 1
      Muted: 0
      IsMutable: 1
      IsDeletable: 0
SplitTimeInfo:
  Sectors:
  - SectorNum: 0
    SectorStartPct: 0.0
  - SectorNum: 1
    SectorStartPct: 0.3333
  - SectorNum: 2
    SectorStartPct: 0.6667
QualifyResultsInfo:
  Results:
  - Position: 1
    ClassPosition: 1
    CarIdx: 1
    FastestLap: 3
    FastestTime: 135.2
  - Position: 2
    ClassPosition: 2
    CarIdx: 0
    FastestLap: 4
    FastestTime: 136.1
CarSetup:
  UpdateCount: 3
  TiresAero:
    AeroBalanceCalc:
      FrontDownforce: "33.3%"
      FrontRhAtSpeed: +0.0 mm
      RearRhAtSpeed: +0.0 mm
      WingSetting: "5 degrees"
  Chassis:
    Front:
      ArbBlades: "3 pointed down"
      ArbOuterDiameter: 29.0 mm
      BrakePads: Medium
      CrossWeight: "50.0%"
      FrontMasterCyl: 0.875 in
      RearMasterCyl: 0.875 in
      ToeIn: +0.0 mm
    LeftFront:
      Camber: -3.3 deg
      Caster: +6.3 deg
      CornerWeight: 341.0 kg
      RideHeight: 55.0 mm
      SpringPerchOffset: 20.0 mm
      SpringRate: 100 N/mm
      SpringSelected: 0
      CompDamping: "+7 clicks"
      RbdDamping: "+3 clicks"
    LeftRear:
      Camber: -1.8 deg
      CornerWeight: 302.0 kg
      RideHeight: 70.0 mm
      SpringPerchOffset: 25.0 mm
      SpringRate: 90 N/mm
      SpringSelected: 0
      ToeIn: +1.5 mm
      CompDamping: "+8 clicks"
      RbdDamping: "+4 clicks"
    RightFront:
      Camber: -3.3 deg
      Caster: +6.3 deg
      CornerWeight: 341.0 kg
      RideHeight: 55.0 mm
      SpringPerchOffset: 20.0 mm
      SpringRate: 100 N/mm
      SpringSelected: 0
      CompDamping: "+7 clicks"
      RbdDamping: "+3 clicks"
    RightRear:
      Camber: -1.8 deg
      CornerWeight: 302.0 kg
      RideHeight: 70.0 mm
      SpringPerchOffset: 25.0 mm
      SpringRate: 90 N/mm
      SpringSelected: 0
      ToeIn: +1.5 mm
      CompDamping: "+8 clicks"
      RbdDamping: "+4 clicks"
    Rear:
      FuelLevel: 50.0 L
      ArbBlades: "2 pointed down"
      ArbOuterDiameter: 29.0 mm
      DiffPreload: "20.0 Nm"
      FrictionFaces: 4
      WingSetting: "5 degrees"
      SixthGear: "0.85"
    InCarDials:
      BrakePressureBias: "57.0%"
      AbsSetting: "+6"
      TractionControlSetting: "+5"
      ThrottleShapeSetting: "0.0"
`

func TestParseSessionInfo(t *testing.T) {
	var si SessionInfo
	err := yaml.Unmarshal([]byte(testSessionYAML), &si)
	if err != nil {
		t.Fatalf("failed to parse session YAML: %v", err)
	}

	// --- WeekendInfo ---
	t.Run("WeekendInfo", func(t *testing.T) {
		wi := si.WeekendInfo
		if wi.TrackName != "spa" {
			t.Errorf("TrackName = %q, want %q", wi.TrackName, "spa")
		}
		if wi.TrackID != 313 {
			t.Errorf("TrackID = %d, want %d", wi.TrackID, 313)
		}
		if wi.TrackDisplayName != "Circuit de Spa-Francorchamps" {
			t.Errorf("TrackDisplayName = %q, want %q", wi.TrackDisplayName, "Circuit de Spa-Francorchamps")
		}
		if wi.TrackCity != "Francorchamps" {
			t.Errorf("TrackCity = %q, want %q", wi.TrackCity, "Francorchamps")
		}
		if wi.TrackCountry != "Belgium" {
			t.Errorf("TrackCountry = %q, want %q", wi.TrackCountry, "Belgium")
		}
		if wi.TrackNumTurns != 21 {
			t.Errorf("TrackNumTurns = %d, want %d", wi.TrackNumTurns, 21)
		}
		if wi.SeriesID != 123 {
			t.Errorf("SeriesID = %d, want %d", wi.SeriesID, 123)
		}
		if wi.SessionID != 789 {
			t.Errorf("SessionID = %d, want %d", wi.SessionID, 789)
		}
		if wi.SubSessionID != 101112 {
			t.Errorf("SubSessionID = %d, want %d", wi.SubSessionID, 101112)
		}
		if wi.EventType != "Race" {
			t.Errorf("EventType = %q, want %q", wi.EventType, "Race")
		}
		if wi.Official != 1 {
			t.Errorf("Official = %d, want %d", wi.Official, 1)
		}
		if wi.WeekendOptions.NumStarters != 43 {
			t.Errorf("WeekendOptions.NumStarters = %d, want %d", wi.WeekendOptions.NumStarters, 43)
		}
		if wi.WeekendOptions.IsFixedSetup != 0 {
			t.Errorf("WeekendOptions.IsFixedSetup = %d, want %d", wi.WeekendOptions.IsFixedSetup, 0)
		}
		if wi.TelemetryOptions.TelemetryDiskFile != "" {
			t.Errorf("TelemetryOptions.TelemetryDiskFile = %q, want %q", wi.TelemetryOptions.TelemetryDiskFile, "")
		}
	})

	// --- DriverInfo ---
	t.Run("DriverInfo", func(t *testing.T) {
		di := si.DriverInfo
		if di.DriverCarIdx != 0 {
			t.Errorf("DriverCarIdx = %d, want %d", di.DriverCarIdx, 0)
		}
		if di.DriverUserID != 123456 {
			t.Errorf("DriverUserID = %d, want %d", di.DriverUserID, 123456)
		}
		if di.DriverCarFuelMaxLtr != 110.0 {
			t.Errorf("DriverCarFuelMaxLtr = %f, want %f", di.DriverCarFuelMaxLtr, 110.0)
		}
		if di.DriverCarRedLine != 7500.0 {
			t.Errorf("DriverCarRedLine = %f, want %f", di.DriverCarRedLine, 7500.0)
		}
		if di.DriverCarGearNumForward != 6 {
			t.Errorf("DriverCarGearNumForward = %d, want %d", di.DriverCarGearNumForward, 6)
		}
		if len(di.DriverTires) != 1 {
			t.Fatalf("len(DriverTires) = %d, want 1", len(di.DriverTires))
		}
		if di.DriverTires[0].TireCompoundType != "Dry" {
			t.Errorf("DriverTires[0].TireCompoundType = %q, want %q", di.DriverTires[0].TireCompoundType, "Dry")
		}

		// Driver count
		if len(di.Drivers) != 2 {
			t.Fatalf("len(Drivers) = %d, want 2", len(di.Drivers))
		}

		// First driver
		d0 := di.Drivers[0]
		if d0.UserName != "John Racer" {
			t.Errorf("Drivers[0].UserName = %q, want %q", d0.UserName, "John Racer")
		}
		if d0.IRating != 2500 {
			t.Errorf("Drivers[0].IRating = %d, want %d", d0.IRating, 2500)
		}
		if d0.CarScreenName != "Mercedes-AMG GT3" {
			t.Errorf("Drivers[0].CarScreenName = %q, want %q", d0.CarScreenName, "Mercedes-AMG GT3")
		}
		if d0.CarIdx != 0 {
			t.Errorf("Drivers[0].CarIdx = %d, want %d", d0.CarIdx, 0)
		}
		if d0.CarNumber != "42" {
			t.Errorf("Drivers[0].CarNumber = %q, want %q", d0.CarNumber, "42")
		}
		if d0.UserID != 123456 {
			t.Errorf("Drivers[0].UserID = %d, want %d", d0.UserID, 123456)
		}
		if d0.ClubName != "DE-AT-CH" {
			t.Errorf("Drivers[0].ClubName = %q, want %q", d0.ClubName, "DE-AT-CH")
		}

		// Second driver
		d1 := di.Drivers[1]
		if d1.UserName != "Jane Speed" {
			t.Errorf("Drivers[1].UserName = %q, want %q", d1.UserName, "Jane Speed")
		}
		if d1.IRating != 3100 {
			t.Errorf("Drivers[1].IRating = %d, want %d", d1.IRating, 3100)
		}
	})

	// --- SessionInfo.Sessions ---
	t.Run("Sessions", func(t *testing.T) {
		sessions := si.Sessions.Sessions
		if len(sessions) != 3 {
			t.Fatalf("len(Sessions) = %d, want 3", len(sessions))
		}

		if sessions[0].SessionType != "Practice" {
			t.Errorf("Sessions[0].SessionType = %q, want %q", sessions[0].SessionType, "Practice")
		}
		if sessions[0].SessionName != "PRACTICE" {
			t.Errorf("Sessions[0].SessionName = %q, want %q", sessions[0].SessionName, "PRACTICE")
		}
		if sessions[0].SessionNum != 0 {
			t.Errorf("Sessions[0].SessionNum = %d, want %d", sessions[0].SessionNum, 0)
		}

		if sessions[1].SessionType != "Qualifying" {
			t.Errorf("Sessions[1].SessionType = %q, want %q", sessions[1].SessionType, "Qualifying")
		}
		if sessions[1].SessionName != "QUALIFY" {
			t.Errorf("Sessions[1].SessionName = %q, want %q", sessions[1].SessionName, "QUALIFY")
		}

		if sessions[2].SessionType != "Race" {
			t.Errorf("Sessions[2].SessionType = %q, want %q", sessions[2].SessionType, "Race")
		}
		if sessions[2].SessionName != "RACE" {
			t.Errorf("Sessions[2].SessionName = %q, want %q", sessions[2].SessionName, "RACE")
		}
		if sessions[2].SessionLaps != "30" {
			t.Errorf("Sessions[2].SessionLaps = %q, want %q", sessions[2].SessionLaps, "30")
		}
	})

	// --- CarSetup ---
	t.Run("CarSetup", func(t *testing.T) {
		cs := si.CarSetup
		if cs.UpdateCount != 3 {
			t.Errorf("CarSetup.UpdateCount = %d, want %d", cs.UpdateCount, 3)
		}
		if cs.TiresAero.AeroBalanceCalc.FrontDownforce != "33.3%" {
			t.Errorf("AeroBalanceCalc.FrontDownforce = %q, want %q", cs.TiresAero.AeroBalanceCalc.FrontDownforce, "33.3%")
		}
		if cs.Chassis.Front.BrakePads != "Medium" {
			t.Errorf("Chassis.Front.BrakePads = %q, want %q", cs.Chassis.Front.BrakePads, "Medium")
		}
		if cs.Chassis.LeftFront.Camber != "-3.3 deg" {
			t.Errorf("Chassis.LeftFront.Camber = %q, want %q", cs.Chassis.LeftFront.Camber, "-3.3 deg")
		}
		if cs.Chassis.Rear.FrictionFaces != 4 {
			t.Errorf("Chassis.Rear.FrictionFaces = %d, want %d", cs.Chassis.Rear.FrictionFaces, 4)
		}
		if cs.Chassis.InCarDials.AbsSetting != "+6" {
			t.Errorf("Chassis.InCarDials.AbsSetting = %q, want %q", cs.Chassis.InCarDials.AbsSetting, "+6")
		}
	})

	// --- CameraInfo ---
	t.Run("CameraInfo", func(t *testing.T) {
		ci := si.CameraInfo
		if len(ci.Groups) != 2 {
			t.Fatalf("len(CameraInfo.Groups) = %d, want 2", len(ci.Groups))
		}
		if ci.Groups[0].GroupName != "Nose" {
			t.Errorf("Groups[0].GroupName = %q, want %q", ci.Groups[0].GroupName, "Nose")
		}
	})

	// --- SplitTimeInfo ---
	t.Run("SplitTimeInfo", func(t *testing.T) {
		sti := si.SplitTimeInfo
		if len(sti.Sectors) != 3 {
			t.Fatalf("len(SplitTimeInfo.Sectors) = %d, want 3", len(sti.Sectors))
		}
		if sti.Sectors[1].SectorNum != 1 {
			t.Errorf("Sectors[1].SectorNum = %d, want %d", sti.Sectors[1].SectorNum, 1)
		}
	})

	// --- QualifyResultsInfo ---
	t.Run("QualifyResultsInfo", func(t *testing.T) {
		qr := si.QualifyResultsInfo
		if len(qr.Results) != 2 {
			t.Fatalf("len(QualifyResultsInfo.Results) = %d, want 2", len(qr.Results))
		}
		if qr.Results[0].FastestTime != 135.2 {
			t.Errorf("Results[0].FastestTime = %f, want %f", qr.Results[0].FastestTime, 135.2)
		}
	})

	// --- RadioInfo ---
	t.Run("RadioInfo", func(t *testing.T) {
		ri := si.RadioInfo
		if len(ri.Radios) != 1 {
			t.Fatalf("len(RadioInfo.Radios) = %d, want 1", len(ri.Radios))
		}
		if ri.Radios[0].NumFrequencies != 7 {
			t.Errorf("Radios[0].NumFrequencies = %d, want %d", ri.Radios[0].NumFrequencies, 7)
		}
		if len(ri.Radios[0].Frequencies) != 1 {
			t.Fatalf("len(Frequencies) = %d, want 1", len(ri.Radios[0].Frequencies))
		}
		if ri.Radios[0].Frequencies[0].FrequencyName != "@ALLTEAMS" {
			t.Errorf("Frequencies[0].FrequencyName = %q, want %q", ri.Radios[0].Frequencies[0].FrequencyName, "@ALLTEAMS")
		}
	})
}
