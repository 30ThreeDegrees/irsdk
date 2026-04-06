package ibt

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"iter"
	"os"
	"sort"
	"unsafe"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"

	"github.com/30ThreeDegrees/irsdk"
)

// Reader reads telemetry data from an .ibt file.
type Reader struct {
	rs  io.ReadSeeker
	hdr irsdk.Header
	sub SubHeader
	vhs []irsdk.VarHeader

	// varMap is a lookup of variable name -> VarHeader.
	varMap map[string]irsdk.VarHeader

	// sessionYAML is the raw session info string (lazily loaded).
	sessionYAML *string
}

// Open opens an .ibt file for reading.
func Open(f *os.File) (*Reader, error) {
	return NewReader(f)
}

// NewReader creates a Reader from any io.ReadSeeker (typically an *os.File
// or a *bytes.Reader for testing).
func NewReader(r io.ReadSeeker) (*Reader, error) {
	rd := &Reader{rs: r}

	// Read main header.
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("ibt: seek header: %w", err)
	}
	if err := binary.Read(r, binary.LittleEndian, &rd.hdr); err != nil {
		return nil, fmt.Errorf("ibt: read header: %w", err)
	}

	// Read sub-header (immediately after the main header).
	if err := binary.Read(r, binary.LittleEndian, &rd.sub); err != nil {
		return nil, fmt.Errorf("ibt: read sub-header: %w", err)
	}

	// Read var headers.
	vhSize := int64(unsafe.Sizeof(irsdk.VarHeader{}))
	rd.vhs = make([]irsdk.VarHeader, rd.hdr.NumVars)
	for i := range rd.vhs {
		off := int64(rd.hdr.VarOffsetHeader) + int64(i)*vhSize
		if _, err := r.Seek(off, io.SeekStart); err != nil {
			return nil, fmt.Errorf("ibt: seek var header %d: %w", i, err)
		}
		if err := binary.Read(r, binary.LittleEndian, &rd.vhs[i]); err != nil {
			return nil, fmt.Errorf("ibt: read var header %d: %w", i, err)
		}
	}

	// Build var name lookup.
	rd.varMap = make(map[string]irsdk.VarHeader, len(rd.vhs))
	for _, vh := range rd.vhs {
		name := varName(vh)
		rd.varMap[name] = vh
	}

	return rd, nil
}

// Header returns the main irsdk Header.
func (r *Reader) Header() irsdk.Header { return r.hdr }

// SubHeader returns the ibt SubHeader.
func (r *Reader) SubHeader() SubHeader { return r.sub }

// VarHeaders returns all variable headers from the file.
func (r *Reader) VarHeaders() []irsdk.VarHeader { return r.vhs }

// VarNames returns sorted variable names.
func (r *Reader) VarNames() []string {
	names := make([]string, 0, len(r.vhs))
	for _, vh := range r.vhs {
		names = append(names, varName(vh))
	}
	sort.Strings(names)
	return names
}

// NumSamples returns the number of telemetry samples (ticks) in the file.
// This is calculated from the file size and the buffer layout.
func (r *Reader) NumSamples() int {
	if r.hdr.BufLen == 0 {
		return 0
	}
	// Determine total data size by seeking to end.
	end, err := r.rs.Seek(0, io.SeekEnd)
	if err != nil {
		return 0
	}
	dataStart := int64(r.hdr.VarBufs[0].BufOffset)
	dataLen := end - dataStart
	if dataLen <= 0 {
		return 0
	}
	return int(dataLen / int64(r.hdr.BufLen))
}

// ReadSample reads the i-th telemetry sample (0-indexed).
func (r *Reader) ReadSample(i int) (*Sample, error) {
	n := r.NumSamples()
	if i < 0 || i >= n {
		return nil, fmt.Errorf("ibt: sample index %d out of range [0, %d)", i, n)
	}

	off := int64(r.hdr.VarBufs[0].BufOffset) + int64(i)*int64(r.hdr.BufLen)
	if _, err := r.rs.Seek(off, io.SeekStart); err != nil {
		return nil, fmt.Errorf("ibt: seek sample %d: %w", i, err)
	}

	buf := make([]byte, r.hdr.BufLen)
	if _, err := io.ReadFull(r.rs, buf); err != nil {
		return nil, fmt.Errorf("ibt: read sample %d: %w", i, err)
	}

	return newSample(buf, r.varMap), nil
}

// Samples returns an iterator over all telemetry samples.
func (r *Reader) Samples() iter.Seq2[int, *Sample] {
	return func(yield func(int, *Sample) bool) {
		n := r.NumSamples()
		for i := range n {
			s, err := r.ReadSample(i)
			if err != nil {
				return
			}
			if !yield(i, s) {
				return
			}
		}
	}
}

// SessionInfoRaw reads the raw session info YAML from the file and
// converts it from Windows-1252 to UTF-8.
func (r *Reader) SessionInfoRaw() string {
	if r.sessionYAML != nil {
		return *r.sessionYAML
	}

	if _, err := r.rs.Seek(int64(r.hdr.SessionInfoOffset), io.SeekStart); err != nil {
		empty := ""
		r.sessionYAML = &empty
		return ""
	}

	buf := make([]byte, r.hdr.SessionInfoLen)
	if _, err := io.ReadFull(r.rs, buf); err != nil {
		empty := ""
		r.sessionYAML = &empty
		return ""
	}

	// Trim any trailing null bytes.
	if idx := bytes.IndexByte(buf, 0); idx >= 0 {
		buf = buf[:idx]
	}

	s := toUTF8(buf)
	r.sessionYAML = &s
	return s
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// varName extracts the null-terminated name from a VarHeader.
func varName(vh irsdk.VarHeader) string {
	for i, b := range vh.Name {
		if b == 0 {
			return string(vh.Name[:i])
		}
	}
	return string(vh.Name[:])
}

// toUTF8 converts Windows-1252 encoded bytes to a UTF-8 string.
func toUTF8(data []byte) string {
	var b bytes.Buffer
	w := transform.NewWriter(&b, charmap.Windows1252.NewDecoder())
	w.Write(data)
	w.Close()
	return b.String()
}
