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

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for index := range data {
		data[index] = rand.Intn(size) + 1
	}
	return data
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	largest := data[0]
	for _, value := range data[1:] {
		if value > largest {
			largest = value
		}
	}
	return largest
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	count := min(CHUNKS, len(data))
	chunkSize := len(data) / count
	maxima := make([]int, count)
	var workers sync.WaitGroup
	workers.Add(count)
	for index := range count {
		start := index * chunkSize
		end := start + chunkSize
		if index == count-1 {
			end = len(data)
		}

		go func(chunk []int, position int) {
			defer workers.Done()
			maxima[position] = maximum(chunk)
		}(data[start:end], index)
	}
	workers.Wait()
	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	start := time.Now()
	sequential := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Последовательный поиск: максимум %d, время %d мкс\n", sequential, elapsed)

	start = time.Now()
	parallel := maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Параллельный поиск (%d горутин): максимум %d, время %d мкс\n", CHUNKS, parallel, elapsed)
}
