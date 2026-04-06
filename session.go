// Session YAML struct definitions for iRacing shared memory session info.
// Ported from github.com/leonb/irsdk-go/yaml with modifications:
//   - package changed from yaml to irsdk
//   - IrsdkYaml renamed to SessionInfo
//   - SessionInfo field/type collision resolved (SessionInfoSection / Sessions)
//   - json struct tags removed; yaml tags retained

//nolint:tagliatelle,lll //by design
package irsdk

type AeroBalanceCalc struct {
	FrontDownforce string `yaml:"FrontDownforce"`
	FrontRhAtSpeed string `yaml:"FrontRhAtSpeed"`
	RearRhAtSpeed  string `yaml:"RearRhAtSpeed"`
	WingSetting    string `yaml:"WingSetting"`
}

type CameraInfo struct {
	Groups []Groups `yaml:"Groups"`
}

type Cameras struct {
	CameraName string `yaml:"CameraName"`
	CameraNum  int    `yaml:"CameraNum"`
}

type CarSetup struct {
	Chassis     Chassis   `yaml:"Chassis"`
	TiresAero   TiresAero `yaml:"TiresAero"`
	UpdateCount int       `yaml:"UpdateCount"`
}

type Chassis struct {
	Front      Front      `yaml:"Front"`
	InCarDials InCarDials `yaml:"InCarDials"`
	LeftFront  LeftFront  `yaml:"LeftFront"`
	LeftRear   LeftRear   `yaml:"LeftRear"`
	Rear       Rear       `yaml:"Rear"`
	RightFront RightFront `yaml:"RightFront"`
	RightRear  RightRear  `yaml:"RightRear"`
}

type DriverInfo struct {
	DriverCarEngCylinderCount int           `yaml:"DriverCarEngCylinderCount"`
	DriverCarEstLapTime       float64       `yaml:"DriverCarEstLapTime"`
	DriverCarFuelKgPerLtr     float64       `yaml:"DriverCarFuelKgPerLtr"`
	DriverCarFuelMaxLtr       float64       `yaml:"DriverCarFuelMaxLtr"`
	DriverCarGearNeutral      int           `yaml:"DriverCarGearNeutral"`
	DriverCarGearNumForward   int           `yaml:"DriverCarGearNumForward"`
	DriverCarGearReverse      int           `yaml:"DriverCarGearReverse"`
	DriverCarIdleRPM          float64       `yaml:"DriverCarIdleRPM"`
	DriverCarIdx              int           `yaml:"DriverCarIdx"`
	DriverCarIsElectric       int           `yaml:"DriverCarIsElectric"`
	DriverCarMaxFuelPct       float64       `yaml:"DriverCarMaxFuelPct"`
	DriverCarRedLine          float64       `yaml:"DriverCarRedLine"`
	DriverCarSLBlinkRPM       float64       `yaml:"DriverCarSLBlinkRPM"`
	DriverCarSLFirstRPM       float64       `yaml:"DriverCarSLFirstRPM"`
	DriverCarSLLastRPM        float64       `yaml:"DriverCarSLLastRPM"`
	DriverCarSLShiftRPM       float64       `yaml:"DriverCarSLShiftRPM"`
	DriverCarVersion          string        `yaml:"DriverCarVersion"`
	DriverHeadPosX            float64       `yaml:"DriverHeadPosX"`
	DriverHeadPosY            float64       `yaml:"DriverHeadPosY"`
	DriverHeadPosZ            float64       `yaml:"DriverHeadPosZ"`
	DriverIncidentCount       int           `yaml:"DriverIncidentCount"`
	DriverPitTrkPct           float64       `yaml:"DriverPitTrkPct"`
	DriverSetupIsModified     int           `yaml:"DriverSetupIsModified"`
	DriverSetupLoadTypeName   string        `yaml:"DriverSetupLoadTypeName"`
	DriverSetupName           string        `yaml:"DriverSetupName"`
	DriverSetupPassedTech     int           `yaml:"DriverSetupPassedTech"`
	DriverTires               []DriverTires `yaml:"DriverTires"`
	DriverUserID              int           `yaml:"DriverUserID"`
	Drivers                   []Drivers     `yaml:"Drivers"`
	PaceCarIdx                int           `yaml:"PaceCarIdx"`
}

type DriverTires struct {
	TireIndex        int    `yaml:"TireIndex"`
	TireCompoundType string `yaml:"TireCompoundType"`
}

type Drivers struct {
	AbbrevName              string  `yaml:"AbbrevName"`
	BodyType                int     `yaml:"BodyType"`
	CarClassColor           int     `yaml:"CarClassColor"`
	CarClassDryTireSetLimit string  `yaml:"CarClassDryTireSetLimit"`
	CarClassEstLapTime      float64 `yaml:"CarClassEstLapTime"`
	CarClassID              int     `yaml:"CarClassID"`
	CarClassLicenseLevel    int     `yaml:"CarClassLicenseLevel"`
	CarClassMaxFuelPct      string  `yaml:"CarClassMaxFuelPct"`
	CarClassPowerAdjust     string  `yaml:"CarClassPowerAdjust"`
	CarClassRelSpeed        int     `yaml:"CarClassRelSpeed"`
	CarClassShortName       string  `yaml:"CarClassShortName"`
	CarClassWeightPenalty   string  `yaml:"CarClassWeightPenalty"`
	CarDesignStr            string  `yaml:"CarDesignStr"`
	CarID                   int     `yaml:"CarID"`
	CarIdx                  int     `yaml:"CarIdx"`
	CarIsAI                 int     `yaml:"CarIsAI"`
	CarIsElectric           int     `yaml:"CarIsElectric"`
	CarIsPaceCar            int     `yaml:"CarIsPaceCar"`
	CarNumber               string  `yaml:"CarNumber"`
	CarNumberDesignStr      string  `yaml:"CarNumberDesignStr"`
	CarNumberRaw            int     `yaml:"CarNumberRaw"`
	CarPath                 string  `yaml:"CarPath"`
	CarScreenName           string  `yaml:"CarScreenName"`
	CarScreenNameShort      string  `yaml:"CarScreenNameShort"`
	CarSponsor_1            int     `yaml:"CarSponsor_1"`
	CarSponsor_2            int     `yaml:"CarSponsor_2"`
	ClubID                  int     `yaml:"ClubID"`
	ClubName                string  `yaml:"ClubName"`
	CurDriverIncidentCount  int     `yaml:"CurDriverIncidentCount"`
	DivisionID              int     `yaml:"DivisionID"`
	DivisionName            string  `yaml:"DivisionName"`
	FaceType                int     `yaml:"FaceType"`
	HelmetDesignStr         string  `yaml:"HelmetDesignStr"`
	HelmetType              int     `yaml:"HelmetType"`
	Initials                string  `yaml:"Initials"`
	IRating                 int     `yaml:"IRating"`
	IsSpectator             int     `yaml:"IsSpectator"`
	LicColor                any     `yaml:"LicColor"`
	LicLevel                int     `yaml:"LicLevel"`
	LicString               string  `yaml:"LicString"`
	LicSubLevel             int     `yaml:"LicSubLevel"`
	SuitDesignStr           string  `yaml:"SuitDesignStr"`
	TeamID                  int     `yaml:"TeamID"`
	TeamIncidentCount       int     `yaml:"TeamIncidentCount"`
	TeamName                string  `yaml:"TeamName"`
	UserID                  int     `yaml:"UserID"`
	UserName                string  `yaml:"UserName"`
}

type Frequencies struct {
	CanScan       int    `yaml:"CanScan"`
	CanSquawk     int    `yaml:"CanSquawk"`
	CarIdx        int    `yaml:"CarIdx"`
	ClubID        int    `yaml:"ClubID"`
	EntryIdx      int    `yaml:"EntryIdx"`
	FrequencyName string `yaml:"FrequencyName"`
	FrequencyNum  int    `yaml:"FrequencyNum"`
	IsDeletable   int    `yaml:"IsDeletable"`
	IsMutable     int    `yaml:"IsMutable"`
	Muted         int    `yaml:"Muted"`
	Priority      int    `yaml:"Priority"`
}

type Front struct {
	ArbBlades        string `yaml:"ArbBlades"`
	ArbOuterDiameter string `yaml:"ArbOuterDiameter"`
	BrakePads        string `yaml:"BrakePads"`
	CrossWeight      string `yaml:"CrossWeight"`
	FrontMasterCyl   string `yaml:"FrontMasterCyl"`
	RearMasterCyl    string `yaml:"RearMasterCyl"`
	ToeIn            string `yaml:"ToeIn"`
}

type Groups struct {
	Cameras   []Cameras `yaml:"Cameras"`
	GroupName string    `yaml:"GroupName"`
	GroupNum  int       `yaml:"GroupNum"`
}

type InCarDials struct {
	AbsSetting             string `yaml:"AbsSetting"`
	BrakePressureBias      string `yaml:"BrakePressureBias"`
	ThrottleShapeSetting   string `yaml:"ThrottleShapeSetting"`
	TractionControlSetting string `yaml:"TractionControlSetting"`
}

// SessionInfo is the top-level struct for the iRacing session YAML blob.
// Renamed from IrsdkYaml in the upstream source.
type SessionInfo struct {
	CameraInfo         CameraInfo         `yaml:"CameraInfo"`
	CarSetup           CarSetup           `yaml:"CarSetup"`
	DriverInfo         DriverInfo         `yaml:"DriverInfo"`
	QualifyResultsInfo QualifyResultsInfo `yaml:"QualifyResultsInfo"`
	RadioInfo          RadioInfo          `yaml:"RadioInfo"`
	Sessions           SessionInfoSection `yaml:"SessionInfo"`
	SplitTimeInfo      SplitTimeInfo      `yaml:"SplitTimeInfo"`
	WeekendInfo        WeekendInfo        `yaml:"WeekendInfo"`
}

type LeftFront struct {
	Camber            string `yaml:"Camber"`
	Caster            string `yaml:"Caster"`
	CompDamping       string `yaml:"CompDamping"`
	CornerWeight      string `yaml:"CornerWeight"`
	RbdDamping        string `yaml:"RbdDamping"`
	RideHeight        string `yaml:"RideHeight"`
	SpringPerchOffset string `yaml:"SpringPerchOffset"`
	SpringRate        string `yaml:"SpringRate"`
	SpringSelected    int    `yaml:"SpringSelected"`
}

type LeftRear struct {
	Camber            string `yaml:"Camber"`
	CompDamping       string `yaml:"CompDamping"`
	CornerWeight      string `yaml:"CornerWeight"`
	RbdDamping        string `yaml:"RbdDamping"`
	RideHeight        string `yaml:"RideHeight"`
	SpringPerchOffset string `yaml:"SpringPerchOffset"`
	SpringRate        string `yaml:"SpringRate"`
	SpringSelected    int    `yaml:"SpringSelected"`
	ToeIn             string `yaml:"ToeIn"`
}

type QualifyResultsInfo struct {
	Results []Results `yaml:"Results"`
}

type RadioInfo struct {
	Radios           []Radios `yaml:"Radios"`
	SelectedRadioNum int      `yaml:"SelectedRadioNum"`
}

type Radios struct {
	Frequencies         []Frequencies `yaml:"Frequencies"`
	HopCount            int           `yaml:"HopCount"`
	NumFrequencies      int           `yaml:"NumFrequencies"`
	RadioNum            int           `yaml:"RadioNum"`
	ScanningIsOn        int           `yaml:"ScanningIsOn"`
	TunedToFrequencyNum int           `yaml:"TunedToFrequencyNum"`
}

type Rear struct {
	ArbBlades        string `yaml:"ArbBlades"`
	ArbOuterDiameter string `yaml:"ArbOuterDiameter"`
	DiffPreload      string `yaml:"DiffPreload"`
	FrictionFaces    int    `yaml:"FrictionFaces"`
	FuelLevel        string `yaml:"FuelLevel"`
	SixthGear        string `yaml:"SixthGear"`
	WingSetting      string `yaml:"WingSetting"`
}

type Results struct {
	CarIdx        int     `yaml:"CarIdx"`
	ClassPosition int     `yaml:"ClassPosition"`
	FastestLap    int     `yaml:"FastestLap"`
	FastestTime   float64 `yaml:"FastestTime"`
	Position      int     `yaml:"Position"`
}

type ResultsFastestLap struct {
	CarIdx      int     `yaml:"CarIdx"`
	FastestLap  int     `yaml:"FastestLap"`
	FastestTime float64 `yaml:"FastestTime"`
}

type ResultsPositions struct {
	CarIdx            int     `yaml:"CarIdx"`
	ClassPosition     int     `yaml:"ClassPosition"`
	FastestLap        int     `yaml:"FastestLap"`
	FastestTime       float64 `yaml:"FastestTime"`
	Incidents         int     `yaml:"Incidents"`
	JokerLapsComplete int     `yaml:"JokerLapsComplete"`
	Lap               int     `yaml:"Lap"`
	LapsComplete      int     `yaml:"LapsComplete"`
	LapsDriven        float64 `yaml:"LapsDriven"`
	LapsLed           int     `yaml:"LapsLed"`
	LastTime          float64 `yaml:"LastTime"`
	Position          int     `yaml:"Position"`
	ReasonOutId       int     `yaml:"ReasonOutId"`
	ReasonOutStr      string  `yaml:"ReasonOutStr"`
	Time              float64 `yaml:"Time"`
}

type RightFront struct {
	Camber            string `yaml:"Camber"`
	Caster            string `yaml:"Caster"`
	CompDamping       string `yaml:"CompDamping"`
	CornerWeight      string `yaml:"CornerWeight"`
	RbdDamping        string `yaml:"RbdDamping"`
	RideHeight        string `yaml:"RideHeight"`
	SpringPerchOffset string `yaml:"SpringPerchOffset"`
	SpringRate        string `yaml:"SpringRate"`
	SpringSelected    int    `yaml:"SpringSelected"`
}

type RightRear struct {
	Camber            string `yaml:"Camber"`
	CompDamping       string `yaml:"CompDamping"`
	CornerWeight      string `yaml:"CornerWeight"`
	RbdDamping        string `yaml:"RbdDamping"`
	RideHeight        string `yaml:"RideHeight"`
	SpringPerchOffset string `yaml:"SpringPerchOffset"`
	SpringRate        string `yaml:"SpringRate"`
	SpringSelected    int    `yaml:"SpringSelected"`
	ToeIn             string `yaml:"ToeIn"`
}

type Sectors struct {
	SectorNum      int     `yaml:"SectorNum"`
	SectorStartPct float64 `yaml:"SectorStartPct"`
}

// SessionInfoSection holds the list of sessions (practice, qualify, race, etc.).
// Renamed from SessionInfo to avoid collision with the top-level SessionInfo struct.
type SessionInfoSection struct {
	Sessions []Sessions `yaml:"Sessions"`
}

type Sessions struct {
	// Note: QualifyPositions is only used in Heat races
	QualifyPositions                 []Results           `yaml:"QualifyPositions"`
	ResultsAverageLapTime            float64             `yaml:"ResultsAverageLapTime"`
	ResultsFastestLap                []ResultsFastestLap `yaml:"ResultsFastestLap"`
	ResultsLapsComplete              int                 `yaml:"ResultsLapsComplete"`
	ResultsNumCautionFlags           int                 `yaml:"ResultsNumCautionFlags"`
	ResultsNumCautionLaps            int                 `yaml:"ResultsNumCautionLaps"`
	ResultsNumLeadChanges            int                 `yaml:"ResultsNumLeadChanges"`
	ResultsOfficial                  int                 `yaml:"ResultsOfficial"`
	ResultsPositions                 []ResultsPositions  `yaml:"ResultsPositions"`
	SessionEnforceTireCompoundChange int                 `yaml:"SessionEnforceTireCompoundChange"`
	SessionLaps                      string              `yaml:"SessionLaps"`
	SessionName                      string              `yaml:"SessionName"`
	SessionNum                       int                 `yaml:"SessionNum"`
	SessionNumLapsToAvg              int                 `yaml:"SessionNumLapsToAvg"`
	SessionRunGroupsUsed             int                 `yaml:"SessionRunGroupsUsed"`
	SessionSkipped                   int                 `yaml:"SessionSkipped"`
	SessionTime                      string              `yaml:"SessionTime"`
	SessionTrackRubberState          string              `yaml:"SessionTrackRubberState"`
	SessionType                      string              `yaml:"SessionType"`
	SessionSubType                   string              `yaml:"SessionSubType"`
}

type SplitTimeInfo struct {
	Sectors []Sectors `yaml:"Sectors"`
}

type TelemetryOptions struct {
	TelemetryDiskFile string `yaml:"TelemetryDiskFile"`
}

type TiresAero struct {
	AeroBalanceCalc AeroBalanceCalc `yaml:"AeroBalanceCalc"`
}

type WeekendInfo struct {
	BuildTarget            string           `yaml:"BuildTarget"`
	BuildType              string           `yaml:"BuildType"`
	BuildVersion           string           `yaml:"BuildVersion"`
	Category               string           `yaml:"Category"`
	DCRuleSet              string           `yaml:"DCRuleSet"`
	EventType              string           `yaml:"EventType"`
	HeatRacing             int              `yaml:"HeatRacing"`
	LeagueID               int              `yaml:"LeagueID"`
	MaxDrivers             int              `yaml:"MaxDrivers"`
	MinDrivers             int              `yaml:"MinDrivers"`
	NumCarClasses          int              `yaml:"NumCarClasses"`
	NumCarTypes            int              `yaml:"NumCarTypes"`
	Official               int              `yaml:"Official"`
	QualifierMustStartRace int              `yaml:"QualifierMustStartRace"`
	RaceWeek               int              `yaml:"RaceWeek"`
	SeasonID               int              `yaml:"SeasonID"`
	SeriesID               int              `yaml:"SeriesID"`
	SessionID              int              `yaml:"SessionID"`
	SimMode                string           `yaml:"SimMode"`
	SubSessionID           int              `yaml:"SubSessionID"`
	TeamRacing             int              `yaml:"TeamRacing"`
	TelemetryOptions       TelemetryOptions `yaml:"TelemetryOptions"`
	TrackAirPressure       string           `yaml:"TrackAirPressure"`
	TrackAirTemp           string           `yaml:"TrackAirTemp"`
	TrackAltitude          string           `yaml:"TrackAltitude"`
	TrackCity              string           `yaml:"TrackCity"`
	TrackCleanup           int              `yaml:"TrackCleanup"`
	TrackConfigName        string           `yaml:"TrackConfigName"`
	TrackCountry           string           `yaml:"TrackCountry"`
	TrackDirection         string           `yaml:"TrackDirection"`
	TrackDisplayName       string           `yaml:"TrackDisplayName"`
	TrackDisplayShortName  string           `yaml:"TrackDisplayShortName"`
	TrackDynamicTrack      int              `yaml:"TrackDynamicTrack"`
	TrackFogLevel          string           `yaml:"TrackFogLevel"`
	TrackID                int              `yaml:"TrackID"`
	TrackLatitude          string           `yaml:"TrackLatitude"`
	TrackLength            string           `yaml:"TrackLength"`
	TrackLengthOfficial    string           `yaml:"TrackLengthOfficial"`
	TrackLongitude         string           `yaml:"TrackLongitude"`
	TrackName              string           `yaml:"TrackName"`
	TrackNorthOffset       string           `yaml:"TrackNorthOffset"`
	TrackNumTurns          int              `yaml:"TrackNumTurns"`
	TrackPitSpeedLimit     string           `yaml:"TrackPitSpeedLimit"`
	TrackRelativeHumidity  string           `yaml:"TrackRelativeHumidity"`
	TrackSkies             string           `yaml:"TrackSkies"`
	TrackSurfaceTemp       string           `yaml:"TrackSurfaceTemp"`
	TrackType              string           `yaml:"TrackType"`
	TrackVersion           string           `yaml:"TrackVersion"`
	TrackWeatherType       string           `yaml:"TrackWeatherType"`
	TrackWindDir           string           `yaml:"TrackWindDir"`
	TrackWindVel           string           `yaml:"TrackWindVel"`
	WeekendOptions         WeekendOptions   `yaml:"WeekendOptions"`
}

type WeekendOptions struct {
	CommercialMode             string `yaml:"CommercialMode"`
	CourseCautions             string `yaml:"CourseCautions"`
	EarthRotationSpeedupFactor int    `yaml:"EarthRotationSpeedupFactor"`
	FastRepairsLimit           string `yaml:"FastRepairsLimit"`
	FogLevel                   string `yaml:"FogLevel"`
	GreenWhiteCheckeredLimit   int    `yaml:"GreenWhiteCheckeredLimit"`
	HardcoreLevel              int    `yaml:"HardcoreLevel"`
	HasOpenRegistration        int    `yaml:"HasOpenRegistration"`
	IncidentLimit              string `yaml:"IncidentLimit"`
	IsFixedSetup               int    `yaml:"IsFixedSetup"`
	NightMode                  string `yaml:"NightMode"`
	NumJokerLaps               int    `yaml:"NumJokerLaps"`
	NumStarters                int    `yaml:"NumStarters"`
	QualifyScoring             string `yaml:"QualifyScoring"`
	RelativeHumidity           string `yaml:"RelativeHumidity"`
	Restarts                   string `yaml:"Restarts"`
	ShortParadeLap             int    `yaml:"ShortParadeLap"`
	Skies                      string `yaml:"Skies"`
	StandingStart              int    `yaml:"StandingStart"`
	StartingGrid               string `yaml:"StartingGrid"`
	StrictLapsChecking         string `yaml:"StrictLapsChecking"`
	TimeOfDay                  string `yaml:"TimeOfDay"`
	Unofficial                 int    `yaml:"Unofficial"`
	WeatherTemp                string `yaml:"WeatherTemp"`
	WeatherType                string `yaml:"WeatherType"`
	WindDirection              string `yaml:"WindDirection"`
	WindSpeed                  string `yaml:"WindSpeed"`
}
