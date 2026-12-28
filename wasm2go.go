package wasm2go

import (
	base "github.com/syumai/phpwasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/phpwasm2go/p33"
	_ "github.com/syumai/phpwasm2go/p34"
	_ "github.com/syumai/phpwasm2go/p35"
	_ "github.com/syumai/phpwasm2go/p36"
	_ "github.com/syumai/phpwasm2go/p37"
	_ "github.com/syumai/phpwasm2go/p38"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 28114944 {
		__memcap = 28114944
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(28114944), uint64(__memcap))
	m.MemSize.Store(28114944)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_35_1(m)
	InitElemSeg_36_0(m)
	InitElemSeg_36_1(m)
	InitElemSeg_37_0(m)
	InitElemSeg_37_1(m)
	InitElemSeg_37_2(m)
	InitElemSeg_37_3(m)
	InitElemSeg_38_0(m)
	InitElemSeg_38_1(m)
	InitElemSeg_38_2(m)
	m.DataEnd = 11199627
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 35143680)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 28114944

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_35_1(m)
	InitElemSeg_36_0(m)
	InitElemSeg_36_1(m)
	InitElemSeg_37_0(m)
	InitElemSeg_37_1(m)
	InitElemSeg_37_2(m)
	InitElemSeg_37_3(m)
	InitElemSeg_38_0(m)
	InitElemSeg_38_1(m)
	InitElemSeg_38_2(m)
	m.DataEnd = 11199627
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_35_1(m)
	InitElemSeg_36_0(m)
	InitElemSeg_36_1(m)
	InitElemSeg_37_0(m)
	InitElemSeg_37_1(m)
	InitElemSeg_37_2(m)
	InitElemSeg_37_3(m)
	InitElemSeg_38_0(m)
	InitElemSeg_38_1(m)
	InitElemSeg_38_2(m)
	m.DataEnd = 11199627
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	wasm2goData_data_bin := initialImage()
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:800217])
	copy(m.Memory[9189876:], wasm2goData_data_bin[800217:810430])
	copy(m.Memory[9201332:], wasm2goData_data_bin[810430:816939])
	copy(m.Memory[9208868:], wasm2goData_data_bin[816939:885164])
	copy(m.Memory[9278156:], wasm2goData_data_bin[885164:888205])
	copy(m.Memory[9282284:], wasm2goData_data_bin[888205:899798])
	copy(m.Memory[9295196:], wasm2goData_data_bin[899798:903699])
	copy(m.Memory[9300460:], wasm2goData_data_bin[903699:917712])
	copy(m.Memory[9315680:], wasm2goData_data_bin[917712:917753])
	copy(m.Memory[9317276:], wasm2goData_data_bin[917753:919174])
	copy(m.Memory[9321164:], wasm2goData_data_bin[919174:921543])
	copy(m.Memory[9325212:], wasm2goData_data_bin[921543:923312])
	copy(m.Memory[9328524:], wasm2goData_data_bin[923312:938141])
	copy(m.Memory[9344392:], wasm2goData_data_bin[938141:962938])
	copy(m.Memory[9370276:], wasm2goData_data_bin[962938:979095])
	copy(m.Memory[9388264:], wasm2goData_data_bin[979095:2790458])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func Initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn35(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn36(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn37(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn52(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn54(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn55(m)
}
func Inv_0_0(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn38(m, l0, l1)
	return
}
func Inv_0_1(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn50(m, l0, l1)
	return
}
func Inv_0_2(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn51(m, l0, l1)
	return
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
	if len(m.T0) == len(functionTable{}) {
		table := (*functionTable)(m.T0)
		m.T0 = nil
		clear(table[:])
		functionTables.Put(table)
	}
}

//go:embed data.bin.gz
var compressedImage []byte

type functionTable [3886]any

var functionTables = sync.Pool{New: func() any { return new(functionTable) }}
