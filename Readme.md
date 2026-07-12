# Basic Concurrent Web Crawler

A small Go program that fetches a list of URLs concurrently and counts the number of words in each page response.

## What it does

- Builds a fixed list of URLs in `main.go`
- Sends jobs to a pool of 50 workers
- Fetches each page with `http.Get`
- Counts the words in the response body
- Prints per-job results plus success and failure totals

## Requirements

- Go 1.26.5 or newer

## Run

```bash
go run .
```

## Project Structure

- `main.go` - creates jobs, starts workers, and prints results
- `worker.go` - worker implementation
- `fetch.go` - HTTP fetch and word-count logic
- `types.go` - shared job and result types

## Notes

- The URL list is currently hardcoded in `main.go`.
- Some sites may return errors or inconsistent content depending on network conditions and remote server behavior.
