package wasm2go

import (
	base "github.com/tyzerrr/spanneranalyzerwasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/tyzerrr/spanneranalyzerwasm2go/p11"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 39518208 {
		__memcap = 39518208
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(39518208), uint64(__memcap))
	m.MemSize.Store(39518208)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 22067)
	m.G0 = int32(33554432)
	initElemImports_0(m)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_7_0(m)
	InitElemSeg_7_1(m)
	InitElemSeg_7_2(m)
	InitElemSeg_8_0(m)
	InitElemSeg_8_1(m)
	InitElemSeg_8_2(m)
	InitElemSeg_8_3(m)
	InitElemSeg_9_0(m)
	InitElemSeg_9_1(m)
	InitElemSeg_9_2(m)
	InitElemSeg_9_3(m)
	InitElemSeg_9_4(m)
	InitElemSeg_9_5(m)
	InitElemSeg_9_6(m)
	InitElemSeg_10_0(m)
	InitElemSeg_10_1(m)
	InitElemSeg_10_2(m)
	InitElemSeg_10_3(m)
	InitElemSeg_10_4(m)
	InitElemSeg_10_5(m)
	InitElemSeg_10_6(m)
	InitElemSeg_10_7(m)
	InitElemSeg_10_8(m)
	InitElemSeg_10_9(m)
	InitElemSeg_10_10(m)
	InitElemSeg_10_11(m)
	InitElemSeg_10_12(m)
	InitElemSeg_10_13(m)
	InitElemSeg_10_14(m)
	InitElemSeg_10_15(m)
	InitElemSeg_10_16(m)
	InitElemSeg_10_17(m)
	InitElemSeg_10_18(m)
	InitElemSeg_11_0(m)
	InitElemSeg_11_1(m)
	InitElemSeg_11_2(m)
	InitElemSeg_11_3(m)
	InitElemSeg_11_4(m)
	InitElemSeg_11_5(m)
	InitElemSeg_11_6(m)
	InitElemSeg_11_7(m)
	InitElemSeg_11_8(m)
	InitElemSeg_11_9(m)
	InitElemSeg_11_10(m)
	InitElemSeg_11_11(m)
	InitElemSeg_11_12(m)
	InitElemSeg_11_13(m)
	InitElemSeg_11_14(m)
	InitElemSeg_11_15(m)
	InitElemSeg_11_16(m)
	InitElemSeg_11_17(m)
	InitElemSeg_11_18(m)
	InitElemSeg_11_19(m)
	InitElemSeg_11_20(m)
	InitElemSeg_11_21(m)
	InitElemSeg_11_22(m)
	InitElemSeg_11_23(m)
	InitElemSeg_11_24(m)
	InitElemSeg_11_25(m)
	InitElemSeg_11_26(m)
	InitElemSeg_11_27(m)
	InitElemSeg_11_28(m)
	InitElemSeg_11_29(m)
	InitElemSeg_11_30(m)
	InitElemSeg_11_31(m)
	InitElemSeg_11_32(m)
	InitElemSeg_11_33(m)
	InitElemSeg_11_34(m)
	InitElemSeg_11_35(m)
	InitElemSeg_11_36(m)
	InitElemSeg_11_37(m)
	InitElemSeg_11_38(m)
	InitElemSeg_11_39(m)
	InitElemSeg_11_40(m)
	InitElemSeg_11_41(m)
	InitElemSeg_11_42(m)
	InitElemSeg_11_43(m)
	InitElemSeg_11_44(m)
	InitElemSeg_11_45(m)
	InitElemSeg_11_46(m)
	InitElemSeg_11_47(m)
	InitElemSeg_11_48(m)
	InitElemSeg_11_49(m)
	InitElemSeg_11_50(m)
	InitElemSeg_11_51(m)
	InitElemSeg_11_52(m)
	InitElemSeg_11_53(m)
	m.DataEnd = 39389253
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, env, 49397760)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New(env base.EnvImports) *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}), env)
}

const InitialMemoryBytes = 39518208

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, StepsShared: &base.StepBudget{}}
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
	m.T0 = make([]any, 22067)
	m.G0 = int32(33554432)
	initElemImports_0(m)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_7_0(m)
	InitElemSeg_7_1(m)
	InitElemSeg_7_2(m)
	InitElemSeg_8_0(m)
	InitElemSeg_8_1(m)
	InitElemSeg_8_2(m)
	InitElemSeg_8_3(m)
	InitElemSeg_9_0(m)
	InitElemSeg_9_1(m)
	InitElemSeg_9_2(m)
	InitElemSeg_9_3(m)
	InitElemSeg_9_4(m)
	InitElemSeg_9_5(m)
	InitElemSeg_9_6(m)
	InitElemSeg_10_0(m)
	InitElemSeg_10_1(m)
	InitElemSeg_10_2(m)
	InitElemSeg_10_3(m)
	InitElemSeg_10_4(m)
	InitElemSeg_10_5(m)
	InitElemSeg_10_6(m)
	InitElemSeg_10_7(m)
	InitElemSeg_10_8(m)
	InitElemSeg_10_9(m)
	InitElemSeg_10_10(m)
	InitElemSeg_10_11(m)
	InitElemSeg_10_12(m)
	InitElemSeg_10_13(m)
	InitElemSeg_10_14(m)
	InitElemSeg_10_15(m)
	InitElemSeg_10_16(m)
	InitElemSeg_10_17(m)
	InitElemSeg_10_18(m)
	InitElemSeg_11_0(m)
	InitElemSeg_11_1(m)
	InitElemSeg_11_2(m)
	InitElemSeg_11_3(m)
	InitElemSeg_11_4(m)
	InitElemSeg_11_5(m)
	InitElemSeg_11_6(m)
	InitElemSeg_11_7(m)
	InitElemSeg_11_8(m)
	InitElemSeg_11_9(m)
	InitElemSeg_11_10(m)
	InitElemSeg_11_11(m)
	InitElemSeg_11_12(m)
	InitElemSeg_11_13(m)
	InitElemSeg_11_14(m)
	InitElemSeg_11_15(m)
	InitElemSeg_11_16(m)
	InitElemSeg_11_17(m)
	InitElemSeg_11_18(m)
	InitElemSeg_11_19(m)
	InitElemSeg_11_20(m)
	InitElemSeg_11_21(m)
	InitElemSeg_11_22(m)
	InitElemSeg_11_23(m)
	InitElemSeg_11_24(m)
	InitElemSeg_11_25(m)
	InitElemSeg_11_26(m)
	InitElemSeg_11_27(m)
	InitElemSeg_11_28(m)
	InitElemSeg_11_29(m)
	InitElemSeg_11_30(m)
	InitElemSeg_11_31(m)
	InitElemSeg_11_32(m)
	InitElemSeg_11_33(m)
	InitElemSeg_11_34(m)
	InitElemSeg_11_35(m)
	InitElemSeg_11_36(m)
	InitElemSeg_11_37(m)
	InitElemSeg_11_38(m)
	InitElemSeg_11_39(m)
	InitElemSeg_11_40(m)
	InitElemSeg_11_41(m)
	InitElemSeg_11_42(m)
	InitElemSeg_11_43(m)
	InitElemSeg_11_44(m)
	InitElemSeg_11_45(m)
	InitElemSeg_11_46(m)
	InitElemSeg_11_47(m)
	InitElemSeg_11_48(m)
	InitElemSeg_11_49(m)
	InitElemSeg_11_50(m)
	InitElemSeg_11_51(m)
	InitElemSeg_11_52(m)
	InitElemSeg_11_53(m)
	m.DataEnd = 39389253
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, StepsShared: &base.StepBudget{}}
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
	m.T0 = make([]any, 22067)
	m.G0 = int32(33554432)
	initElemImports_0(m)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_7_0(m)
	InitElemSeg_7_1(m)
	InitElemSeg_7_2(m)
	InitElemSeg_8_0(m)
	InitElemSeg_8_1(m)
	InitElemSeg_8_2(m)
	InitElemSeg_8_3(m)
	InitElemSeg_9_0(m)
	InitElemSeg_9_1(m)
	InitElemSeg_9_2(m)
	InitElemSeg_9_3(m)
	InitElemSeg_9_4(m)
	InitElemSeg_9_5(m)
	InitElemSeg_9_6(m)
	InitElemSeg_10_0(m)
	InitElemSeg_10_1(m)
	InitElemSeg_10_2(m)
	InitElemSeg_10_3(m)
	InitElemSeg_10_4(m)
	InitElemSeg_10_5(m)
	InitElemSeg_10_6(m)
	InitElemSeg_10_7(m)
	InitElemSeg_10_8(m)
	InitElemSeg_10_9(m)
	InitElemSeg_10_10(m)
	InitElemSeg_10_11(m)
	InitElemSeg_10_12(m)
	InitElemSeg_10_13(m)
	InitElemSeg_10_14(m)
	InitElemSeg_10_15(m)
	InitElemSeg_10_16(m)
	InitElemSeg_10_17(m)
	InitElemSeg_10_18(m)
	InitElemSeg_11_0(m)
	InitElemSeg_11_1(m)
	InitElemSeg_11_2(m)
	InitElemSeg_11_3(m)
	InitElemSeg_11_4(m)
	InitElemSeg_11_5(m)
	InitElemSeg_11_6(m)
	InitElemSeg_11_7(m)
	InitElemSeg_11_8(m)
	InitElemSeg_11_9(m)
	InitElemSeg_11_10(m)
	InitElemSeg_11_11(m)
	InitElemSeg_11_12(m)
	InitElemSeg_11_13(m)
	InitElemSeg_11_14(m)
	InitElemSeg_11_15(m)
	InitElemSeg_11_16(m)
	InitElemSeg_11_17(m)
	InitElemSeg_11_18(m)
	InitElemSeg_11_19(m)
	InitElemSeg_11_20(m)
	InitElemSeg_11_21(m)
	InitElemSeg_11_22(m)
	InitElemSeg_11_23(m)
	InitElemSeg_11_24(m)
	InitElemSeg_11_25(m)
	InitElemSeg_11_26(m)
	InitElemSeg_11_27(m)
	InitElemSeg_11_28(m)
	InitElemSeg_11_29(m)
	InitElemSeg_11_30(m)
	InitElemSeg_11_31(m)
	InitElemSeg_11_32(m)
	InitElemSeg_11_33(m)
	InitElemSeg_11_34(m)
	InitElemSeg_11_35(m)
	InitElemSeg_11_36(m)
	InitElemSeg_11_37(m)
	InitElemSeg_11_38(m)
	InitElemSeg_11_39(m)
	InitElemSeg_11_40(m)
	InitElemSeg_11_41(m)
	InitElemSeg_11_42(m)
	InitElemSeg_11_43(m)
	InitElemSeg_11_44(m)
	InitElemSeg_11_45(m)
	InitElemSeg_11_46(m)
	InitElemSeg_11_47(m)
	InitElemSeg_11_48(m)
	InitElemSeg_11_49(m)
	InitElemSeg_11_50(m)
	InitElemSeg_11_51(m)
	InitElemSeg_11_52(m)
	InitElemSeg_11_53(m)
	m.DataEnd = 39389253
	base.RestoreGlobals(m, globals)
	return m
}
func initElemImports_0(m *base.Module) {
	m.T0[9051] = func(m *base.Module, l0 int32, l1 int32) {
		m.Env.X_ZN9googlesql8internal19GetTopPrivateDomainENSt3__217basic_string_viewIcNS1_11char_traitsIcEEEE(m, l0, l1)
	}
	m.T0[9052] = func(m *base.Module, l0 int32, l1 int32) {
		m.Env.X_ZN9googlesql8internal15GetPublicSuffixENSt3__217basic_string_viewIcNS1_11char_traitsIcEEEE(m, l0, l1)
	}
	m.T0[19320] = func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
		return m.Env.X_ZN9googlesql9functions27StartsWithUtf8WithCollationERKNS_17GoogleSqlCollatorENSt3__217basic_string_viewIcNS4_11char_traitsIcEEEES8_PbPN4absl12lts_202601076StatusE(m, l0, l1, l2, l3, l4)
	}
	m.T0[19321] = func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
		return m.Env.X_ZN9googlesql9functions25EndsWithUtf8WithCollationERKNS_17GoogleSqlCollatorENSt3__217basic_string_viewIcNS4_11char_traitsIcEEEES8_PbPN4absl12lts_202601076StatusE(m, l0, l1, l2, l3, l4)
	}
}
func initData_0(m *base.Module) {
	copy(m.Memory[33554432:], wasm2goData_data_bin[0:4618950])
	copy(m.Memory[38175120:], wasm2goData_data_bin[4618950:5833083])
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
	Fn53(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn54(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn55(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn80(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn82(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn83(m)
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
	packed = Fn56(m, l0, l1)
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
	packed = Fn77(m, l0, l1)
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
	packed = Fn78(m, l0, l1)
	return
}
func Inv_0_3(m *base.Module, l0, l1 int32) (packed int64, err error) {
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
	packed = Fn79(m, l0, l1)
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
}

//go:embed data.bin
var wasm2goData_data_bin []byte
