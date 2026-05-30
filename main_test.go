package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return strings.TrimSpace(buf.String())
}

func TestHello(t *testing.T) {
	output := captureStdout(func() {
		hello("Greetings", "Siu Yin")
	})

	expected := "Greetings Siu Yin"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}

func TestGoodbye(t *testing.T) {
	output := captureStdout(func() {
		goodbye("Goodbye", "Siu Yin")
	})

	expected := "Goodbye Siu Yin"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}

func TestMainFunc(t *testing.T) {
	output := captureStdout(main)

	// main prints hello, goodbye, and math examples
	expected := "Greetings Siu Yin\nGoodbye Siu Yin\n2 + 3 = 5\n5 - 3 = 2"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}
