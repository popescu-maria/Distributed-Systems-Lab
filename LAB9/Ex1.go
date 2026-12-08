package main

import (
	"fmt"
	"sync"
)

const (
	Ins = iota
	Del
	Noop
)

type Op struct {
	Kind int // Ins, Del, Noop
	Pos  int
	Char rune
	ID   int
}

const (
	Submit = iota
	Recv
	Stop
)

type Message struct {
	Type int // Submit, Recv, Stop
	Op   Op
}

type Client struct {
	id     int
	doc    []rune
	buffer []Op
	inbox  chan Message
}

func IT(o1, o2 Op) Op {
	if o1.Kind == Noop || o2.Kind == Noop {
		return o1
	}

	switch {
	case o1.Kind == Ins && o2.Kind == Ins:
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ID < o1.ID) {
			o1.Pos++
		}

	case o1.Kind == Ins && o2.Kind == Del:
		if o2.Pos < o1.Pos {
			o1.Pos--
		}

	case o1.Kind == Del && o2.Kind == Ins:
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}

	case o1.Kind == Del && o2.Kind == Del:
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			o1.Kind = Noop
		}
	}
	return o1
}

func apply(doc []rune, op Op) []rune {
	switch op.Kind {
	case Ins:
		doc = append(doc, 0)
		copy(doc[op.Pos+1:], doc[op.Pos:])
		doc[op.Pos] = op.Char
	case Del:
		doc = append(doc[:op.Pos], doc[op.Pos+1:]...)
	}
	return doc
}

func (c *Client) receive(s Op) {
	newBuffer := make([]Op, 0, len(c.buffer))
	for _, l := range c.buffer {
		newBuffer = append(newBuffer, IT(l, s))
		s = IT(s, l)
	}
	c.buffer = newBuffer
	c.doc = apply(c.doc, s)
}

func clientRun(c *Client, acks chan<- struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range c.inbox {
		switch msg.Type {
		case Recv:
			c.receive(msg.Op)
			acks <- struct{}{}
		case Stop:
			return
		}
	}
}

func serverRun(clients []Client, inbox chan Message, acks chan struct{}, done chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	var doc []rune
	for msg := range inbox {
		switch msg.Type {
		case Submit:
			doc = apply(doc, msg.Op)
			for j := range clients {
				if j != msg.Op.ID {
					clients[j].inbox <- Message{Type: Recv, Op: msg.Op}
				}
			}
			for k := 0; k < len(clients)-1; k++ {
				<-acks
			}
			done <- struct{}{}
		case Stop:
			return
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	clients := make([]Client, n)
	for i := range clients {
		clients[i] = Client{id: i, inbox: make(chan Message, 1)}
	}

	serverInbox := make(chan Message, 1)
	acks := make(chan struct{}, n)
	done := make(chan struct{}, 1)

	var wg sync.WaitGroup
	wg.Add(1)
	go serverRun(clients, serverInbox, acks, done, &wg)
	for i := range clients {
		wg.Add(1)
		go clientRun(&clients[i], acks, &wg)
	}

	for k := 0; k < m; k++ {
		var cmd string
		fmt.Scan(&cmd)

		switch cmd {
		case "INS":
			var id, pos int
			var ch string
			fmt.Scan(&id, &pos, &ch)
			op := Op{Ins, pos, []rune(ch)[0], id}
			clients[id].doc = apply(clients[id].doc, op)
			clients[id].buffer = append(clients[id].buffer, op)

		case "DEL":
			var id, pos int
			fmt.Scan(&id, &pos)
			op := Op{Del, pos, 0, id}
			clients[id].doc = apply(clients[id].doc, op)
			clients[id].buffer = append(clients[id].buffer, op)

		case "READ":
			var id int
			fmt.Scan(&id)
			fmt.Printf("\"%s\"\n", string(clients[id].doc))

		case "SYNC":
			for id := range clients {
				for _, op := range clients[id].buffer {
					serverInbox <- Message{Type: Submit, Op: op}
					<-done
				}
				clients[id].buffer = nil
			}
		}
	}

	serverInbox <- Message{Type: Stop}
	for i := range clients {
		clients[i].inbox <- Message{Type: Stop}
	}
	wg.Wait()
}
