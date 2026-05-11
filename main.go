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
	// ваш код здесь
	if size == 0 {
		return nil
	}
	slice := make([]int, size)
	x := rand.NewSource(time.Now().Unix())
	rd := rand.New(x)
	for i := 0; i < size; i++ {
		slice[i] = rd.Intn(1000) + 1
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if !(len(data) > 0) {
		return 0
	}
	max := data[0]
	for _, x := range data {
		if x > max {
			max = x
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	l := len(data)
	if !(l >= CHUNKS) {
		return maximum(data)
	}
	var wg sync.WaitGroup
	slicesMaxFromChuncks := make([]int, CHUNKS)
	x := l / CHUNKS
	ch := x
	st := 0
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		if i == CHUNKS-1 {
			ch = l
		}
		go func(ind, start, end int) {
			defer wg.Done()
			y := maximum(data[start:end])
			slicesMaxFromChuncks[ind] = y
		}(i, st, ch)
		st = ch
		ch += x
	}
	wg.Wait()
	return maximum(slicesMaxFromChuncks)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	sl := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	t := time.Now()
	max := maximum(sl)
	elapsed := time.Since(t).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	t = time.Now()
	max = maxChunks(sl)
	elapsed = time.Since(t).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
