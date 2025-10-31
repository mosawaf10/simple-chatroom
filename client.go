package main

import (
    "bufio"
    "fmt"
    "net/rpc"
    "os"
    "strings"
)

type Message struct {
    Sender  string
    Content string
}

func main() {
    client, err := rpc.Dial("tcp", "localhost:1234")
    if err != nil {
        fmt.Println("Error connecting to server:", err)
        return
    }
    defer client.Close()

    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Enter your name: ")
    name, _ := reader.ReadString('\n')
    name = strings.TrimSpace(name)

    for {
        fmt.Print("> ")
        text, _ := reader.ReadString('\n')
        text = strings.TrimSpace(text)

        if text == "exit" {
            fmt.Println("Exiting chat...")
            break
        }

        msg := Message{Sender: name, Content: text}
        var chatHistory []Message
        err = client.Call("ChatServer.SendMessage", msg, &chatHistory)
        if err != nil {
            fmt.Println("Error sending message:", err)
            break
        }

        fmt.Println("\n--- Chat History ---")
        for _, m := range chatHistory {
            fmt.Printf("%s: %s\n", m.Sender, m.Content)
        }
        fmt.Println("--------------------\n")
    }
}
