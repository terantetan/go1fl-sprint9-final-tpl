package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 1000} {
		data := generateRandomElements(size)
		if len(data) != max(0, size) {
			t.Errorf("generateRandomElements(%d): длина %d", size, len(data))
		}
		for index, value := range data {
			if value <= 0 {
				t.Fatalf("data[%d] = %d, ожидалось положительное число", index, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{7}, 7},
		{"отрицательные числа", []int{-8, -3, -5}, -3},
		{"повтор максимума", []int{2, 8, 8, 1}, 8},
		{"максимум в начале", []int{9, 7, 6, 5, 4, 3, 2, 1}, 9},
		{"максимум в середине", []int{1, 2, 3, 4, 15, 6, 7, 8}, 15},
		{"максимум в остатке", []int{1, 2, 3, 4, 5, 6, 7, 8, 20}, 20},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Errorf("maximum() = %d, ожидалось %d", got, test.want)
			}
			if got := maxChunks(test.data); got != test.want {
				t.Errorf("maxChunks() = %d, ожидалось %d", got, test.want)
			}
		})
	}
}
