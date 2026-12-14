package main

import (
	"fmt"
	"math/rand"
	"sync"
)

const (
	StartRound = iota
	Push
	EndRound
	Stop
)

type Message struct {
	Type int
}

type Report struct {
	infected bool
	sent     int
}

type Node struct {
	id       int
	infected bool
	pending  bool
	inbox    chan Message
}

func run(nd *Node, nodes []Node, adj [][]int, reports chan<- Report, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range nd.inbox {
		switch msg.Type {
		case StartRound:
			sent := 0
			if nd.infected && len(adj[nd.id]) > 0 {
				j := adj[nd.id][rand.Intn(len(adj[nd.id]))]
				nodes[j].inbox <- Message{Type: Push}
				sent = 1
			}
			reports <- Report{sent: sent}

		case Push:
			nd.pending = true

		case EndRound:
			if nd.pending {
				nd.infected = true
				nd.pending = false
			}
			reports <- Report{infected: nd.infected}

		case Stop:
			return
		}
	}
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	nodes := make([]Node, n)
	for i := range nodes {
		nodes[i] = Node{id: i, inbox: make(chan Message, n)}
	}
	nodes[s].infected = true

	reports := make(chan Report, n)

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go run(&nodes[i], nodes, adj, reports, &wg)
	}

	rounds := 0
	totalMessages := 0
	infectedCount := 1

	for infectedCount < n {
		rounds++

		for i := range nodes {
			nodes[i].inbox <- Message{Type: StartRound}
		}
		for i := 0; i < n; i++ {
			r := <-reports
			totalMessages += r.sent
		}

		for i := range nodes {
			nodes[i].inbox <- Message{Type: EndRound}
		}
		infectedCount = 0
		for i := 0; i < n; i++ {
			r := <-reports
			if r.infected {
				infectedCount++
			}
		}
	}

	for i := range nodes {
		nodes[i].inbox <- Message{Type: Stop}
	}
	wg.Wait()

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}
