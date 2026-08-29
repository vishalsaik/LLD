package main

func main() {
	var fetcher DataFetcher = NewCachingProxy()
	fetcher.Fetch("users:42") // cache miss -> hits RealDataFetcher, caches result
	fetcher.Fetch("users:42") // cache hit -> RealDataFetcher never touched
}
