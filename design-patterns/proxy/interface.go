package main

type DataFetcher interface {
	Fetch(query string) string
}
