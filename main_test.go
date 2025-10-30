package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size zero", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("Ожидался пустой слайс, получено: %v", result)
		}
	})

	t.Run("size positive", func(t *testing.T) {
		size := 5
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Ожидался слайс длины %d, получено: %d", size, len(result))
		}
		for _, v := range result {
			if v < 0 {
				t.Errorf("Все числа должны быть положительными, найдено: %d", v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		result := maximum([]int{})
		expected := 0
		if result != expected {
			t.Errorf("Для пустого слайса ожидался %d, получено: %d", expected, result)
		}
	})

	t.Run("one element", func(t *testing.T) {
		result := maximum([]int{42})
		expected := 42
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})

	t.Run("multiple elements", func(t *testing.T) {
		result := maximum([]int{1, 5, 3, 9, 2})
		expected := 9
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})

	t.Run("all same", func(t *testing.T) {
		result := maximum([]int{7, 7, 7, 7})
		expected := 7
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		result := maxChunks([]int{})
		expected := 0
		if result != expected {
			t.Errorf("Для пустого слайса ожидался %d, получено: %d", expected, result)
		}
	})

	t.Run("one element", func(t *testing.T) {
		result := maxChunks([]int{42})
		expected := 42
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})

	t.Run("small slice", func(t *testing.T) {
		result := maxChunks([]int{1, 5, 3, 9, 2})
		expected := 9
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})

	t.Run("large slice", func(t *testing.T) {
		data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		result := maxChunks(data)
		expected := 10
		if result != expected {
			t.Errorf("Ожидалось %d, получено: %d", expected, result)
		}
	})
}
