package main

import (
	"bytes"
	"image/png"
	"testing"
)

// The tray library on some platforms does not validate the PNG; decode it
// here so a corrupt embedded icon fails the build instead of shipping.
func TestDefaultTrayIconDecodes(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(defaultTrayIcon()))
	if err != nil {
		t.Fatalf("defaultTrayIcon is not a valid PNG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
		t.Fatalf("defaultTrayIcon is %dx%d, want 64x64", b.Dx(), b.Dy())
	}
}
