package main

import (
    "fmt"
    "net"
    "net/rpc"
    "sync"
)

type Message struct {
    Sender  string
    Content string
}

type ChatServer struct {
    messages []Message
    mu       sync.Mutex
}

func (s *ChatServer) SendMessage(msg Message, reply *[]Message) error {
    s.mu.Lock()
    s.messages = append(s.messages, msg)
    *reply = s.messages
    s.mu.Unlock()
    return nil
}

func main() {
    server := new(ChatServer)
    rpc.Register(server)

    listener, err := net.Listen("tcp", ":1234")
    if err != nil {
        fmt.Println("Error starting server:", err)
        return
    }
    fmt.Println("Chat server is running on port 1234...")

    for {
        conn, err := listener.Accept()
        if err != nil {
            fmt.Println("Connection error:", err)
            continue
        }
        go rpc.ServeConn(conn)
    }
}
