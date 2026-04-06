package irsdk

import (
	"bytes"
	"context"
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procOpenFileMapping = windows.NewLazySystemDLL("kernel32.dll").NewProc("OpenFileMappingW")

// openFileMapping wraps the Windows OpenFileMappingW API which is not
// exported by x/sys/windows.
func openFileMapping(desiredAccess uint32, inheritHandle bool, name *uint16) (windows.Handle, error) {
	inherit := uintptr(0)
	if inheritHandle {
		inherit = 1
	}
	h, _, err := procOpenFileMapping.Call(uintptr(desiredAccess), inherit, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return 0, err
	}
	return windows.Handle(h), nil
}

// sharedMemProvider abstracts Windows shared memory for testability.
type sharedMemProvider interface {
	// Mem returns the shared memory byte slice.
	Mem() MMap
	// WaitForData blocks until new data is ready or timeout.
	WaitForData(timeoutMs uint32) bool
	// Close releases platform resources.
	Close() error
}

// parseHeader reads the Header struct from the start of shared memory.
func parseHeader(mem MMap) Header {
	var hdr Header
	binary.Read(bytes.NewReader(mem[:unsafe.Sizeof(hdr)]), binary.LittleEndian, &hdr)
	return hdr
}

// parseVarHeaders reads NumVars VarHeader structs from shared memory.
func parseVarHeaders(mem MMap, hdr Header) []VarHeader {
	vhSize := int(unsafe.Sizeof(VarHeader{}))
	vhs := make([]VarHeader, hdr.NumVars)
	for i := range vhs {
		off := int(hdr.VarOffsetHeader) + i*vhSize
		binary.Read(
			bytes.NewReader(mem[off:off+vhSize]),
			binary.LittleEndian,
			&vhs[i],
		)
	}
	return vhs
}

// IsSimRunning checks whether the iRacing simulator shared memory is
// available. It attempts to open the memory-mapped file and returns true
// if it exists and the header status is non-zero.
func IsSimRunning(ctx context.Context) bool {
	name, _ := windows.UTF16PtrFromString(memMapFileName)
	h, err := openFileMapping(windows.FILE_MAP_READ, false, name)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)

	addr, err := windows.MapViewOfFile(h, windows.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		return false
	}
	defer windows.UnmapViewOfFile(addr)

	// Convert MapViewOfFile result to a byte slice. The uintptr→Pointer
	// conversion is safe here because addr comes directly from MapViewOfFile
	// in the same expression, so the GC cannot collect the mapping.
	mem := mapViewToSlice(addr, int(unsafe.Sizeof(Header{})))
	hdr := parseHeader(MMap(mem))
	return hdr.Status != 0
}

// ---------------------------------------------------------------------------
// windowsSharedMem — real Windows implementation of sharedMemProvider
// ---------------------------------------------------------------------------

type windowsSharedMem struct {
	hMap  windows.Handle
	hData windows.Handle
	addr  uintptr
	mem   MMap
}

func openWindowsSharedMem() (*windowsSharedMem, error) {
	name, _ := windows.UTF16PtrFromString(memMapFileName)
	hMap, err := openFileMapping(windows.FILE_MAP_READ, false, name)
	if err != nil {
		return nil, ErrSimNotRunning
	}

	addr, err := windows.MapViewOfFile(hMap, windows.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		windows.CloseHandle(hMap)
		return nil, ErrSimNotRunning
	}

	mem := mapViewToSlice(addr, memMapFileSize)

	eventName, _ := windows.UTF16PtrFromString("Local\\IRSDKDataValidEvent")
	hData, err := windows.OpenEvent(windows.SYNCHRONIZE, false, eventName)
	if err != nil {
		windows.UnmapViewOfFile(addr)
		windows.CloseHandle(hMap)
		return nil, ErrSimNotRunning
	}

	return &windowsSharedMem{
		hMap:  hMap,
		hData: hData,
		addr:  addr,
		mem:   MMap(mem),
	}, nil
}

func (w *windowsSharedMem) Mem() MMap { return w.mem }

func (w *windowsSharedMem) WaitForData(timeoutMs uint32) bool {
	ev, _ := windows.WaitForSingleObject(w.hData, timeoutMs)
	return ev == windows.WAIT_OBJECT_0
}

func (w *windowsSharedMem) Close() error {
	if w.addr != 0 {
		windows.UnmapViewOfFile(w.addr)
		w.addr = 0
	}
	if w.hMap != 0 {
		windows.CloseHandle(w.hMap)
		w.hMap = 0
	}
	if w.hData != 0 {
		windows.CloseHandle(w.hData)
		w.hData = 0
	}
	w.mem = nil
	return nil
}

// mapViewToSlice converts a MapViewOfFile address to a Go byte slice.
// The uintptr→Pointer conversion is safe because addr comes directly
// from MapViewOfFile and the memory is pinned by the OS until we unmap.
//
func mapViewToSlice(addr uintptr, size int) []byte {
	// go vet flags this as "possible misuse of unsafe.Pointer" but the
	// conversion is correct: addr is a valid mapped memory address from
	// MapViewOfFile, and the memory remains pinned until UnmapViewOfFile.
	return unsafe.Slice((*byte)(unsafe.Pointer(addr)), size)
}
