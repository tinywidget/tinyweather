//go:build rk3566

package store

// Default is plain memory: the board has nothing else that there is a driver for.
// So the settings last until it is switched off.
func Default() Flash {
	m := new(memory)
	for n := range m {
		m.Write(n, nil)
	}
	return m
}

type memory [2][Size]byte

func (m *memory) Read(n int, p []byte) error {
	copy(p, m[n][:])
	return nil
}

func (m *memory) Write(n int, p []byte) error {
	for i := range m[n] {
		m[n][i] = 0xFF
	}
	copy(m[n][:], p)
	return nil
}
