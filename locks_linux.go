//go:build linux

package main

import (
	"fmt"
	"os"
	"syscall"
)

// blockedLocks: los procesos que esperan un bloqueo de archivo ahora mismo.
func blockedLocks() map[int]lockWait {
	b, err := os.ReadFile("/proc/locks")
	if err != nil {
		return nil
	}
	return parseLocks(string(b))
}

// lockedFile: entre los archivos abiertos de pid, el que tiene ese inodo.
func lockedFile(pid int, ino uint64) string {
	dir := fmt.Sprintf("/proc/%d/fd", pid)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		fd := dir + "/" + e.Name()
		fi, err := os.Stat(fd)
		if err != nil {
			continue
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Ino == ino {
			if path, err := os.Readlink(fd); err == nil {
				return path
			}
		}
	}
	return ""
}
