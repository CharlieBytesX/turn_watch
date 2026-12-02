package main

import (
	"strings"
	"testing"
)

func TestParseLocks(t *testing.T) {
	text := `1: POSIX  ADVISORY  READ 787135 00:1e:12053 1073741826 1073742335
83: FLOCK  ADVISORY  WRITE 874925 00:1e:10001967 0 EOF
83: -> FLOCK  ADVISORY  WRITE 879241 00:1e:10001967 0 EOF
83:  -> FLOCK  ADVISORY  WRITE 879563 00:1e:10001967 0 EOF
84: FLOCK  ADVISORY  WRITE 10 00:1e:5 0 EOF
`
	got := parseLocks(text)
	if len(got) != 2 {
		t.Fatalf("esperan 2, salieron %d: %v", len(got), got)
	}
	for _, pid := range []int{879241, 879563} {
		w := got[pid]
		if w.holder != 874925 || w.ino != 10001967 {
			t.Errorf("pid %d: %+v", pid, w)
		}
	}
	if _, ok := got[874925]; ok {
		t.Error("quien tiene el bloqueo no espera")
	}
}

func TestLockPhase(t *testing.T) {
	phase, detail := lockPhase(lockWait{file: "/x/nova-target/debug/.cargo-build-lock"}, "Nova ⎇ fix-456")
	if phase != "esperando el target compartido (lo tiene Nova ⎇ fix-456)" {
		t.Errorf("fase: %q", phase)
	}
	if !strings.Contains(detail, "/x/nova-target") || !strings.Contains(detail, "CARGO_TARGET_DIR") {
		t.Errorf("detalle: %q", detail)
	}
	phase, _ = lockPhase(lockWait{file: "/h/.cargo/.package-cache"}, "")
	if phase != "esperando el caché de paquetes de cargo" {
		t.Errorf("fase: %q", phase)
	}
}

func TestBuildScriptCrate(t *testing.T) {
	for path, want := range map[string]string{
		"/t/debug/build/serde-1a2b3c/build-script-build":                   "serde",
		"/t/debug/build/demo_a/766201ab8a65819c/out/build_script_build":    "demo_a",
		"/t/debug/build/aws-lc-sys/3933/out/build_script_build.kache-real": "aws-lc-sys",
	} {
		if got := buildScriptCrate(path); got != want {
			t.Errorf("%s: %q, quería %q", path, got, want)
		}
	}
	for comm, want := range map[string]bool{"build-script-bu": true, "build_script_bu": true, "rustc": false} {
		if got := isBuildScript(&proc{comm: comm}); got != want {
			t.Errorf("%s: %v", comm, got)
		}
	}
}
