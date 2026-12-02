package main

// Bloqueos de archivo: una compilación parada a 0 núcleos casi nunca espera al
// índice de crates. Lo normal es que espere el flock de otro cargo: el de la
// carpeta target (.cargo-build-lock), cuando varios worktrees comparten
// CARGO_TARGET_DIR, o el del caché de paquetes de CARGO_HOME.

import (
	"path/filepath"
	"strconv"
	"strings"
)

// lockWait: un proceso espera un bloqueo que tiene otro.
type lockWait struct {
	ino    uint64
	holder int    // pid que lo tiene (0: no se sabe)
	file   string // ruta del archivo bloqueado ("" si no se pudo resolver)
}

// parseLocks lee el formato de /proc/locks y devuelve, por pid que espera, qué
// bloqueo espera y quién lo tiene. Las líneas "->" son las que esperan; la línea
// sin flecha con el mismo número es la que lo tiene.
//
//	83: FLOCK  ADVISORY  WRITE 874925 00:1e:10001967 0 EOF
//	83: -> FLOCK  ADVISORY  WRITE 879241 00:1e:10001967 0 EOF
func parseLocks(text string) map[int]lockWait {
	holders := map[string]int{}
	type waiter struct {
		id  string
		pid int
		ino uint64
	}
	var waiters []waiter
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		id := strings.TrimSuffix(f[0], ":")
		waiting := f[1] == "->"
		if waiting {
			f = f[1:]
		}
		if len(f) < 6 {
			continue
		}
		pid, err := strconv.Atoi(f[4])
		if err != nil {
			continue
		}
		parts := strings.Split(f[5], ":")
		ino, err := strconv.ParseUint(parts[len(parts)-1], 10, 64)
		if err != nil {
			continue
		}
		if waiting {
			waiters = append(waiters, waiter{id, pid, ino})
		} else if _, ok := holders[id]; !ok {
			holders[id] = pid
		}
	}
	out := map[int]lockWait{}
	for _, w := range waiters {
		out[w.pid] = lockWait{ino: w.ino, holder: holders[w.id]}
	}
	return out
}

// lockPhase: la frase y el detalle de una compilación que espera un bloqueo.
// holder es el nombre de quien lo tiene ("" si no se sabe).
func lockPhase(w lockWait, holder string) (string, string) {
	by := ""
	if holder != "" {
		by = " (lo tiene " + holder + ")"
	}
	switch base := filepath.Base(w.file); base {
	case ".cargo-build-lock", ".cargo-lock", ".cargo-artifact-lock":
		// <target>/<perfil>/.cargo-lock: el target es dos niveles arriba.
		target := tildePath(filepath.Dir(filepath.Dir(w.file)))
		detail := "carpeta target compartida: " + target
		if holder != "" {
			detail += " · la usa " + holder
		}
		return "esperando el target compartido" + by, detail + " · con CARGO_TARGET_DIR propio irían en paralelo"
	case ".package-cache", ".package-cache-mutate", ".global-cache":
		return "esperando el caché de paquetes de cargo" + by, "bloqueo de " + tildePath(w.file) + ": otro cargo descarga o actualiza el índice"
	case ".", "":
		return "esperando un bloqueo de archivo" + by, ""
	default:
		return "esperando el bloqueo de " + base + by, "bloqueo de " + tildePath(w.file)
	}
}
