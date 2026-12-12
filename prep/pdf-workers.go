package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

type PDFResult struct {
	filename string
	bytesOut int
	error    error
}

func workOn(job string) PDFResult {
	fmt.Printf("start: %s\n", job)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("finish: %s\n", job)
	return PDFResult{job, rand.Int(), nil}
}

func main() {
	numWorkers := flag.Int("w", runtime.NumCPU()*2, "number of workers")
	flag.Parse()
	filenames := flag.Args()
	if len(filenames) < 1 {
		log.Fatalln("No input, aborting.")
	}
	jobs := make(chan string, *numWorkers)
	results := make(chan PDFResult, len(filenames))
	workers := new(sync.WaitGroup)
	for range *numWorkers {
		/*
		* workers.Go is shorthand for running:
		* workers.Add(1)
		* go func() {
		*   defer workers.Done()
		*   ...
		* }()
		*
		 */
		workers.Go(func() {
			for job := range jobs {
				results <- workOn(job)
			}
		})
	}
	go func() {
		defer close(jobs)
		for _, filename := range filenames {
			jobs <- filename
		}
	}()

	go func() {
		workers.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println(result.filename, result.bytesOut)
	}
	fmt.Println("ok!")
}
