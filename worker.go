package main

import (
	// "fmt"
	"sync"
)

// uncomment the lines if you want to see the worker logs
func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		// fmt.Printf("[Worker %d] Started Job %d (%s)\n", id, job.ID, job.Url)
		wordCount, err := fetch(job.Url)
		// fmt.Printf("[Worker %d] Finished Job %d\n", id, job.ID)
		results <- Result{
			ID:        job.ID,
			Url:       job.Url,
			WordCount: wordCount,
			Err:       err,
		}
	}
	// fmt.Printf("[Worker %d] No more jobs. Exiting...\n", id)
}
