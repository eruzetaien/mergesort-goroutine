package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))

	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func mergeSortSingle(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	left := mergeSortSingle(arr[:mid])
	right := mergeSortSingle(arr[mid:])
	return merge(left, right)
}

func mergeSortConcurrent(arr []int, depth int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2

	// If no more parallel depth allowed → fallback to sequential
	if depth <= 0 {
		left := mergeSortSingle(arr[:mid])
		right := mergeSortSingle(arr[mid:])
		return merge(left, right)
	}

	var left, right []int
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		left = mergeSortConcurrent(arr[:mid], depth-1)
	}()

	go func() {
		defer wg.Done()
		right = mergeSortConcurrent(arr[mid:], depth-1)
	}()

	wg.Wait()
	return merge(left, right)
}

func generateRandomSlice(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = rand.Intn(n)
	}
	return s
}

func isSorted(arr []int) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] {
			return false
		}
	}
	return true
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	cores := runtime.NumCPU()
	size := 2_000_000

	fmt.Println("Array size:", size)
	fmt.Println("CPU cores:", cores)

	data := generateRandomSlice(size)
	dataCopy := make([]int, len(data))
	copy(dataCopy, data)

	//  ==== Single
	fmt.Println("Array Sorted:", isSorted(data))
	start := time.Now()
	sortedSingle := mergeSortSingle(data)
	singleTime := time.Since(start)

	fmt.Println("Single-threaded:", singleTime)
	fmt.Println("Array Sorted:", isSorted(sortedSingle))

	// ==== Concurrent
	fmt.Println("Array Sorted:", isSorted(dataCopy))
	start = time.Now()

	// Depth limit based on CPU cores
	sortedConcurrent := mergeSortConcurrent(dataCopy, cores)

	concurrentTime := time.Since(start)

	fmt.Println("Multi-threaded:", concurrentTime)
	fmt.Println("Array Sorted:", isSorted(sortedConcurrent))
}
