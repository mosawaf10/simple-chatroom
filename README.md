# Go-RPCp

## Overview
A simple chat application built in **Go** using **RPC**.  
It allows multiple clients to send and view messages through a central server.tory to clients.

## Recording
🎥 **Demo Video:** [Watch on Google Drive](https://drive.google.com/file/d/1-24iMOae6ui6Bzgj3vNRs6kdyg6wa2iu/view?usp=sharing)

## Features
- Multiple clients can connect (Client 1, Client 2, etc.)
- Server keeps a record of all messages
- Each message shows the client name and text
- Clients can view full chat history after every message
- Type `exit` to quit the chat
- Handles server connection errors gracefully

## How to Run

### 1. Start the Server
```bash
go run server.go
```

Output:
```
Chat server is running on port 1234...
```

### 2. Start the Client
Open a **new terminal** for each client and run:
```bash
go run client.go
```

Example:
```
Enter your name: Client 1
> Hello
--- Chat History ---
Client 1: Hello
--------------------
```

### 3. Exit the Chat
Type:
```
exit
```
to leave the chatroom.

## Example Output
```
Client 1: Hello everyone!
Client 2: Hi Client 1!
Client 1: How are you?
Client 2: I'm good!
```

## Files
```
Simple_Chatroom/
├── server.go
├── client.go
└── README.md
```

