package ibt

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/30ThreeDegrees/irsdk"
)

// ---------------------------------------------------------------------------
// helpers – build a fake .ibt file in memory
// ---------------------------------------------------------------------------

const (
	headerSize    = 96  // binary.Size(irsdk.Header{})
	subHeaderSize = 32  // binary.Size(SubHeader{})
	varHeaderSize = 144 // binary.Size(irsdk.VarHeader{})
)

// fakeIBT constructs a minimal but valid .ibt binary in memory.
// Layout:
//
//	[0           .. headerSize)              Header
//	[headerSize  .. headerSize+subHeaderSize) SubHeader
//	[varOff      .. varOff+N*varHeaderSize)  VarHeader entries
//	[sessionOff  .. sessionOff+len(yaml))    Session YAML
//	[dataOff     .. dataOff+numSamples*bufLen) Data samples
type fakeIBT struct {
	buf *bytes.Buffer

	hdr     irsdk.Header
	subHdr  SubHeader
	vars    []irsdk.VarHeader
	yaml    string
	samples [][]byte // each entry is bufLen bytes
}

func newFakeIBT() *fakeIBT {
	return &fakeIBT{buf: new(bytes.Buffer)}
}

func (f *fakeIBT) build() io.ReadSeeker {
	// Compute offsets.
	varOff := int32(headerSize + subHeaderSize)
	sessionOff := varOff + int32(len(f.vars))*int32(varHeaderSize)
	yamlBytes := []byte(f.yaml)
	dataOff := sessionOff + int32(len(yamlBytes))
	// Pad dataOff to 4-byte boundary for cleanliness.
	if dataOff%4 != 0 {
		dataOff += 4 - (dataOff % 4)
	}

	bufLen := int32(0)
	if len(f.samples) > 0 {
		bufLen = int32(len(f.samples[0]))
	}

	f.hdr.Version = 2
	f.hdr.Status = 1
	f.hdr.TickRate = 60
	f.hdr.NumVars = int32(len(f.vars))
	f.hdr.VarOffsetHeader = varOff
	f.hdr.SessionInfoLen = int32(len(yamlBytes))
	f.hdr.SessionInfoOffset = sessionOff
	f.hdr.NumBuf = 1
	f.hdr.BufLen = bufLen
	f.hdr.VarBufs[0] = irsdk.VarBuffer{
		TickCount: int32(len(f.samples)),
		BufOffset: dataOff,
	}

	// Write everything.
	b := new(bytes.Buffer)
	binary.Write(b, binary.LittleEndian, &f.hdr)
	binary.Write(b, binary.LittleEndian, &f.subHdr)

	for _, vh := range f.vars {
		binary.Write(b, binary.LittleEndian, &vh)
	}

	b.Write(yamlBytes)

	// Pad to dataOff.
	for b.Len() < int(dataOff) {
		b.WriteByte(0)
	}

	for _, s := range f.samples {
		b.Write(s)
	}

	return bytes.NewReader(b.Bytes())
}

// makeVarHeader is a convenience builder for a VarHeader with a friendly name.
func makeVarHeader(name string, vt irsdk.VarType, offset, count int32) irsdk.VarHeader {
	vh := irsdk.VarHeader{
		Type:   vt,
		Offset: offset,
		Count:  count,
	}
	copy(vh.Name[:], name)
	copy(vh.Desc[:], "test var "+name)
	copy(vh.Unit[:], "unit")
	return vh
}

// makeSample builds a bufLen-sized sample buffer with values written at
// the correct offsets for the given var headers.
func makeSample(bufLen int, writes ...sampleWrite) []byte {
	s := make([]byte, bufLen)
	for _, w := range writes {
		binary.LittleEndian.PutUint32(s[w.offset:], w.bits)
	}
	return s
}

type sampleWrite struct {
	offset int
	bits   uint32
}

func float32Bits(f float32) uint32 { return math.Float32bits(f) }
func int32Bits(i int32) uint32     { return uint32(i) }

// makeSampleRaw builds a bufLen-sized sample and copies raw bytes at an offset.
func makeSampleRaw(bufLen int, writes ...rawWrite) []byte {
	s := make([]byte, bufLen)
	for _, w := range writes {
		copy(s[w.offset:], w.data)
	}
	return s
}

type rawWrite struct {
	offset int
	data   []byte
}

// ---------------------------------------------------------------------------
// Test 1 – SubHeader.StartTime() converts Windows FILETIME correctly
// ---------------------------------------------------------------------------

func TestSubHeaderStartTime(t *testing.T) {
	// Windows FILETIME for 2024-01-15 12:00:00 UTC.
	// Unix epoch in Windows FILETIME ticks: 116444736000000000
	// 2024-01-15T12:00:00Z unix = 1705320000
	// FILETIME = (unix_seconds * 10_000_000) + 116444736000000000
	const windowsEpochDiff int64 = 116444736000000000
	unixSec := int64(1705320000)
	filetime := unixSec*10_000_000 + windowsEpochDiff

	sub := SubHeader{SessionStartDate: filetime}
	got := sub.StartTime()

	if got.Unix() != unixSec {
		t.Errorf("StartTime().Unix() = %d, want %d", got.Unix(), unixSec)
	}
}

// ---------------------------------------------------------------------------
// Test 2 – NewReader parses header and sub-header from fake .ibt
// ---------------------------------------------------------------------------

func TestNewReaderParsesHeaders(t *testing.T) {
	f := newFakeIBT()
	f.subHdr = SubHeader{
		SessionStartDate:   132500000000000000,
		SessionStartTime:   100.5,
		SessionEndTime:     300.7,
		SessionLapCount:    15,
		SessionRecordCount: 3,
	}
	f.yaml = "---\nWeekendInfo:\n TrackName: Spa\n"
	f.samples = [][]byte{make([]byte, 16), make([]byte, 16), make([]byte, 16)}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	hdr := r.Header()
	if hdr.Version != 2 {
		t.Errorf("Header.Version = %d, want 2", hdr.Version)
	}
	if hdr.TickRate != 60 {
		t.Errorf("Header.TickRate = %d, want 60", hdr.TickRate)
	}

	sub := r.SubHeader()
	if sub.SessionStartDate != 132500000000000000 {
		t.Errorf("SubHeader.SessionStartDate = %d, want 132500000000000000", sub.SessionStartDate)
	}
	if sub.SessionStartTime != 100.5 {
		t.Errorf("SubHeader.SessionStartTime = %f, want 100.5", sub.SessionStartTime)
	}
	if sub.SessionLapCount != 15 {
		t.Errorf("SubHeader.SessionLapCount = %d, want 15", sub.SessionLapCount)
	}
	if sub.SessionRecordCount != 3 {
		t.Errorf("SubHeader.SessionRecordCount = %d, want 3", sub.SessionRecordCount)
	}
}

// ---------------------------------------------------------------------------
// Test 3 – VarHeaders() returns correct variable metadata
// ---------------------------------------------------------------------------

func TestVarHeaders(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
		makeVarHeader("Gear", irsdk.VarTypeInt, 4, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{make([]byte, 8)}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	vhs := r.VarHeaders()
	if len(vhs) != 2 {
		t.Fatalf("len(VarHeaders()) = %d, want 2", len(vhs))
	}

	name0 := cString(vhs[0].Name[:])
	if name0 != "Speed" {
		t.Errorf("VarHeaders()[0].Name = %q, want \"Speed\"", name0)
	}
	if vhs[0].Type != irsdk.VarTypeFloat {
		t.Errorf("VarHeaders()[0].Type = %v, want VarTypeFloat", vhs[0].Type)
	}

	name1 := cString(vhs[1].Name[:])
	if name1 != "Gear" {
		t.Errorf("VarHeaders()[1].Name = %q, want \"Gear\"", name1)
	}
}

// ---------------------------------------------------------------------------
// Test 4 – VarNames() returns sorted names
// ---------------------------------------------------------------------------

func TestVarNames(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Throttle", irsdk.VarTypeFloat, 0, 1),
		makeVarHeader("Brake", irsdk.VarTypeFloat, 4, 1),
		makeVarHeader("Speed", irsdk.VarTypeFloat, 8, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{make([]byte, 12)}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	names := r.VarNames()
	if len(names) != 3 {
		t.Fatalf("len(VarNames()) = %d, want 3", len(names))
	}
	// Sorted: Brake, Speed, Throttle
	want := []string{"Brake", "Speed", "Throttle"}
	for i, n := range names {
		if n != want[i] {
			t.Errorf("VarNames()[%d] = %q, want %q", i, n, want[i])
		}
	}
}

// ---------------------------------------------------------------------------
// Test 5 – NumSamples() returns correct count
// ---------------------------------------------------------------------------

func TestNumSamples(t *testing.T) {
	f := newFakeIBT()
	f.yaml = "---\n"
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
	}
	f.samples = [][]byte{
		make([]byte, 4),
		make([]byte, 4),
		make([]byte, 4),
		make([]byte, 4),
		make([]byte, 4),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	if got := r.NumSamples(); got != 5 {
		t.Errorf("NumSamples() = %d, want 5", got)
	}
}

// ---------------------------------------------------------------------------
// Test 6 – ReadSample(0) reads first sample correctly
// ---------------------------------------------------------------------------

func TestReadSampleFirst(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(4, sampleWrite{offset: 0, bits: float32Bits(123.5)}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample(0): %v", err)
	}
	if s == nil {
		t.Fatal("ReadSample(0) returned nil")
	}
}

// ---------------------------------------------------------------------------
// Test 7 – ReadSample out of range returns error
// ---------------------------------------------------------------------------

func TestReadSampleOutOfRange(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{make([]byte, 4)}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	_, err = r.ReadSample(-1)
	if err == nil {
		t.Error("ReadSample(-1) should return error")
	}

	_, err = r.ReadSample(1)
	if err == nil {
		t.Error("ReadSample(1) should return error for 1-sample file")
	}

	_, err = r.ReadSample(999)
	if err == nil {
		t.Error("ReadSample(999) should return error")
	}
}

// ---------------------------------------------------------------------------
// Test 8 – Samples() iterator yields all samples
// ---------------------------------------------------------------------------

func TestSamplesIterator(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(4, sampleWrite{offset: 0, bits: float32Bits(10.0)}),
		makeSample(4, sampleWrite{offset: 0, bits: float32Bits(20.0)}),
		makeSample(4, sampleWrite{offset: 0, bits: float32Bits(30.0)}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	count := 0
	for i, s := range r.Samples() {
		if i != count {
			t.Errorf("iterator index = %d, want %d", i, count)
		}
		if s == nil {
			t.Errorf("sample %d is nil", i)
		}
		count++
	}
	if count != 3 {
		t.Errorf("Samples() yielded %d samples, want 3", count)
	}
}

// ---------------------------------------------------------------------------
// Test 16 – SessionInfoRaw returns UTF-8 YAML from file
// ---------------------------------------------------------------------------

func TestSessionInfoRaw(t *testing.T) {
	yamlContent := "---\nWeekendInfo:\n TrackName: Spa\n TrackCity: Francorchamps\n"

	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{}
	f.yaml = yamlContent
	f.samples = nil

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	got := r.SessionInfoRaw()
	if got != yamlContent {
		t.Errorf("SessionInfoRaw() = %q, want %q", got, yamlContent)
	}
}

// ---------------------------------------------------------------------------
// helper – cString (duplicated from parent for test assertions)
// ---------------------------------------------------------------------------

func cString(buf []byte) string {
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}
