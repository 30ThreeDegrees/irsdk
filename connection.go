package irsdk

import (
	"bytes"
	"fmt"
	"io"
	"sync"

	goyaml "gopkg.in/yaml.v3"
)

// Connection provides access to iRacing telemetry via shared memory.
type Connection struct {
	mu          sync.Mutex
	provider    sharedMemProvider
	broadcaster broadcaster
	cfg         config

	hdr      Header
	varHdrs  []VarHeader
	varIndex map[string]int // name -> index into varHdrs

	dataBuf []byte // local copy of the latest data buffer
	hasTick bool   // true after first successful NextTick

	connected bool
}

// Open creates a new Connection to iRacing shared memory.
// It opens the Windows shared memory region and reads the header.
func Open(opts ...Option) (*Connection, error) {
	w, err := openWindowsSharedMem()
	if err != nil {
		return nil, err
	}
	c := newConnection(w, opts...)
	return c, nil
}

// newConnection creates a Connection from any sharedMemProvider.
// This is the internal constructor used by both Open and tests.
func newConnection(provider sharedMemProvider, opts ...Option) *Connection {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}

	mem := provider.Mem()
	hdr := parseHeader(mem)
	vhs := parseVarHeaders(mem, hdr)

	idx := make(map[string]int, len(vhs))
	for i, vh := range vhs {
		idx[cString(vh.Name[:])] = i
	}

	return &Connection{
		provider:  provider,
		cfg:       cfg,
		hdr:       hdr,
		varHdrs:   vhs,
		varIndex:  idx,
		connected: true,
	}
}

// IsConnected returns true if the connection is open.
func (c *Connection) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// Close releases the shared memory resources.
func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connected = false
	c.dataBuf = nil
	return c.provider.Close()
}

// NextTick waits for new telemetry data and copies the latest buffer
// locally. Returns true if new data was received, false on timeout.
func (c *Connection) NextTick() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.connected {
		return false
	}

	timeoutMs := uint32(c.cfg.dataTimeout.Milliseconds())
	if !c.provider.WaitForData(timeoutMs) {
		return false
	}

	// Re-read header each tick to pick up updated tick counts.
	mem := c.provider.Mem()
	c.hdr = parseHeader(mem)

	buf := latestVarBuf(c.hdr)
	start := int(buf.BufOffset)
	end := start + int(c.hdr.BufLen)
	if end > len(mem) {
		end = len(mem)
	}

	// Copy data locally so callers do not race with the sim.
	if c.dataBuf == nil || len(c.dataBuf) != int(c.hdr.BufLen) {
		c.dataBuf = make([]byte, c.hdr.BufLen)
	}
	copy(c.dataBuf, mem[start:end])
	c.hasTick = true
	return true
}

// ---------------------------------------------------------------------------
// Typed telemetry accessors
// ---------------------------------------------------------------------------

// GetFloat returns a float32 telemetry variable by name.
func (c *Connection) GetFloat(name string) (float32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeFloat)
	if err != nil {
		return 0, err
	}
	return extractGen[float32](c.dataBuf[vh.Offset : vh.Offset+4]), nil
}

// GetInt returns an int32 telemetry variable by name.
func (c *Connection) GetInt(name string) (int32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeInt, VarTypeBitField)
	if err != nil {
		return 0, err
	}
	return extractGen[int32](c.dataBuf[vh.Offset : vh.Offset+4]), nil
}

// GetDouble returns a float64 telemetry variable by name.
func (c *Connection) GetDouble(name string) (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeDouble)
	if err != nil {
		return 0, err
	}
	return extractGen[float64](c.dataBuf[vh.Offset : vh.Offset+8]), nil
}

// GetBool returns a boolean telemetry variable by name.
func (c *Connection) GetBool(name string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeBool)
	if err != nil {
		return false, err
	}
	return extractGen[bool](c.dataBuf[vh.Offset : vh.Offset+1]), nil
}

// GetFloats returns a float32 array telemetry variable by name.
func (c *Connection) GetFloats(name string) ([]float32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeFloat)
	if err != nil {
		return nil, err
	}
	return extractGenArray[float32](c.dataBuf[vh.Offset:vh.Offset+4*vh.Count], int(vh.Count)), nil
}

// GetInts returns an int32 array telemetry variable by name.
func (c *Connection) GetInts(name string) ([]int32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vh, err := c.lookupVar(name, VarTypeInt, VarTypeBitField)
	if err != nil {
		return nil, err
	}
	return extractGenArray[int32](c.dataBuf[vh.Offset:vh.Offset+4*vh.Count], int(vh.Count)), nil
}

// GetValue returns any telemetry variable by name as an untyped value.
func (c *Connection) GetValue(name string) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.hasTick {
		return nil, ErrNotConnected
	}
	i, ok := c.varIndex[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrVarNotFound, name)
	}
	return extractValue(c.varHdrs[i], c.dataBuf)
}

// ---------------------------------------------------------------------------
// Metadata accessors
// ---------------------------------------------------------------------------

// VarHeaders returns the list of all telemetry variable headers.
func (c *Connection) VarHeaders() []VarHeader {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]VarHeader, len(c.varHdrs))
	copy(out, c.varHdrs)
	return out
}

// VarNames returns the names of all telemetry variables.
func (c *Connection) VarNames() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := make([]string, len(c.varHdrs))
	for i, vh := range c.varHdrs {
		names[i] = cString(vh.Name[:])
	}
	return names
}

// SessionInfo returns the parsed session info. Caches the result and
// only re-parses when the YAML content changes.
func (c *Connection) SessionInfo() (*SessionInfo, error) {
	raw := c.SessionInfoRaw()
	if raw == "" {
		return nil, fmt.Errorf("no session info available")
	}
	var si SessionInfo
	if err := goyaml.Unmarshal([]byte(raw), &si); err != nil {
		return nil, err
	}
	return &si, nil
}

// SessionInfoRaw returns the session info YAML with TeamName/UserName
// values repaired for safe parsing.
func (c *Connection) SessionInfoRaw() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	mem := c.provider.Mem()
	start := int(c.hdr.SessionInfoOffset)
	end := start + int(c.hdr.SessionInfoLen)
	if end > len(mem) {
		end = len(mem)
	}
	raw := toUTF8(mem[start:end])
	return repairYAML(raw)
}

// WriteDump writes the entire shared memory region to w.
func (c *Connection) WriteDump(w io.Writer) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.connected {
		return 0, ErrNotConnected
	}
	mem := c.provider.Mem()
	n, err := io.Copy(w, bytes.NewReader(mem))
	return n, err
}

// ---------------------------------------------------------------------------
// internal helpers
// ---------------------------------------------------------------------------

// lookupVar finds a variable by name and checks its type against the
// allowed types. It returns ErrNotConnected if no tick has been read,
// ErrVarNotFound if the name is unknown, or ErrVarTypeMismatch if the
// variable type is not in the allowed set.
func (c *Connection) lookupVar(name string, allowed ...VarType) (VarHeader, error) {
	if !c.hasTick {
		return VarHeader{}, ErrNotConnected
	}
	i, ok := c.varIndex[name]
	if !ok {
		return VarHeader{}, fmt.Errorf("%w: %s", ErrVarNotFound, name)
	}
	vh := c.varHdrs[i]
	for _, a := range allowed {
		if vh.Type == a {
			return vh, nil
		}
	}
	return VarHeader{}, fmt.Errorf("%w: %s is %v, not %v", ErrVarTypeMismatch, name, vh.Type, allowed)
}
