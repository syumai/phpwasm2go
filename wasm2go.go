package wasm2go

import (
	base "github.com/syumai/phpwasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/phpwasm2go/p147"
	_ "github.com/syumai/phpwasm2go/p148"
	_ "github.com/syumai/phpwasm2go/p149"
	_ "github.com/syumai/phpwasm2go/p150"
	_ "github.com/syumai/phpwasm2go/p151"
	_ "github.com/syumai/phpwasm2go/p152"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Gphp: base.NativeHandler(nil), StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 75694080 {
		__memcap = 75694080
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(75694080), uint64(__memcap))
	m.MemSize.Store(75694080)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_1_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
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
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_141_1(m)
	InitElemSeg_142_0(m)
	InitElemSeg_142_1(m)
	InitElemSeg_143_0(m)
	InitElemSeg_143_1(m)
	InitElemSeg_144_0(m)
	InitElemSeg_144_1(m)
	InitElemSeg_145_0(m)
	InitElemSeg_145_1(m)
	InitElemSeg_146_0(m)
	InitElemSeg_146_1(m)
	InitElemSeg_147_0(m)
	InitElemSeg_147_1(m)
	InitElemSeg_148_0(m)
	InitElemSeg_148_1(m)
	InitElemSeg_148_2(m)
	InitElemSeg_149_0(m)
	InitElemSeg_149_1(m)
	InitElemSeg_149_2(m)
	InitElemSeg_149_3(m)
	InitElemSeg_150_0(m)
	InitElemSeg_150_1(m)
	InitElemSeg_150_2(m)
	InitElemSeg_150_3(m)
	InitElemSeg_150_4(m)
	InitElemSeg_150_5(m)
	InitElemSeg_150_6(m)
	InitElemSeg_151_0(m)
	InitElemSeg_151_1(m)
	InitElemSeg_151_2(m)
	InitElemSeg_151_3(m)
	InitElemSeg_151_4(m)
	InitElemSeg_151_5(m)
	InitElemSeg_151_6(m)
	InitElemSeg_151_7(m)
	InitElemSeg_151_8(m)
	InitElemSeg_151_9(m)
	InitElemSeg_151_10(m)
	InitElemSeg_151_11(m)
	InitElemSeg_151_12(m)
	InitElemSeg_151_13(m)
	InitElemSeg_151_14(m)
	InitElemSeg_151_15(m)
	InitElemSeg_151_16(m)
	InitElemSeg_152_0(m)
	InitElemSeg_152_1(m)
	InitElemSeg_152_2(m)
	InitElemSeg_152_3(m)
	InitElemSeg_152_4(m)
	InitElemSeg_152_5(m)
	InitElemSeg_152_6(m)
	m.DataEnd = 58774508
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 94617600)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 75694080

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Gphp: base.NativeHandler(nil), StepsShared: &base.StepBudget{}}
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
	InitElemSeg_1_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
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
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_141_1(m)
	InitElemSeg_142_0(m)
	InitElemSeg_142_1(m)
	InitElemSeg_143_0(m)
	InitElemSeg_143_1(m)
	InitElemSeg_144_0(m)
	InitElemSeg_144_1(m)
	InitElemSeg_145_0(m)
	InitElemSeg_145_1(m)
	InitElemSeg_146_0(m)
	InitElemSeg_146_1(m)
	InitElemSeg_147_0(m)
	InitElemSeg_147_1(m)
	InitElemSeg_148_0(m)
	InitElemSeg_148_1(m)
	InitElemSeg_148_2(m)
	InitElemSeg_149_0(m)
	InitElemSeg_149_1(m)
	InitElemSeg_149_2(m)
	InitElemSeg_149_3(m)
	InitElemSeg_150_0(m)
	InitElemSeg_150_1(m)
	InitElemSeg_150_2(m)
	InitElemSeg_150_3(m)
	InitElemSeg_150_4(m)
	InitElemSeg_150_5(m)
	InitElemSeg_150_6(m)
	InitElemSeg_151_0(m)
	InitElemSeg_151_1(m)
	InitElemSeg_151_2(m)
	InitElemSeg_151_3(m)
	InitElemSeg_151_4(m)
	InitElemSeg_151_5(m)
	InitElemSeg_151_6(m)
	InitElemSeg_151_7(m)
	InitElemSeg_151_8(m)
	InitElemSeg_151_9(m)
	InitElemSeg_151_10(m)
	InitElemSeg_151_11(m)
	InitElemSeg_151_12(m)
	InitElemSeg_151_13(m)
	InitElemSeg_151_14(m)
	InitElemSeg_151_15(m)
	InitElemSeg_151_16(m)
	InitElemSeg_152_0(m)
	InitElemSeg_152_1(m)
	InitElemSeg_152_2(m)
	InitElemSeg_152_3(m)
	InitElemSeg_152_4(m)
	InitElemSeg_152_5(m)
	InitElemSeg_152_6(m)
	m.DataEnd = 58774508
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Gphp: base.NativeHandler(nil), StepsShared: &base.StepBudget{}}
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
	InitElemSeg_1_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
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
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_141_1(m)
	InitElemSeg_142_0(m)
	InitElemSeg_142_1(m)
	InitElemSeg_143_0(m)
	InitElemSeg_143_1(m)
	InitElemSeg_144_0(m)
	InitElemSeg_144_1(m)
	InitElemSeg_145_0(m)
	InitElemSeg_145_1(m)
	InitElemSeg_146_0(m)
	InitElemSeg_146_1(m)
	InitElemSeg_147_0(m)
	InitElemSeg_147_1(m)
	InitElemSeg_148_0(m)
	InitElemSeg_148_1(m)
	InitElemSeg_148_2(m)
	InitElemSeg_149_0(m)
	InitElemSeg_149_1(m)
	InitElemSeg_149_2(m)
	InitElemSeg_149_3(m)
	InitElemSeg_150_0(m)
	InitElemSeg_150_1(m)
	InitElemSeg_150_2(m)
	InitElemSeg_150_3(m)
	InitElemSeg_150_4(m)
	InitElemSeg_150_5(m)
	InitElemSeg_150_6(m)
	InitElemSeg_151_0(m)
	InitElemSeg_151_1(m)
	InitElemSeg_151_2(m)
	InitElemSeg_151_3(m)
	InitElemSeg_151_4(m)
	InitElemSeg_151_5(m)
	InitElemSeg_151_6(m)
	InitElemSeg_151_7(m)
	InitElemSeg_151_8(m)
	InitElemSeg_151_9(m)
	InitElemSeg_151_10(m)
	InitElemSeg_151_11(m)
	InitElemSeg_151_12(m)
	InitElemSeg_151_13(m)
	InitElemSeg_151_14(m)
	InitElemSeg_151_15(m)
	InitElemSeg_151_16(m)
	InitElemSeg_152_0(m)
	InitElemSeg_152_1(m)
	InitElemSeg_152_2(m)
	InitElemSeg_152_3(m)
	InitElemSeg_152_4(m)
	InitElemSeg_152_5(m)
	InitElemSeg_152_6(m)
	m.DataEnd = 58774508
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	wasm2goData_data_bin := initialImage()
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:13483445])
	copy(m.Memory[21873116:], wasm2goData_data_bin[13483445:13486486])
	copy(m.Memory[21877244:], wasm2goData_data_bin[13486486:13498079])
	copy(m.Memory[21890156:], wasm2goData_data_bin[13498079:13501980])
	copy(m.Memory[21895420:], wasm2goData_data_bin[13501980:13515993])
	copy(m.Memory[21910640:], wasm2goData_data_bin[13515993:13516034])
	copy(m.Memory[21912236:], wasm2goData_data_bin[13516034:13517455])
	copy(m.Memory[21916124:], wasm2goData_data_bin[13517455:13519824])
	copy(m.Memory[21920172:], wasm2goData_data_bin[13519824:13521593])
	copy(m.Memory[21923484:], wasm2goData_data_bin[13521593:13536422])
	copy(m.Memory[21939352:], wasm2goData_data_bin[13536422:13561219])
	copy(m.Memory[21965236:], wasm2goData_data_bin[13561219:13577376])
	copy(m.Memory[21983224:], wasm2goData_data_bin[13577376:13852796])
	copy(m.Memory[22260084:], wasm2goData_data_bin[13852796:13885560])
	copy(m.Memory[22297744:], wasm2goData_data_bin[13885560:14281184])
	copy(m.Memory[22698573:], wasm2goData_data_bin[14281184:14321858])
	copy(m.Memory[22741100:], wasm2goData_data_bin[14321858:14325717])
	copy(m.Memory[22746240:], wasm2goData_data_bin[14325717:14328032])
	copy(m.Memory[22749584:], wasm2goData_data_bin[14328032:14329223])
	copy(m.Memory[22752284:], wasm2goData_data_bin[14329223:14330450])
	copy(m.Memory[22754544:], wasm2goData_data_bin[14330450:50350414])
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
	Fn36(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn37(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn38(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn53(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn55(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn56(m)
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
	packed = Fn39(m, l0, l1)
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
	packed = Fn51(m, l0, l1)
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
	packed = Fn52(m, l0, l1)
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

type functionTable [17065]any

var functionTables = sync.Pool{New: func() any { return new(functionTable) }}
