// Janis Vucens 251RDC065
// Resources used: https://go.dev/tour/, chatgpt: https://chatgpt.com/uc/6b1d2603-88a0-83ea-8175-2e6ecf73fd9a

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)
// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Janis"
	StudentSurname = "Vucens"
	StudentID      = "251RDC065"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// used https://go.dev/tour/
func ChunkCount(n int) int {
	// TODO
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// used https://go.dev/tour/
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// used https://go.dev/tour/
func MergeTwo(a, b []int) []int {
	// TODO
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	return append(result, b[j:]...)
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// used https://go.dev/tour/
func MergeAll(chunks [][]int) []int {
	// TODO
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i+1 < len(chunks); i += 2 {
			next = append(next, MergeTwo(chunks[i], chunks[i+1]))
		}
		if len(chunks)%2 == 1 {
			next = append(next, chunks[len(chunks)-1])
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// used https://go.dev/tour/ and used chatgpt to understand logic, correct syntax
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// used https://go.dev/tour/
func ConcurrentSort(nums []int) []int {
	// TODO
	data := make([]int, len(nums))
	copy(data, nums)

	chunks := SplitChunks(data, ChunkCount(len(data)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// used chatgpt to understand logic, correct syntax
func ParseNumbers(text string) ([]int, error) {
	// TODO
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
