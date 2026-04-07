package calc

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Fatalf("Add(2, 3) = %d, want %d", got, want)
	}
}

func TestSubtract(t *testing.T) {
	got := Subtract(9, 4)
	want := 5
	if got != want {
		t.Fatalf("Subtract(9, 4) = %d, want %d", got, want)
	}
}

func TestMultiply(t *testing.T) {
	got := Multiply(4, 5)
	want := 20
	if got != want {
		t.Fatalf("Multiply(4, 5) = %d, want %d", got, want)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(20, 4)
	if err != nil {
		t.Fatalf("Divide(20, 4) returned unexpected error: %v", err)
	}
	want := 5
	if got != want {
		t.Fatalf("Divide(20, 4) = %d, want %d", got, want)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)
	if err == nil {
		t.Fatal("Divide(10, 0) expected an error, got nil")
	}
}

func TestIsEven(t *testing.T) {
	if !IsEven(12) {
		t.Fatal("IsEven(12) = false, want true")
	}
	if IsEven(7) {
		t.Fatal("IsEven(7) = true, want false")
	}
}

func TestCalculateAdd(t *testing.T) {
	got, err := Calculate("add", 7, 8)
	if err != nil {
		t.Fatalf("Calculate(add, 7, 8) returned unexpected error: %v", err)
	}
	want := 15
	if got != want {
		t.Fatalf("Calculate(add, 7, 8) = %d, want %d", got, want)
	}
}

func TestCalculateUnknownOperation(t *testing.T) {
	_, err := Calculate("mod", 9, 4)
	if err == nil {
		t.Fatal("Calculate(mod, 9, 4) expected an error, got nil")
	}
}
