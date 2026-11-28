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
	Stop
)

type Message struct {
	Type   int
	Value  int
	Origin int
}

type Node struct {
	id    int
	x     int
	inbox chan Message
}

func run(nd *Node, nodes []Node, client chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	acks := 0
	origin := 0
	for msg := range nd.inbox {
		switch msg.Type {
		case Read:
			client <- Message{Type: ReadResp, Value: nd.x}

		case Write:
			if nd.id != 0 {
				nodes[0].inbox <- Message{Type: Write, Value: msg.Value, Origin: nd.id}
			} else {
				nd.x = msg.Value
				origin = msg.Origin
				acks = 0
				if len(nodes) == 1 {
					nodes[origin].inbox <- Message{Type: Done}
				}
				for i := 1; i < len(nodes); i++ {
					nodes[i].inbox <- Message{Type: Update, Value: msg.Value}
				}
			}

		case Update:
			nd.x = msg.Value
			nodes[0].inbox <- Message{Type: Ack}

		case Ack:
			acks++
			if acks == len(nodes)-1 {
				nodes[origin].inbox <- Message{Type: Done}
			}

		case Done:
			client <- Message{Type: Done}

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
		fmt.Scan(&ops[i].kind, &ops[i].id)
		if ops[i].kind == "W" {
			fmt.Scan(&ops[i].val)
		}
	}

	nodes := make([]Node, n)
	for i := range nodes {
		nodes[i] = Node{id: i, inbox: make(chan Message, n)}
	}

	client := make(chan Message, 1)

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go run(&nodes[i], nodes, client, &wg)
	}

	for _, o := range ops {
		if o.kind == "R" {
			nodes[o.id].inbox <- Message{Type: Read}
			fmt.Println((<-client).Value)
		} else {
			nodes[o.id].inbox <- Message{Type: Write, Value: o.val}
			<-client
		}
	}

	for i := range nodes {
		nodes[i].inbox <- Message{Type: Stop}
	}
	wg.Wait()

}
