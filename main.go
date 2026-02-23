package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	s := make([]int, size)

	for i := 0; i < size; i++ {
		s[i] = rand.Intn(1000) + 1
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	l := len(data)
	if l == 0 {
		return 0
	}
	partSize := (l + CHUNKS - 1) / CHUNKS
	sliceMax := make([]int, CHUNKS)

	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		start := i * partSize
		end := start + partSize
		if end > l {
			end = l
		}
		go func(i, start, end int) {
			defer wg.Done()
			max := maximum(data[start:end])
			sliceMax[i] = max
		}(i, start, end)
	}
	wg.Wait()
	return maximum(sliceMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	s := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(s)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(s)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
