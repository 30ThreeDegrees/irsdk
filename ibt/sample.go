package ibt

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/30ThreeDegrees/irsdk"
)

// Sample holds the raw data for a single telemetry tick together with
// the var-header index needed to extract typed values.
type Sample struct {
	data []byte
	vars map[string]irsdk.VarHeader // keyed by variable name
}

// newSample creates a Sample from raw tick data and a var-header lookup.
func newSample(data []byte, vars map[string]irsdk.VarHeader) *Sample {
	return &Sample{data: data, vars: vars}
}

// ---------------------------------------------------------------------------
// Typed scalar accessors
// ---------------------------------------------------------------------------

// GetFloat returns a float32 variable by name.
func (s *Sample) GetFloat(name string) (float32, error) {
	vh, ok := s.vars[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeFloat {
		return 0, fmt.Errorf("%w: %s is %v, not float", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readVal[float32](s.data, vh.Offset), nil
}

// GetDouble returns a float64 variable by name.
func (s *Sample) GetDouble(name string) (float64, error) {
	vh, ok := s.vars[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeDouble {
		return 0, fmt.Errorf("%w: %s is %v, not double", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readVal[float64](s.data, vh.Offset), nil
}

// GetInt returns an int32 variable by name. Also accepts VarTypeBitField.
func (s *Sample) GetInt(name string) (int32, error) {
	vh, ok := s.vars[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeInt && vh.Type != irsdk.VarTypeBitField {
		return 0, fmt.Errorf("%w: %s is %v, not int", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readVal[int32](s.data, vh.Offset), nil
}

// GetBool returns a bool variable by name.
func (s *Sample) GetBool(name string) (bool, error) {
	vh, ok := s.vars[name]
	if !ok {
		return false, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeBool {
		return false, fmt.Errorf("%w: %s is %v, not bool", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readVal[bool](s.data, vh.Offset), nil
}

// ---------------------------------------------------------------------------
// Typed array accessors
// ---------------------------------------------------------------------------

// GetFloats returns a []float32 array variable by name.
func (s *Sample) GetFloats(name string) ([]float32, error) {
	vh, ok := s.vars[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeFloat {
		return nil, fmt.Errorf("%w: %s is %v, not float", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readArray[float32](s.data, vh.Offset, int(vh.Count)), nil
}

// GetDoubles returns a []float64 array variable by name.
func (s *Sample) GetDoubles(name string) ([]float64, error) {
	vh, ok := s.vars[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeDouble {
		return nil, fmt.Errorf("%w: %s is %v, not double", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readArray[float64](s.data, vh.Offset, int(vh.Count)), nil
}

// GetInts returns a []int32 array variable by name. Also accepts VarTypeBitField.
func (s *Sample) GetInts(name string) ([]int32, error) {
	vh, ok := s.vars[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeInt && vh.Type != irsdk.VarTypeBitField {
		return nil, fmt.Errorf("%w: %s is %v, not int", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readArray[int32](s.data, vh.Offset, int(vh.Count)), nil
}

// GetBools returns a []bool array variable by name.
func (s *Sample) GetBools(name string) ([]bool, error) {
	vh, ok := s.vars[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	if vh.Type != irsdk.VarTypeBool {
		return nil, fmt.Errorf("%w: %s is %v, not bool", irsdk.ErrVarTypeMismatch, name, vh.Type)
	}
	return readArray[bool](s.data, vh.Offset, int(vh.Count)), nil
}

// ---------------------------------------------------------------------------
// Untyped accessor
// ---------------------------------------------------------------------------

// GetValue returns the variable's value as any. For Count==1, a scalar is
// returned; for Count>1, a slice.
func (s *Sample) GetValue(name string) (any, error) {
	vh, ok := s.vars[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", irsdk.ErrVarNotFound, name)
	}
	return extractValue(vh, s.data)
}

// ---------------------------------------------------------------------------
// low-level extraction helpers (duplicated from parent — unexported there)
// ---------------------------------------------------------------------------

// irValue constrains numeric types extracted from telemetry data.
type irValue interface {
	int32 | float32 | float64 | bool
}

// readVal reads a single typed value from buf at the given byte offset.
func readVal[N irValue](buf []byte, offset int32) N {
	var ret N
	binary.Read(bytes.NewReader(buf[offset:]), binary.LittleEndian, &ret)
	return ret
}

// readArray reads count typed values starting at the given byte offset.
func readArray[N irValue](buf []byte, offset int32, count int) []N {
	ret := make([]N, count)
	binary.Read(bytes.NewReader(buf[offset:]), binary.LittleEndian, &ret)
	return ret
}

// extractValue reads a typed value from a byte buffer using a VarHeader.
func extractValue(vh irsdk.VarHeader, buf []byte) (any, error) {
	if int(vh.Offset) >= len(buf) {
		return nil, fmt.Errorf("%w: offset %d out of range", irsdk.ErrVarNotFound, vh.Offset)
	}
	switch vh.Type {
	case irsdk.VarTypeBool:
		if vh.Count == 1 {
			return readVal[bool](buf, vh.Offset), nil
		}
		return readArray[bool](buf, vh.Offset, int(vh.Count)), nil
	case irsdk.VarTypeInt, irsdk.VarTypeBitField:
		if vh.Count == 1 {
			return readVal[int32](buf, vh.Offset), nil
		}
		return readArray[int32](buf, vh.Offset, int(vh.Count)), nil
	case irsdk.VarTypeFloat:
		if vh.Count == 1 {
			return readVal[float32](buf, vh.Offset), nil
		}
		return readArray[float32](buf, vh.Offset, int(vh.Count)), nil
	case irsdk.VarTypeDouble:
		if vh.Count == 1 {
			return readVal[float64](buf, vh.Offset), nil
		}
		return readArray[float64](buf, vh.Offset, int(vh.Count)), nil
	default:
		return nil, fmt.Errorf("%w: unsupported type %v", irsdk.ErrVarTypeMismatch, vh.Type)
	}
}
