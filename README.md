# Go-RPC-Chat-App

## 🎯 Project Overview
A simple chat application built in **Go** using **RPC (Remote Procedure Call)**.  
It allows multiple clients to send and view messages through a central server.

🎥 **Demo Video:** [Watch on Google Drive](https://drive.google.com/file/d/1-24iMOae6ui6Bzgj3vNRs6kdyg6wa2iu/view?usp=sharing)

---

## 🧩 Project Structure
```
/server
  main.go     ← Chat server code
/client
  main.go     ← Chat client code
README.md     ← This file
```

---

## ⚙️ Requirements
- Go (version 1.20+)
- TCP connection between client and server (localhost or LAN)

---

## 🚀 How to Run

### 1. Start the Server
```bash
cd server
go run main.go
```
You should see:
```
Chat server is running on port 1234...
```

### 2. Start the Client
```bash
cd client
go run main.go
```
Enter your name and start chatting!  
Type messages and press **Enter** to send.  
Type `exit` to quit the chat.

---

## 📝 Notes
- This project is for educational use only.
- You can expand it by adding:
  - Multiple chat rooms
  - Message encryption
  - User authentication
  - GUI interface

---

## 👨‍💻 Author
Developed by **M7med Elsayed**  
Faculty of Engineering, Tanta University
