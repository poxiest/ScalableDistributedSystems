package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

const roundTrips = 1000000

func runPingPong() time.Duration {
	var wg sync.WaitGroup
	wg.Add(2)
	// Create two unbuffered channels for the back-and-forth communication.
	ping := make(chan struct{})
	pong := make(chan struct{})
	start := time.Now()

	// Goroutine 1: Pinger
	go func() {
		defer wg.Done()
		for i := 0; i < roundTrips; i++ {
			ping <- struct{}{} // Send a ping
			<-pong             // Wait for a pong
		}
	}()

	// Goroutine 2: Ponger
	go func() {
		defer wg.Done()
		for i := 0; i < roundTrips; i++ {
			<-ping             // Wait for a ping
			pong <- struct{}{} // Send a pong
		}
	}()

	wg.Wait()
	return time.Since(start)
}

func compute(n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		sum += i * i
	}
	return sum
}

func computeHeavy() {
	numTasks := 100
	workSize := 1000000

	// Test 1: Sequential (single core)
	runtime.GOMAXPROCS(1)
	start := time.Now()
	for i := 0; i < numTasks; i++ {
		compute(workSize)
	}
	seqTime := time.Since(start)
	fmt.Printf("Single OS Thread (GOMAXPROCS=1): %v\n", seqTime)

	// Test 2: Parallel with multiple cores
	runtime.GOMAXPROCS(runtime.NumCPU())
	start = time.Now()

	var wg sync.WaitGroup
	wg.Add(numTasks)

	for i := 0; i < numTasks; i++ {
		go func() {
			defer wg.Done()
			compute(workSize)
		}()
	}

	wg.Wait()
	parallelTime := time.Since(start)
	fmt.Printf("Multiple OS Threads (GOMAXPROCS=%d): %v\n", runtime.NumCPU(), parallelTime)
}

func main() {
	fmt.Printf("---- Example of Communication-Heavy workload ----\n")
	// Experiment 1: Restricted to a single OS thread
	runtime.GOMAXPROCS(1)
	durationSingleThread := runPingPong()
	// Each round trip involves two context switches (ping, then pong).
	avgSwitchSingle := durationSingleThread / (2 * roundTrips)
	fmt.Printf("Single OS Thread:\n")
	fmt.Printf("Total duration for %d round-trips: %v\n", roundTrips, durationSingleThread)
	fmt.Printf("Average context switch time: %v\n\n", avgSwitchSingle)

	// Experiment 2: Using all available OS threads
	runtime.GOMAXPROCS(runtime.NumCPU())
	durationMultiThread := runPingPong()
	avgSwitchMulti := durationMultiThread / (2 * roundTrips)
	fmt.Printf("Multiple OS Threads\n")
	fmt.Printf("Total duration for %d round-trips: %v\n", roundTrips, durationMultiThread)
	fmt.Printf("Average context switch time: %v\n\n", avgSwitchMulti)

	fmt.Printf("---- Example of Computation-Heavy workload ----\n")
	computeHeavy()
}
