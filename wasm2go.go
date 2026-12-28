package wasm2go

import (
	base "github.com/syumai/phpwasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/phpwasm2go/p134"
	_ "github.com/syumai/phpwasm2go/p135"
	_ "github.com/syumai/phpwasm2go/p136"
	_ "github.com/syumai/phpwasm2go/p137"
	_ "github.com/syumai/phpwasm2go/p138"
	_ "github.com/syumai/phpwasm2go/p139"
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
	if __memcap < 62914560 {
		__memcap = 62914560
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(62914560), uint64(__memcap))
	m.MemSize.Store(62914560)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_0_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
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
	InitElemSeg_130_1(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_135_2(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	InitElemSeg_138_5(m)
	InitElemSeg_138_6(m)
	InitElemSeg_138_7(m)
	InitElemSeg_138_8(m)
	InitElemSeg_138_9(m)
	InitElemSeg_138_10(m)
	InitElemSeg_138_11(m)
	InitElemSeg_138_12(m)
	InitElemSeg_138_13(m)
	InitElemSeg_138_14(m)
	InitElemSeg_138_15(m)
	InitElemSeg_138_16(m)
	InitElemSeg_138_17(m)
	InitElemSeg_139_0(m)
	InitElemSeg_139_1(m)
	InitElemSeg_139_2(m)
	InitElemSeg_139_3(m)
	InitElemSeg_139_4(m)
	m.DataEnd = 46005716
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 78643200)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 62914560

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
	InitElemSeg_0_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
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
	InitElemSeg_130_1(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_135_2(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	InitElemSeg_138_5(m)
	InitElemSeg_138_6(m)
	InitElemSeg_138_7(m)
	InitElemSeg_138_8(m)
	InitElemSeg_138_9(m)
	InitElemSeg_138_10(m)
	InitElemSeg_138_11(m)
	InitElemSeg_138_12(m)
	InitElemSeg_138_13(m)
	InitElemSeg_138_14(m)
	InitElemSeg_138_15(m)
	InitElemSeg_138_16(m)
	InitElemSeg_138_17(m)
	InitElemSeg_139_0(m)
	InitElemSeg_139_1(m)
	InitElemSeg_139_2(m)
	InitElemSeg_139_3(m)
	InitElemSeg_139_4(m)
	m.DataEnd = 46005716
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
	InitElemSeg_0_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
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
	InitElemSeg_130_1(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_135_2(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	InitElemSeg_138_5(m)
	InitElemSeg_138_6(m)
	InitElemSeg_138_7(m)
	InitElemSeg_138_8(m)
	InitElemSeg_138_9(m)
	InitElemSeg_138_10(m)
	InitElemSeg_138_11(m)
	InitElemSeg_138_12(m)
	InitElemSeg_138_13(m)
	InitElemSeg_138_14(m)
	InitElemSeg_138_15(m)
	InitElemSeg_138_16(m)
	InitElemSeg_138_17(m)
	InitElemSeg_139_0(m)
	InitElemSeg_139_1(m)
	InitElemSeg_139_2(m)
	InitElemSeg_139_3(m)
	InitElemSeg_139_4(m)
	m.DataEnd = 46005716
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	wasm2goData_data_bin := initialImage()
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:1266265])
	copy(m.Memory[9655924:], wasm2goData_data_bin[1266265:1276478])
	copy(m.Memory[9667380:], wasm2goData_data_bin[1276478:1282987])
	copy(m.Memory[9674916:], wasm2goData_data_bin[1282987:1361372])
	copy(m.Memory[9754364:], wasm2goData_data_bin[1361372:1364413])
	copy(m.Memory[9758492:], wasm2goData_data_bin[1364413:1376006])
	copy(m.Memory[9771404:], wasm2goData_data_bin[1376006:1379907])
	copy(m.Memory[9776668:], wasm2goData_data_bin[1379907:1393920])
	copy(m.Memory[9791888:], wasm2goData_data_bin[1393920:1393961])
	copy(m.Memory[9793484:], wasm2goData_data_bin[1393961:1395382])
	copy(m.Memory[9797372:], wasm2goData_data_bin[1395382:1397751])
	copy(m.Memory[9801420:], wasm2goData_data_bin[1397751:1399520])
	copy(m.Memory[9804732:], wasm2goData_data_bin[1399520:1414349])
	copy(m.Memory[9820600:], wasm2goData_data_bin[1414349:1439146])
	copy(m.Memory[9846484:], wasm2goData_data_bin[1439146:1455303])
	copy(m.Memory[9864472:], wasm2goData_data_bin[1455303:13069387])
	copy(m.Memory[21479626:], wasm2goData_data_bin[13069387:22900287])
	copy(m.Memory[31311940:], wasm2goData_data_bin[22900287:25653281])
	copy(m.Memory[34066672:], wasm2goData_data_bin[25653281:35419061])
	copy(m.Memory[43833892:], wasm2goData_data_bin[35419061:35451825])
	copy(m.Memory[43871552:], wasm2goData_data_bin[35451825:35847449])
	copy(m.Memory[44272381:], wasm2goData_data_bin[35847449:35888123])
	copy(m.Memory[44314908:], wasm2goData_data_bin[35888123:35891982])
	copy(m.Memory[44320048:], wasm2goData_data_bin[35891982:35894297])
	copy(m.Memory[44323392:], wasm2goData_data_bin[35894297:35895488])
	copy(m.Memory[44326092:], wasm2goData_data_bin[35895488:35896715])
	copy(m.Memory[44328352:], wasm2goData_data_bin[35896715:36349759])
	copy(m.Memory[44782836:], wasm2goData_data_bin[36349759:37445544])
	copy(m.Memory[45880014:], wasm2goData_data_bin[37445544:37459226])
	copy(m.Memory[45896418:], wasm2goData_data_bin[37459226:37478147])
	copy(m.Memory[45918513:], wasm2goData_data_bin[37478147:37502968])
	copy(m.Memory[45947803:], wasm2goData_data_bin[37502968:37532186])
	copy(m.Memory[45981733:], wasm2goData_data_bin[37532186:37556169])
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
	return Fn52(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn42(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn67(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn69(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn70(m)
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
	packed = Fn53(m, l0, l1)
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
	packed = Fn65(m, l0, l1)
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
	packed = Fn66(m, l0, l1)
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

type functionTable [15367]any

var functionTables = sync.Pool{New: func() any { return new(functionTable) }}
