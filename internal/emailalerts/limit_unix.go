//go:build unix

package emailalerts

import "syscall"

// limitMemory impede um leitor ruim de gastar a memória da máquina: passou, o processo do teste cai.
func limitMemory() {
	const max = 256 << 20
	_ = syscall.Setrlimit(syscall.RLIMIT_DATA, &syscall.Rlimit{Cur: max, Max: max})
}
