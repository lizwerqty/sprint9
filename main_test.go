package main

import "testing"

// Пишите тесты в этом файле
func TestGenerateRandomElementsSize(t *testing.T) {
	size := 10
	result := generateRandomElements(size)

	if len(result) != size {
		t.Errorf("expected length %d, got %d", size, len(result))
	}
}

func TestGenerateRandomElementsRange(t *testing.T) {
	res := generateRandomElements(10)
	for _, v := range res {
		if v < 1 || v > 1000 {
			t.Errorf("value out of range: %d", v)
		}
	}
}

func TestGenerateRandomElementsZeroSize(t *testing.T) {
	res := generateRandomElements(0)
	if len(res) != 0 {
		t.Errorf("expected empty slice, got %v", res)
	}
}

func TestMaximumEmpty(t *testing.T) {
	res := maximum([]int{})
	if res != 0 {
		t.Errorf("expected 0, got %d", res)
	}
}
func TestOneElement(t *testing.T) {
	res := maximum([]int{5})
	if res != 5 {
		t.Errorf("expected 5, got %d", res)
	}
}

func TestMultipleElements(t *testing.T) {
	res := maximum([]int{1, 55, 76, 3, -5, 8})
	if res != 76 {
		t.Errorf("expected 76, got %d", res)
	}
}

func TestSameElements(t *testing.T) {
	res := maximum([]int{44, 44, 44, 44, 44, 44, 44})
	if res != 44 {
		t.Errorf("expected 44, got %d", res)
	}
}

func TestNegativeElements(t *testing.T) {
	res := maximum([]int{-10, -100, -1, -4, -78})
	if res != -1 {
		t.Errorf("expected -1, got %d", res)
	}
}
