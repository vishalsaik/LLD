package main

type RouteInterface interface {
	BuildRoute(from, to string)
}
