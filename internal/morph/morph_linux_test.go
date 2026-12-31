package morph

import (
	"syscall"
	"testing"
)

func TestNewReturnsAnErrorWithoutAddressSpace(t *testing.T) {
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_AS, &before); err != nil {
		t.Fatal(err)
	}
	limited := before
	limited.Cur = 8 << 30
	if err := syscall.Setrlimit(syscall.RLIMIT_AS, &limited); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_AS, &before); err != nil {
			t.Fatal(err)
		}
	}()
	if a, err := New(); err == nil {
		a.Close()
		t.Error("New succeeded, want an error")
	}
}
