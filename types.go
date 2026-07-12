package main

type Job struct {
	ID  int
	Url string
}

type Result struct {
	ID        int
	Url       string
	WordCount int
	Err       error
}
