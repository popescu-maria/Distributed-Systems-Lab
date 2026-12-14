package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
)

const eps = 1e-4

const (
	StartIter = iota
	Exchange
	Reply
	GetValue
	Stop
)

type Message struct {
	Type  int
	Value float64
	From  int
}

type Result struct {
	id int
	x  float64
}

type Node struct {
	id    int
	x     float64
	inbox chan Message
}

func run(nd *Node, nodes []Node, adj [][]int, done chan<- struct{}, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range nd.inbox {
		switch msg.Type {
		case StartIter:
			if len(adj[nd.id]) == 0 {
				done <- struct{}{}
				continue
			}
			j := adj[nd.id][rand.Intn(len(adj[nd.id]))]
			nodes[j].inbox <- Message{Type: Exchange, Value: nd.x, From: nd.id}

		case Exchange:
			avg := (nd.x + msg.Value) / 2
			nd.x = avg
			nodes[msg.From].inbox <- Message{Type: Reply, Value: avg}

		case Reply:
			nd.x = msg.Value
			done <- struct{}{}

		case GetValue:
			results <- Result{id: nd.id, x: nd.x}

		case Stop:
			return
		}
	}
}

func main() {
	var n, m, k int
	fmt.Scan(&n, &m, &k)

	values := make([]float64, n)
	for i := range values {
		fmt.Scan(&values[i])
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	nodes := make([]Node, n)
	for i := range nodes {
		nodes[i] = Node{id: i, x: values[i], inbox: make(chan Message, 4)}
	}

	done := make(chan struct{}, 1)
	results := make(chan Result, n)

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go run(&nodes[i], nodes, adj, done, results, &wg)
	}

	for t := 0; t < k; t++ {
		i := rand.Intn(n)
		nodes[i].inbox <- Message{Type: StartIter}
		<-done
	}

	for i := range nodes {
		nodes[i].inbox <- Message{Type: GetValue}
	}
	final := make([]float64, n)
	for i := 0; i < n; i++ {
		r := <-results
		final[r.id] = r.x
	}

	for i := range nodes {
		nodes[i].inbox <- Message{Type: Stop}
	}
	wg.Wait()

	lo, hi := final[0], final[0]
	for _, v := range final {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}

	if hi-lo <= eps {
		fmt.Printf("Consens: %.4f\n", final[0])
	} else {
		for i, v := range final {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", v)
		}
		fmt.Println()
	}
}
