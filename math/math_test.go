package math

import "testing"

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5
	if result != expected {
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}
}

func TestSub(t *testing.T) {
	result := Sub(5, 3)
	expected := 2
	if result != expected {
		t.Errorf("Sub(5, 3) = %d; want %d", result, expected)
	}
}
