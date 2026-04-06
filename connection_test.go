package irsdk

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"
)

// ---------------------------------------------------------------------------
// fakeSharedMem implements sharedMemProvider for testing without Windows.
// ---------------------------------------------------------------------------

type fakeSharedMem struct {
	buf       MMap
	waitReady bool
	closed    bool
}

func (f *fakeSharedMem) Mem() MMap          { return f.buf }
func (f *fakeSharedMem) WaitForData(_ uint32) bool { return f.waitReady }
func (f *fakeSharedMem) Close() error       { f.closed = true; return nil }

// ---------------------------------------------------------------------------
// helpers to build a realistic shared-memory layout in a plain []byte.
// ---------------------------------------------------------------------------

const (
	testHeaderSize    = 96  // unsafe.Sizeof(Header{})
	testVarHeaderSize = 144 // unsafe.Sizeof(VarHeader{})
)

// testLayout describes the memory layout for a test scenario.
type testLayout struct {
	varHeaders    int32 // offset where VarHeaders begin
	sessionInfo   int32 // offset where session YAML begins
	dataBuf       int32 // offset where var data buffer begins
	dataBufLen    int32 // length of the data buffer
	sessionYAML   string
	vars          []testVar
	tickCount     int32
}

type testVar struct {
	name    string
	typ     VarType
	count   int32
	offset  int32 // offset within the data buffer
	data    []byte
}

// buildSharedMem constructs a fake shared memory region.
func buildSharedMem(l testLayout) MMap {
	// Calculate total size needed.
	total := int(l.dataBuf) + int(l.dataBufLen) + 4096
	if int(l.sessionInfo)+len(l.sessionYAML)+1 > total {
		total = int(l.sessionInfo) + len(l.sessionYAML) + 4096
	}
	buf := make([]byte, total)

	// Write Header at offset 0.
	hdr := Header{
		Version:           2,
		Status:            1, // connected
		TickRate:          60,
		SessionInfoUpdate: 1,
		SessionInfoLen:    int32(len(l.sessionYAML)),
		SessionInfoOffset: l.sessionInfo,
		NumVars:           int32(len(l.vars)),
		VarOffsetHeader:   l.varHeaders,
		NumBuf:            1,
		BufLen:            l.dataBufLen,
	}
	hdr.VarBufs[0] = VarBuffer{
		TickCount: l.tickCount,
		BufOffset: l.dataBuf,
	}
	writeStruct(buf, 0, hdr)

	// Write VarHeaders.
	for i, v := range l.vars {
		vh := VarHeader{
			Type:   v.typ,
			Offset: v.offset,
			Count:  v.count,
		}
		copy(vh.Name[:], v.name)
		writeStruct(buf, int(l.varHeaders)+i*testVarHeaderSize, vh)
	}

	// Write session YAML.
	copy(buf[l.sessionInfo:], l.sessionYAML)

	// Write variable data into the buffer.
	for _, v := range l.vars {
		copy(buf[int(l.dataBuf)+int(v.offset):], v.data)
	}

	return MMap(buf)
}

// writeStruct writes a struct into buf at the given offset using binary.Write.
func writeStruct(buf []byte, off int, v any) {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, v)
	copy(buf[off:], b.Bytes())
}

// float32Bytes returns the little-endian bytes for a float32.
func float32Bytes(f float32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, math.Float32bits(f))
	return b
}

// float64Bytes returns the little-endian bytes for a float64.
func float64Bytes(f float64) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, math.Float64bits(f))
	return b
}

// int32Bytes returns the little-endian bytes for an int32.
func int32Bytes(v int32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, uint32(v))
	return b
}

// ---------------------------------------------------------------------------
// defaultTestLayout builds a layout with Speed (float), Gear (int),
// Lat (double), IsOnTrack (bool), and TireTemp (float x 4 array).
// ---------------------------------------------------------------------------

func defaultTestLayout() testLayout {
	const (
		varHeadersOff = 256
		sessionOff    = 2048
		dataBufOff    = 4096
		dataBufLen    = 1024
	)
	sessionYAML := "WeekendInfo:\n  TrackName: Spa\n  TeamName: Mercedes AMG\n"

	return testLayout{
		varHeaders:  varHeadersOff,
		sessionInfo: sessionOff,
		dataBuf:     dataBufOff,
		dataBufLen:  dataBufLen,
		sessionYAML: sessionYAML,
		tickCount:   42,
		vars: []testVar{
			{name: "Speed", typ: VarTypeFloat, count: 1, offset: 0, data: float32Bytes(65.5)},
			{name: "Gear", typ: VarTypeInt, count: 1, offset: 4, data: int32Bytes(3)},
			{name: "Lat", typ: VarTypeDouble, count: 1, offset: 8, data: float64Bytes(1.5)},
			{name: "IsOnTrack", typ: VarTypeBool, count: 1, offset: 16, data: []byte{1}},
			{name: "TireTemp", typ: VarTypeFloat, count: 4, offset: 20,
				data: append(append(append(float32Bytes(90.0), float32Bytes(91.5)...), float32Bytes(88.0)...), float32Bytes(89.5)...)},
			{name: "CarIdxLap", typ: VarTypeInt, count: 3, offset: 36,
				data: append(append(int32Bytes(5), int32Bytes(4)...), int32Bytes(6)...)},
		},
	}
}

func newTestConnection(l testLayout) *Connection {
	mem := buildSharedMem(l)
	fake := &fakeSharedMem{buf: mem, waitReady: true}
	c := newConnection(fake)
	return c
}

// ===========================================================================
// Tests
// ===========================================================================

func TestNewConnectionParsesHeader(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()

	if !c.IsConnected() {
		t.Fatal("expected IsConnected() == true after newConnection")
	}
}

func TestNextTickCopiesData(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	fake := &fakeSharedMem{buf: mem, waitReady: true}
	c := newConnection(fake)
	defer c.Close()

	ok := c.NextTick()
	if !ok {
		t.Fatal("NextTick returned false, expected true")
	}

	// After NextTick, we should be able to read var data.
	speed, err := c.GetFloat("Speed")
	if err != nil {
		t.Fatalf("GetFloat(Speed) after NextTick: %v", err)
	}
	if speed < 65.4 || speed > 65.6 {
		t.Errorf("GetFloat(Speed) = %f, want ~65.5", speed)
	}
}

func TestNextTickReturnsFalseWhenNotReady(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	fake := &fakeSharedMem{buf: mem, waitReady: false}
	c := newConnection(fake)
	defer c.Close()

	ok := c.NextTick()
	if ok {
		t.Error("NextTick should return false when WaitForData returns false")
	}
}

func TestNextTickReReadsHeader(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	fake := &fakeSharedMem{buf: mem, waitReady: true}
	c := newConnection(fake)
	defer c.Close()

	c.NextTick()

	// Update tick count in the shared memory to simulate new data.
	newTick := int32(100)
	binary.LittleEndian.PutUint32(
		fake.buf[48:], // VarBufs[0].TickCount is at Header offset 48
		uint32(newTick),
	)

	ok := c.NextTick()
	if !ok {
		t.Fatal("NextTick should return true after tick update")
	}
}

func TestGetFloat(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetFloat("Speed")
	if err != nil {
		t.Fatalf("GetFloat(Speed): %v", err)
	}
	if got < 65.4 || got > 65.6 {
		t.Errorf("GetFloat(Speed) = %f, want ~65.5", got)
	}
}

func TestGetInt(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetInt("Gear")
	if err != nil {
		t.Fatalf("GetInt(Gear): %v", err)
	}
	if got != 3 {
		t.Errorf("GetInt(Gear) = %d, want 3", got)
	}
}

func TestGetDouble(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetDouble("Lat")
	if err != nil {
		t.Fatalf("GetDouble(Lat): %v", err)
	}
	if got != 1.5 {
		t.Errorf("GetDouble(Lat) = %f, want 1.5", got)
	}
}

func TestGetBool(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetBool("IsOnTrack")
	if err != nil {
		t.Fatalf("GetBool(IsOnTrack): %v", err)
	}
	if !got {
		t.Error("GetBool(IsOnTrack) = false, want true")
	}
}

func TestGetFloats(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetFloats("TireTemp")
	if err != nil {
		t.Fatalf("GetFloats(TireTemp): %v", err)
	}
	want := []float32{90.0, 91.5, 88.0, 89.5}
	if len(got) != len(want) {
		t.Fatalf("GetFloats(TireTemp) len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 0.01 {
			t.Errorf("GetFloats(TireTemp)[%d] = %f, want %f", i, got[i], want[i])
		}
	}
}

func TestGetInts(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	got, err := c.GetInts("CarIdxLap")
	if err != nil {
		t.Fatalf("GetInts(CarIdxLap): %v", err)
	}
	want := []int32{5, 4, 6}
	if len(got) != len(want) {
		t.Fatalf("GetInts(CarIdxLap) len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("GetInts(CarIdxLap)[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestGetFloatNotFound(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	_, err := c.GetFloat("NoSuchVar")
	if err == nil {
		t.Fatal("GetFloat(NoSuchVar) should return error")
	}
	if !errors.Is(err, ErrVarNotFound) {
		t.Errorf("GetFloat(NoSuchVar) error = %v, want ErrVarNotFound", err)
	}
}

func TestGetFloatTypeMismatch(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	// Gear is an int, not a float.
	_, err := c.GetFloat("Gear")
	if err == nil {
		t.Fatal("GetFloat(Gear) should return type mismatch error")
	}
	if !errors.Is(err, ErrVarTypeMismatch) {
		t.Errorf("GetFloat(Gear) error = %v, want ErrVarTypeMismatch", err)
	}
}

func TestGetIntTypeMismatch(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	_, err := c.GetInt("Speed")
	if err == nil {
		t.Fatal("GetInt(Speed) should return type mismatch error")
	}
	if !errors.Is(err, ErrVarTypeMismatch) {
		t.Errorf("GetInt(Speed) error = %v, want ErrVarTypeMismatch", err)
	}
}

func TestGetDoubleTypeMismatch(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	_, err := c.GetDouble("Gear")
	if err == nil {
		t.Fatal("GetDouble(Gear) should return type mismatch error")
	}
	if !errors.Is(err, ErrVarTypeMismatch) {
		t.Errorf("GetDouble(Gear) error = %v, want ErrVarTypeMismatch", err)
	}
}

func TestGetBoolTypeMismatch(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()
	c.NextTick()

	_, err := c.GetBool("Speed")
	if err == nil {
		t.Fatal("GetBool(Speed) should return type mismatch error")
	}
	if !errors.Is(err, ErrVarTypeMismatch) {
		t.Errorf("GetBool(Speed) error = %v, want ErrVarTypeMismatch", err)
	}
}

func TestGetBeforeNextTick(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()

	// No NextTick called yet -- should return ErrNotConnected.
	_, err := c.GetFloat("Speed")
	if err == nil {
		t.Fatal("GetFloat before NextTick should return error")
	}
	if !errors.Is(err, ErrNotConnected) {
		t.Errorf("GetFloat before NextTick error = %v, want ErrNotConnected", err)
	}
}

func TestVarHeaders(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()

	vhs := c.VarHeaders()
	if len(vhs) != 6 {
		t.Fatalf("VarHeaders() len = %d, want 6", len(vhs))
	}
	if cString(vhs[0].Name[:]) != "Speed" {
		t.Errorf("VarHeaders()[0].Name = %q, want Speed", cString(vhs[0].Name[:]))
	}
	if vhs[0].Type != VarTypeFloat {
		t.Errorf("VarHeaders()[0].Type = %v, want VarTypeFloat", vhs[0].Type)
	}
}

func TestVarNames(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()

	names := c.VarNames()
	if len(names) != 6 {
		t.Fatalf("VarNames() len = %d, want 6", len(names))
	}
	want := map[string]bool{"Speed": true, "Gear": true, "Lat": true, "IsOnTrack": true, "TireTemp": true, "CarIdxLap": true}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected var name %q", n)
		}
	}
}

func TestSessionInfoRaw(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	defer c.Close()

	raw := c.SessionInfoRaw()
	// repairYAML should quote the TeamName value.
	if !bytes.Contains([]byte(raw), []byte(`TeamName: "Mercedes AMG"`)) {
		t.Errorf("SessionInfoRaw() did not repair YAML:\n%s", raw)
	}
}

func TestSessionInfoRawRepairsUserName(t *testing.T) {
	layout := defaultTestLayout()
	layout.sessionYAML = "DriverInfo:\n  UserName: John O'Brien\n"
	c := newTestConnection(layout)
	defer c.Close()

	raw := c.SessionInfoRaw()
	if !bytes.Contains([]byte(raw), []byte(`UserName: "John O'Brien"`)) {
		t.Errorf("SessionInfoRaw() did not repair UserName:\n%s", raw)
	}
}

func TestIsConnected(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	if !c.IsConnected() {
		t.Error("IsConnected() should be true after construction")
	}
	c.Close()
	if c.IsConnected() {
		t.Error("IsConnected() should be false after Close")
	}
}

func TestCloseReleasesProvider(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	fake := &fakeSharedMem{buf: mem, waitReady: true}
	c := newConnection(fake)

	if err := c.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}
	if !fake.closed {
		t.Error("Close() did not call provider.Close()")
	}
}

func TestWriteDump(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	fake := &fakeSharedMem{buf: mem, waitReady: true}
	c := newConnection(fake)
	defer c.Close()

	var out bytes.Buffer
	n, err := c.WriteDump(&out)
	if err != nil {
		t.Fatalf("WriteDump error: %v", err)
	}
	if n != int64(len(mem)) {
		t.Errorf("WriteDump wrote %d bytes, want %d", n, len(mem))
	}
	if !bytes.Equal(out.Bytes(), mem) {
		t.Error("WriteDump output does not match shared memory")
	}
}

func TestWriteDumpReturnsErrorOnClosedConnection(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	c.Close()

	_, err := c.WriteDump(io.Discard)
	if err == nil {
		t.Fatal("WriteDump on closed connection should return error")
	}
	if !errors.Is(err, ErrNotConnected) {
		t.Errorf("WriteDump error = %v, want ErrNotConnected", err)
	}
}

// ---------------------------------------------------------------------------
// GetValue and SessionInfo
// ---------------------------------------------------------------------------

func TestGetValue(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	c.NextTick()

	val, err := c.GetValue("Speed")
	if err != nil {
		t.Fatalf("GetValue(Speed): %v", err)
	}
	f, ok := val.(float32)
	if !ok {
		t.Fatalf("GetValue(Speed) returned %T, want float32", val)
	}
	if f < 65.4 || f > 65.6 {
		t.Errorf("GetValue(Speed) = %f, want ~65.5", f)
	}
}

func TestGetValueNotFound(t *testing.T) {
	c := newTestConnection(defaultTestLayout())
	c.NextTick()

	_, err := c.GetValue("Nonexistent")
	if err == nil {
		t.Fatal("GetValue should fail for nonexistent var")
	}
}

func TestSessionInfoParsed(t *testing.T) {
	layout := defaultTestLayout()
	layout.sessionYAML = "WeekendInfo:\n TrackName: Spa\n TrackID: 192\nDriverInfo:\n Drivers:\n  - UserName: Test Driver\n    IRating: 2500\n"
	c := newTestConnection(layout)
	c.NextTick()

	si, err := c.SessionInfo()
	if err != nil {
		t.Fatalf("SessionInfo: %v", err)
	}
	if si.WeekendInfo.TrackName != "Spa" {
		t.Errorf("TrackName = %q, want Spa", si.WeekendInfo.TrackName)
	}
}

// ---------------------------------------------------------------------------
// parseHeader / parseVarHeaders tests (these are used internally)
// ---------------------------------------------------------------------------

func TestParseHeader(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)

	hdr := parseHeader(mem)
	if hdr.Version != 2 {
		t.Errorf("parseHeader Version = %d, want 2", hdr.Version)
	}
	if hdr.NumVars != int32(len(layout.vars)) {
		t.Errorf("parseHeader NumVars = %d, want %d", hdr.NumVars, len(layout.vars))
	}
	if hdr.TickRate != 60 {
		t.Errorf("parseHeader TickRate = %d, want 60", hdr.TickRate)
	}
	if hdr.VarBufs[0].TickCount != layout.tickCount {
		t.Errorf("parseHeader VarBufs[0].TickCount = %d, want %d", hdr.VarBufs[0].TickCount, layout.tickCount)
	}
}

func TestParseVarHeaders(t *testing.T) {
	layout := defaultTestLayout()
	mem := buildSharedMem(layout)
	hdr := parseHeader(mem)

	vhs := parseVarHeaders(mem, hdr)
	if len(vhs) != len(layout.vars) {
		t.Fatalf("parseVarHeaders len = %d, want %d", len(vhs), len(layout.vars))
	}
	for i, lv := range layout.vars {
		got := cString(vhs[i].Name[:])
		if got != lv.name {
			t.Errorf("parseVarHeaders[%d].Name = %q, want %q", i, got, lv.name)
		}
		if vhs[i].Type != lv.typ {
			t.Errorf("parseVarHeaders[%d].Type = %v, want %v", i, vhs[i].Type, lv.typ)
		}
		if vhs[i].Count != lv.count {
			t.Errorf("parseVarHeaders[%d].Count = %d, want %d", i, vhs[i].Count, lv.count)
		}
	}
}
