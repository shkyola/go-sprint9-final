package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(10)

	if len(data) != 10 {
		t.Errorf("Ожидали 10 элементов, получили %d", len(data))
	}

	for _, number := range data {
		if number <= 0 {
			t.Errorf("Число должно быть положительным, получили %d", number)
		}
	}

	empty := generateRandomElements(0)
	if len(empty) != 0 {
		t.Errorf("Ожидали пустой срез, получили %d элементов", len(empty))
	}
}

func TestMaximum(t *testing.T) {
	data := []int{5, 12, 3, 25, 8}

	result := maximum(data)
	if result != 25 {
		t.Errorf("Ожидали 25, получили %d", result)
	}

	empty := maximum([]int{})
	if empty != 0 {
		t.Errorf("Ожидали 0 для пустого среза, получили %d", empty)
	}

	if maximum([]int{7}) != 7 {
		t.Error("Неверный результат для среза из одного элемента")
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{5, 12, 3, 25, 8, 41, 7, 19, 2, 30}

	result := maxChunks(data)
	if result != 41 {
		t.Errorf("Ожидали 41, получили %d", result)
	}

	empty := maxChunks([]int{})
	if empty != 0 {
		t.Errorf("Ожидали 0 для пустого среза, получили %d", empty)
	}
}
