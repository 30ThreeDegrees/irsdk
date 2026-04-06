package ibt

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/30ThreeDegrees/irsdk"
)

// ---------------------------------------------------------------------------
// Test 9 – Sample.GetFloat returns correct float value
// ---------------------------------------------------------------------------

func TestSampleGetFloat(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(4, sampleWrite{offset: 0, bits: float32Bits(99.75)}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetFloat("Speed")
	if err != nil {
		t.Fatalf("GetFloat: %v", err)
	}
	if math.Abs(float64(got)-99.75) > 0.01 {
		t.Errorf("GetFloat(Speed) = %f, want 99.75", got)
	}
}

// ---------------------------------------------------------------------------
// Test 10 – Sample.GetInt returns correct int value
// ---------------------------------------------------------------------------

func TestSampleGetInt(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Gear", irsdk.VarTypeInt, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(4, sampleWrite{offset: 0, bits: int32Bits(3)}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetInt("Gear")
	if err != nil {
		t.Fatalf("GetInt: %v", err)
	}
	if got != 3 {
		t.Errorf("GetInt(Gear) = %d, want 3", got)
	}
}

// ---------------------------------------------------------------------------
// Test 11 – Sample.GetDouble returns correct double value
// ---------------------------------------------------------------------------

func TestSampleGetDouble(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Latitude", irsdk.VarTypeDouble, 0, 1),
	}
	f.yaml = "---\n"

	// Write float64 1.5 as raw bytes.
	doubleBuf := make([]byte, 8)
	binary.LittleEndian.PutUint64(doubleBuf, math.Float64bits(42.195))
	f.samples = [][]byte{
		makeSampleRaw(8, rawWrite{offset: 0, data: doubleBuf}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetDouble("Latitude")
	if err != nil {
		t.Fatalf("GetDouble: %v", err)
	}
	if math.Abs(got-42.195) > 0.001 {
		t.Errorf("GetDouble(Latitude) = %f, want 42.195", got)
	}
}

// ---------------------------------------------------------------------------
// Test 12 – Sample.GetBool returns correct bool value
// ---------------------------------------------------------------------------

func TestSampleGetBool(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("IsOnTrack", irsdk.VarTypeBool, 0, 1),
		makeVarHeader("IsPitting", irsdk.VarTypeBool, 1, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSampleRaw(2, rawWrite{offset: 0, data: []byte{1}}, rawWrite{offset: 1, data: []byte{0}}),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetBool("IsOnTrack")
	if err != nil {
		t.Fatalf("GetBool: %v", err)
	}
	if got != true {
		t.Error("GetBool(IsOnTrack) = false, want true")
	}

	got2, err := s.GetBool("IsPitting")
	if err != nil {
		t.Fatalf("GetBool: %v", err)
	}
	if got2 != false {
		t.Error("GetBool(IsPitting) = true, want false")
	}
}

// ---------------------------------------------------------------------------
// Test 13 – Sample.GetValue returns untyped value
// ---------------------------------------------------------------------------

func TestSampleGetValue(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Speed", irsdk.VarTypeFloat, 0, 1),
		makeVarHeader("Gear", irsdk.VarTypeInt, 4, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(8,
			sampleWrite{offset: 0, bits: float32Bits(55.5)},
			sampleWrite{offset: 4, bits: int32Bits(4)},
		),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	val, err := s.GetValue("Speed")
	if err != nil {
		t.Fatalf("GetValue(Speed): %v", err)
	}
	fv, ok := val.(float32)
	if !ok {
		t.Fatalf("GetValue(Speed) returned %T, want float32", val)
	}
	if math.Abs(float64(fv)-55.5) > 0.01 {
		t.Errorf("GetValue(Speed) = %f, want 55.5", fv)
	}

	val2, err := s.GetValue("Gear")
	if err != nil {
		t.Fatalf("GetValue(Gear): %v", err)
	}
	iv, ok := val2.(int32)
	if !ok {
		t.Fatalf("GetValue(Gear) returned %T, want int32", val2)
	}
	if iv != 4 {
		t.Errorf("GetValue(Gear) = %d, want 4", iv)
	}
}

// ---------------------------------------------------------------------------
// Test 14 – Sample.GetFloat with wrong name returns ErrVarNotFound
// ---------------------------------------------------------------------------

func TestSampleGetFloatNotFound(t *testing.T) {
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

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	_, err = s.GetFloat("NonExistent")
	if err == nil {
		t.Fatal("GetFloat(NonExistent) should return error")
	}
	if !errors.Is(err, irsdk.ErrVarNotFound) {
		t.Errorf("GetFloat(NonExistent) error = %v, want ErrVarNotFound", err)
	}
}

// ---------------------------------------------------------------------------
// Test 15 – Sample.GetFloat on int var returns ErrVarTypeMismatch
// ---------------------------------------------------------------------------

func TestSampleGetFloatTypeMismatch(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Gear", irsdk.VarTypeInt, 0, 1),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{makeSample(4, sampleWrite{offset: 0, bits: int32Bits(3)})}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	_, err = s.GetFloat("Gear")
	if err == nil {
		t.Fatal("GetFloat(Gear) on int var should return error")
	}
	if !errors.Is(err, irsdk.ErrVarTypeMismatch) {
		t.Errorf("GetFloat(Gear) error = %v, want ErrVarTypeMismatch", err)
	}
}

// ---------------------------------------------------------------------------
// Test: Sample.GetFloats returns array of float values
// ---------------------------------------------------------------------------

func TestSampleGetFloats(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Wheels", irsdk.VarTypeFloat, 0, 4),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(16,
			sampleWrite{offset: 0, bits: float32Bits(1.0)},
			sampleWrite{offset: 4, bits: float32Bits(2.0)},
			sampleWrite{offset: 8, bits: float32Bits(3.0)},
			sampleWrite{offset: 12, bits: float32Bits(4.0)},
		),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetFloats("Wheels")
	if err != nil {
		t.Fatalf("GetFloats: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("GetFloats returned %d values, want 4", len(got))
	}
	for i, want := range []float32{1.0, 2.0, 3.0, 4.0} {
		if math.Abs(float64(got[i]-want)) > 0.01 {
			t.Errorf("GetFloats[%d] = %f, want %f", i, got[i], want)
		}
	}
}

// ---------------------------------------------------------------------------
// Test: Sample.GetInts returns array of int values
// ---------------------------------------------------------------------------

func TestSampleGetInts(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Positions", irsdk.VarTypeInt, 0, 3),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSample(12,
			sampleWrite{offset: 0, bits: int32Bits(1)},
			sampleWrite{offset: 4, bits: int32Bits(2)},
			sampleWrite{offset: 8, bits: int32Bits(3)},
		),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetInts("Positions")
	if err != nil {
		t.Fatalf("GetInts: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("GetInts returned %d values, want 3", len(got))
	}
	for i, want := range []int32{1, 2, 3} {
		if got[i] != want {
			t.Errorf("GetInts[%d] = %d, want %d", i, got[i], want)
		}
	}
}

// ---------------------------------------------------------------------------
// Test: Sample.GetDoubles returns array of double values
// ---------------------------------------------------------------------------

func TestSampleGetDoubles(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("LatLon", irsdk.VarTypeDouble, 0, 2),
	}
	f.yaml = "---\n"

	buf := make([]byte, 16)
	binary.LittleEndian.PutUint64(buf[0:], math.Float64bits(51.84))
	binary.LittleEndian.PutUint64(buf[8:], math.Float64bits(-1.37))
	f.samples = [][]byte{buf}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetDoubles("LatLon")
	if err != nil {
		t.Fatalf("GetDoubles: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("GetDoubles returned %d values, want 2", len(got))
	}
	if math.Abs(got[0]-51.84) > 0.001 {
		t.Errorf("GetDoubles[0] = %f, want 51.84", got[0])
	}
	if math.Abs(got[1]-(-1.37)) > 0.001 {
		t.Errorf("GetDoubles[1] = %f, want -1.37", got[1])
	}
}

// ---------------------------------------------------------------------------
// Test: Sample.GetBools returns array of bool values
// ---------------------------------------------------------------------------

func TestSampleGetBools(t *testing.T) {
	f := newFakeIBT()
	f.vars = []irsdk.VarHeader{
		makeVarHeader("Flags", irsdk.VarTypeBool, 0, 3),
	}
	f.yaml = "---\n"
	f.samples = [][]byte{
		makeSampleRaw(3,
			rawWrite{offset: 0, data: []byte{1}},
			rawWrite{offset: 1, data: []byte{0}},
			rawWrite{offset: 2, data: []byte{1}},
		),
	}

	r, err := NewReader(f.build())
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	s, err := r.ReadSample(0)
	if err != nil {
		t.Fatalf("ReadSample: %v", err)
	}

	got, err := s.GetBools("Flags")
	if err != nil {
		t.Fatalf("GetBools: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("GetBools returned %d values, want 3", len(got))
	}
	want := []bool{true, false, true}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("GetBools[%d] = %v, want %v", i, got[i], w)
		}
	}
}
