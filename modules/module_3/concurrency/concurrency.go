package concurrency

// DoubleValuesConcurrently processes each value in the input slice
// using a separate goroutine.
//
// Requirements:
// - Start one goroutine for each input value.
// - Each goroutine must calculate twice its input value.
// - Use a channel to collect the results.
// - Preserve the original order of the input values in the returned slice.
// - Do not modify the input slice.
// - Return an initialized empty slice when the input is nil or empty.
// - Ensure that all started goroutines can complete.
// - Do not rely on the order in which goroutines finish.
func DoubleValuesConcurrently(values []int) []int {
	if len(values) == 0 {
		return []int{}
	}

	type indexedResult struct {
		index int
		value int
	}

	resultsCh := make(chan indexedResult, len(values))

	for i, v := range values {
		go func(idx, val int) {
			resultsCh <- indexedResult{index: idx, value: val * 2}
		}(i, v)
	}

	results := make([]int, len(values))
	for range values {
		res := <-resultsCh
		results[res.index] = res.value
	}

	return results
}

// SumConcurrently calculates the sum of the supplied integer values
// using concurrent processing.
//
// Requirements:
// - Divide the input into independently processed portions.
// - Use goroutines to calculate partial sums.
// - Use a channel to collect the partial sums.
// - Return the combined sum of all input values.
// - Return zero when the input is nil or empty.
// - Ensure that all started goroutines complete.
// - Do not modify the input slice.
// - The result must be correct for positive, negative, and zero values.
func SumConcurrently(values []int) int {
	myvals := &values
	if len(*myvals) == 0 {
		return 0
	}

	numChunks := 4
	if len(*myvals) < numChunks {
		numChunks = len(*myvals)
	}

	partialSums := make(chan int, numChunks)
	chunkSize := (len(*myvals) + numChunks - 1) / numChunks
	launched := 0

	for start := 0; start < len(values); start += chunkSize {
		end := start + chunkSize
		if end > len(*myvals) {
			end = len(*myvals)
		}

		launched++
		go func(portion []int) {
			sum := 0
			for _, v := range portion {
				sum += v
			}
			partialSums <- sum
		}((*myvals)[start:end])
	}

	total := 0
	for i := 0; i < launched; i++ {
		total += <-partialSums
	}

	return total
}

// GenerateSequence produces a sequence of consecutive integers
// through a channel.
//
// Requirements:
// - Return a receive-only channel of integers.
// - Start a goroutine that sends the requested sequence.
// - The first value must equal start.
// - Send exactly count values.
// - Each subsequent value must increase by one.
// - Close the channel after all values have been sent.
// - If count is zero or negative, close the channel without sending values.
// - The caller must be able to receive all values using range.
// - Ensure the goroutine does not remain blocked after producing the sequence.
func GenerateSequence(start int, count int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for i := 0; i < count; i++ {
			ch <- start + i
		}
	}()

	return ch
}
