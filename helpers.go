package irsdk

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"regexp"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// cString extracts a Go string from a null-terminated C byte array.
func cString(buf []byte) string {
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

// isZeroed returns true if the byte slice contains only zero bytes.
func isZeroed(buf []byte) bool {
	for _, b := range buf {
		if b != 0 {
			return false
		}
	}
	return true
}

// toUTF8 converts a Windows-1252 encoded byte slice to a UTF-8 string.
func toUTF8(data []byte) string {
	var b bytes.Buffer
	w := transform.NewWriter(&b, charmap.Windows1252.NewDecoder())
	w.Write(data)
	w.Close()
	return b.String()
}

// repairYAML fixes unquoted TeamName and UserName values that break
// YAML parsing. iRacing sometimes emits these without quotes.
func repairYAML(s string) string {
	for _, key := range []string{"TeamName", "UserName"} {
		re := regexp.MustCompile(fmt.Sprintf(`%s: (.*)`, key))
		s = re.ReplaceAllString(s, fmt.Sprintf(`%s: "$1"`, key))
	}
	return s
}

// latestVarBuf returns the VarBuffer with the highest tick count,
// skipping buffers with zero tick counts.
func latestVarBuf(hdr Header) VarBuffer {
	latest := hdr.VarBufs[0]
	for _, v := range hdr.VarBufs {
		if v.TickCount > 0 && v.TickCount > latest.TickCount {
			latest = v
		}
	}
	return latest
}

// padCarNum handles car numbers with leading zeros (e.g., "01", "007")
// using the iRacing SDK's encoding scheme.
func padCarNum(carNum string) int32 {
	num := int32(0)
	for _, c := range carNum {
		if c >= '0' && c <= '9' {
			num = num*10 + int32(c-'0')
		}
	}
	zeros := 0
	for _, c := range carNum {
		if c == '0' {
			zeros++
		} else {
			break
		}
	}
	if zeros == 0 {
		return num
	}
	numPlace := int32(1)
	if num > 99 {
		numPlace = 3
	} else if num > 9 {
		numPlace = 2
	}
	numPlace += int32(zeros)
	return num + 1000*numPlace
}

// extractGen reads a single typed value from a little-endian byte buffer.
func extractGen[N irValue](buf []byte) N {
	var ret N
	binary.Read(bytes.NewReader(buf), binary.LittleEndian, &ret)
	return ret
}

// extractGenArray reads an array of typed values from a little-endian byte buffer.
func extractGenArray[N irValue](buf []byte, num int) []N {
	ret := make([]N, num)
	binary.Read(bytes.NewReader(buf), binary.LittleEndian, &ret)
	return ret
}

// extractValue reads a typed value from a byte buffer using a VarHeader.
func extractValue(vh VarHeader, buf []byte) (any, error) {
	if int(vh.Offset) >= len(buf) {
		return nil, fmt.Errorf("%w: offset %d out of range", ErrVarNotFound, vh.Offset)
	}
	switch vh.Type {
	case VarTypeBool:
		if vh.Count == 1 {
			return extractGen[bool](buf[vh.Offset : vh.Offset+1]), nil
		}
		return extractGenArray[bool](buf[vh.Offset:vh.Offset+vh.Count], int(vh.Count)), nil
	case VarTypeInt, VarTypeBitField:
		if vh.Count == 1 {
			return extractGen[int32](buf[vh.Offset : vh.Offset+4]), nil
		}
		return extractGenArray[int32](buf[vh.Offset:vh.Offset+4*vh.Count], int(vh.Count)), nil
	case VarTypeFloat:
		if vh.Count == 1 {
			return extractGen[float32](buf[vh.Offset : vh.Offset+4]), nil
		}
		return extractGenArray[float32](buf[vh.Offset:vh.Offset+4*vh.Count], int(vh.Count)), nil
	case VarTypeDouble:
		if vh.Count == 1 {
			return extractGen[float64](buf[vh.Offset : vh.Offset+8]), nil
		}
		return extractGenArray[float64](buf[vh.Offset:vh.Offset+8*vh.Count], int(vh.Count)), nil
	default:
		return nil, fmt.Errorf("%w: unsupported type %v", ErrVarTypeMismatch, vh.Type)
	}
}
