// Emma Fazilleau 260ADB193
// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4. (grade 4)

// ressources : 
// go slice : https://www.youtube.com/watch?v=pdvJVbUnMjc
// complete go explanation : https://www.youtube.com/watch?v=un6ZyFkqFKo
// chat gpt : https://chatgpt.com/share/6b1f96ae-a558-83ed-8631-b91c3bc72031
// I used chat gpt to sum up the assignement, explain and give me ideas to start the code


package main

const (
	StudentName    = "Emma"
	StudentSurname = "Fazilleau"
	StudentID      = "260ADB193"
)

func ChunkCount(n int) int {
	
	k := 0      // we starts at 0
	for k*k < n {   // keep increasing k until k*k >= n
		k++
	}
	if k < 4 {   // never less than 4 chunks
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)

func SplitChunks(nums []int, k int) [][]int {
	
	result := make([][]int, 0, k) // list of chunks with some place for chunks
	base := len(nums) / k    // it's minimum size of every chunk
	extra := len(nums) % k 
	start := 0   // index where the next chunk begins
	for i := 0; i < k; i++ {   
		size := base   // starts with the minimum size
		if i < extra {    // the larger chunks come first
			size++  
		}
		result = append(result, nums[start:start+size])  // cut the chunk out of nums
		start += size   // we move where the next chunk begins
	}
	return result
}





// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// TODO
	return nil
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	return nil
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
