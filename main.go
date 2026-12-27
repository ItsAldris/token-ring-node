package main

import (
	"flag"
	"fmt"
	"log"
)

var (
	initFlag = flag.Bool("init", false, "is the initializing node")
)

func main() {

	flag.Parse()
	args := flag.Args()

	if len(args) < 3 {
		log.Fatal("Usage: ./token-ring-node [--init] listen_port next_node_addr next_node_port")
	}

	listenPort := args[0]
	nextNodeAddr := args[1]
	nextNodePort := args[2]

	fmt.Printf("Init: %v\nListen port: %v\nNext node address: %v\nNext node port: %v\n",
		*initFlag, listenPort, nextNodeAddr, nextNodePort)

	ringNode := RingNode{isInit: *initFlag}

	if err := ringNode.Start(listenPort, nextNodeAddr, nextNodePort); err != nil {
		log.Fatal(err)
	}
}
