package singleinstance

import (
	"errors"
	"testing"
)

func TestAcquire_Success(t *testing.T) {
	release, err := Acquire(t.TempDir())
	if err != nil {
		t.Fatalf("Acquire() failed on first call: %v", err)
	}
	defer release()
}

func TestAcquire_DoubleAcquireFails(t *testing.T) {
	dir := t.TempDir()
	release, err := Acquire(dir)
	if err != nil {
		t.Fatalf("first Acquire() failed: %v", err)
	}
	defer release()

	_, err2 := Acquire(dir)
	if !errors.Is(err2, ErrAlreadyRunning) {
		t.Errorf("second Acquire() should report ErrAlreadyRunning, got %v", err2)
	}
}

func TestAcquire_ReleaseThenReacquire(t *testing.T) {
	dir := t.TempDir()
	release, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	release()

	release2, err2 := Acquire(dir)
	if err2 != nil {
		t.Fatalf("re-acquire after release failed: %v", err2)
	}
	defer release2()
}

func TestAcquireSupervisor_IndependentOfInstanceLock(t *testing.T) {
	dir := t.TempDir()
	release_app, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release_app()

	// The supervisor and the app it starts each hold their own lock.
	release_sup, err := AcquireSupervisor(dir)
	if err != nil {
		t.Fatalf("AcquireSupervisor() while the app lock is held: %v", err)
	}
	defer release_sup()

	if _, err := AcquireSupervisor(dir); !errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("second AcquireSupervisor() = %v, want ErrAlreadyRunning", err)
	}
}

func TestAcquireSupervisor_ReleaseThenReacquire(t *testing.T) {
	dir := t.TempDir()
	release, err := AcquireSupervisor(dir)
	if err != nil {
		t.Fatal(err)
	}
	release()
	release2, err := AcquireSupervisor(dir)
	if err != nil {
		t.Fatalf("re-acquire after release failed: %v", err)
	}
	release2()
}
