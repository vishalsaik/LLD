package main

import "fmt"

type CachingProxy struct {
	RealFetcher *RealFetcher
	cache       map[string]string
}

func NewCachingProxy() *CachingProxy {
	return &CachingProxy{cache: make(map[string]string)}
}

func (p *CachingProxy) Fetch(query string) string {
	if cached, ok := p.cache[query]; ok {
		fmt.Println("Cached value returning")
		return cached // real fetcher never touched on a cache hit
	}
	if p.RealFetcher == nil {
		p.RealFetcher = &RealFetcher{} // lazy — "virtual proxy": created on first real need
	}
	result := p.RealFetcher.Fetch(query)
	p.cache[query] = result
	return result
}
