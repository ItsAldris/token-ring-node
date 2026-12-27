package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	"net"
	"sync"
	"time"
)

const (
	resendTokenInterval = 500 * time.Millisecond
	criticalSectionTime = 1 * time.Second
	bufferSize          = 128
	messageTypeToken    = 'T'
	messageTypeAck      = 'A'
)

type RingNode struct {
	nextNodeAddr     *net.UDPAddr
	nextNodeConn     *net.UDPConn
	isInit           bool
	ackReceived      bool
	token            uint64
	mu               sync.Mutex
	channelFaultProb float64
}

type Message struct {
	Type   byte
	Number uint64
}

func (r *RingNode) Start(listenPort, nextNodeAddr, nextNodePort string) error {
	localAddr, err := net.ResolveUDPAddr("udp", "0.0.0.0:"+listenPort)
	if err != nil {
		return fmt.Errorf("resolve local address: %w", err)
	}

	prevNodeConn, err := net.ListenUDP("udp", localAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer prevNodeConn.Close()

	r.nextNodeAddr, err = net.ResolveUDPAddr("udp", nextNodeAddr+":"+nextNodePort)
	if err != nil {
		return fmt.Errorf("resolve remote address: %w", err)
	}

	r.nextNodeConn, err = net.DialUDP("udp", nil, r.nextNodeAddr)
	if err != nil {
		return fmt.Errorf("connection to remote node: %w", err)
	}
	defer r.nextNodeConn.Close()

	if r.isInit {
		r.init()
	}

	buffer := make([]byte, bufferSize)
	for {
		n, _, err := prevNodeConn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Read error: %v", err)
			continue
		}
		messageBuf := make([]byte, n)
		copy(messageBuf, buffer[:n])
		r.handleMessage(messageBuf)
	}
}

func (r *RingNode) init() {
	log.Printf("Running as INIT")
	r.mu.Lock()
	r.token = 1
	r.mu.Unlock()

	go r.sendingToken()
}

func (r *RingNode) handleMessage(buffer []byte) {
	message, err := decodeMessage(buffer)
	if err != nil {
		log.Printf("Handling message error: %v", err)
		return
	}

	switch message.Type {
	case messageTypeToken:
		r.onTokenReceived(message.Number)
	case messageTypeAck:
		r.onAckReceived(message.Number)
	}
}

func (r *RingNode) onTokenReceived(token uint64) {
	r.mu.Lock()
	if token <= r.token {
		r.mu.Unlock()
		return
	}
	r.ackReceived = true
	r.mu.Unlock()

	log.Printf("Received token %d", token)
	r.sendAck(token)

	criticalSection()

	r.mu.Lock()
	r.token = token + 1
	r.ackReceived = false
	r.mu.Unlock()
	go r.sendingToken()
}

func (r *RingNode) onAckReceived(ack uint64) {
	r.mu.Lock()

	if ack < r.token {
		r.mu.Unlock()
		return
	}

	r.ackReceived = true
	token := r.token
	r.mu.Unlock()

	log.Printf("Ack %d received", ack)

	if ack > token {
		r.sendAck(ack)
	}
}

func (r *RingNode) sendToken(token uint64) {
	log.Printf("Sending token %d", token)
	tokenMessage := Message{Type: messageTypeToken, Number: token}
	r.sendMessage(tokenMessage)
}

func (r *RingNode) sendAck(ack uint64) {
	log.Printf("Sending ack %d", ack)
	ackMessage := Message{Type: messageTypeAck, Number: ack}
	r.sendMessage(ackMessage)
}

func (r *RingNode) sendingToken() {
	for {
		r.mu.Lock()
		if r.ackReceived {
			r.mu.Unlock()
			return
		}
		token := r.token
		r.mu.Unlock()

		r.sendToken(token)
		time.Sleep(resendTokenInterval)
	}
}

func (r *RingNode) sendMessage(message Message) {
	random := rand.Float64()
	if random < r.channelFaultProb {
		return // faulty test
	}

	buffer, err := encodeMessage(message)
	if err != nil {
		log.Printf("Message encoding error: %v", err)
		return
	}

	_, err = r.nextNodeConn.Write(buffer.Bytes())
	if err != nil {
		log.Printf("Write error: %v", err)
	}
}

func criticalSection() {
	log.Printf("Entering critical section")
	time.Sleep(criticalSectionTime)
	log.Printf("Leaving critical section")
}

func encodeMessage(message Message) (bytes.Buffer, error) {
	buffer := bytes.Buffer{}
	err := binary.Write(&buffer, binary.LittleEndian, message)
	return buffer, err
}

func decodeMessage(buffer []byte) (Message, error) {
	message := Message{}
	err := binary.Read(bytes.NewReader(buffer), binary.LittleEndian, &message)
	return message, err
}
