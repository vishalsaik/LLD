package main

import "fmt"

type NavigatorProcessor struct {
	strategy RouteInterface
}

func (n *NavigatorProcessor) SetStrategy(s RouteInterface) {
	n.strategy = s
}
func (n *NavigatorProcessor) Process(from, to string) {
	if n.strategy == nil {
		fmt.Println("no strategy set")
		return
	}
	n.strategy.BuildRoute(from, to)
}
