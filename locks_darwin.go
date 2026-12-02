//go:build darwin

package main

// macOS no tiene /proc/locks: la espera de un bloqueo queda como "esperando".
func blockedLocks() map[int]lockWait { return nil }

func lockedFile(pid int, ino uint64) string { return "" }
