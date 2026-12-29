package base

// NativeHandler borrows the current memory only for the synchronous import.
type NativeHandler func([]byte, uint32) int32

func (f NativeHandler) Invoke(m *Module, frame int32) int32 {
	if f == nil {
		return -1
	}
	return f(m.Memory[:len(m.Memory):len(m.Memory)], uint32(frame))
}

func (m *Module) SetNativeHandler(f func([]byte, uint32) int32) {
	m.Gphp = NativeHandler(f)
}
