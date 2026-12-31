package vault

import (
	"errors"
	"runtime"
	"testing"
)

func TestRemember(t *testing.T) {
	dir, ctx := t.TempDir(), t.Context()
	v := open(t, dir, "")
	if err := v.Create(ctx, "a long password"); err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "x", "1", ""); err != nil {
		t.Fatal(err)
	}
	opens := func(minutes int) bool {
		again := open(t, dir, "")
		again.Recall(ctx, minutes)
		got, err := again.Get(ctx, "x")
		return err == nil && got == "1"
	}
	if opens(1) {
		t.Fatal("open without being remembered")
	}
	v.Remember(ctx, 0)
	if opens(1) {
		t.Error("0 minutes is never")
	}
	v.Remember(ctx, 1)
	if runtime.GOOS != "linux" || held(v.keyName(ctx), 60) == nil {
		t.Skip("no keyring here")
	}
	defer v.Forget(ctx)
	if !opens(1) || opens(0) {
		t.Error("it should be remembered, unless the setting says no")
	}
	// A program that goes on closes it too, when its time ends.
	long := open(t, dir, "")
	long.Recall(ctx, 1)
	if !long.IsOpen() {
		t.Error("it should be open")
	}
	drop(v.keyName(ctx))
	if long.Recall(ctx, 1); long.IsOpen() {
		t.Error("it is not remembered anymore, and stayed open")
	}
	v.Remember(ctx, 1)
	old := v.keyName(ctx)
	if err := v.ChangePassword(ctx, "another password"); err != nil {
		t.Fatal(err)
	}
	if opens(1) {
		t.Error("a new master password has to be asked")
	}
	drop(old)
	// Closed here, no terminal has it either, and the password opens it again.
	v.Remember(ctx, 1)
	if err := v.Close(ctx); err != nil || v.IsOpen() || opens(1) {
		t.Errorf("it was closed: %v", err)
	}
	if _, err := v.Get(ctx, "x"); !errors.Is(err, ErrLocked) {
		t.Errorf("closed, it gave a secret: %v", err)
	}
	if err := v.Open(ctx, "another password"); err != nil {
		t.Fatal(err)
	}
	v.Remember(ctx, 1)
	v.Forget(ctx)
	if opens(1) {
		t.Error("it was closed")
	}
}
