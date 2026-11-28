package main

import (
	"fmt"
	"sync"
)

const (
	Read = iota
	ReadResp
	Write
	Update
	Ack
	Done
	Sync
	Stop
)

type Message struct {
	Type  int
	Value int
	From  int
}

type Node struct {
	id    int
	x     int
	inbox chan Message
}

func run(nd *Node, nodes []Node, client chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	acks := 0
	for msg := range nd.inbox {
		switch msg.Type {
		case Read:
			client <- Message{Type: ReadResp, Value: nd.x}

		case Write:
			nd.x = msg.Value
			client <- Message{Type: Done}

		case Sync:
			acks = 0
			if len(nodes) == 1 {
				client <- Message{Type: Done}
				continue
			}
			for i := range nodes {
				if i != nd.id {
					nodes[i].inbox <- Message{Type: Update, Value: nd.x, From: nd.id}
				}
			}

		case Update:
			nd.x = msg.Value
			nodes[msg.From].inbox <- Message{Type: Ack}

		case Ack:
			acks++
			if acks == len(nodes)-1 {
				client <- Message{Type: Done}
			}

		case Stop:
			return
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	type op struct {
		kind string
		id   int
		val  int
	}
	ops := make([]op, m)
	for i := range ops {
		fmt.Scan(&ops[i].kind)
		switch ops[i].kind {
		case "R":
			fmt.Scan(&ops[i].id)
		case "W":
			fmt.Scan(&ops[i].id, &ops[i].val)
		}
	}

	nodes := make([]Node, n)
	for i := range nodes {
		nodes[i] = Node{id: i, inbox: make(chan Message, n+2)}
	}
	client := make(chan Message, 1)

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go run(&nodes[i], nodes, client, &wg)
	}

	primary := 0
	for _, o := range ops {
		switch o.kind {
		case "R":
			nodes[o.id].inbox <- Message{Type: Read}
			fmt.Println((<-client).Value)

		case "W":
			primary = o.id
			nodes[primary].inbox <- Message{Type: Write, Value: o.val}
			<-client

		case "SYNC":
			nodes[primary].inbox <- Message{Type: Sync}
			<-client
		}
	}

	for i := range nodes {
		nodes[i].inbox <- Message{Type: Stop}
	}
	wg.Wait()
}
