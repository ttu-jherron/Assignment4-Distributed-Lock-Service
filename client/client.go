package main

import (
    "fmt"
    "log"
    "os"
    "strings"

    zmq "github.com/pebbe/zmq4"
)

func main() {

    if len(os.Args) < 4 {
        fmt.Println("Usage:")
        fmt.Println("  go run client.go <clientID> <resource> <commands...>")
        fmt.Println()
        fmt.Println("Commands:")
        fmt.Println("  LOCK")
        fmt.Println("  UNLOCK")
        fmt.Println("  READ")
        fmt.Println("  WRITE:<value>")
        fmt.Println()
        fmt.Println("Example:")
        fmt.Println("  go run client.go client1 file_A LOCK WRITE:Hello READ UNLOCK")
        return
    }

    clientID := os.Args[1]
    resource := os.Args[2]
    commands := os.Args[3:]

    fmt.Println("CONNECTING to lock server at tcp://localhost:5555")
    requester, err := zmq.NewSocket(zmq.REQ)
    if err != nil {
        log.Fatalf("Failed to create REQ socket: %v", err)
    }
    defer requester.Close()

    if err := requester.Connect("tcp://localhost:5555"); err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }

    for _, cmd := range commands {
        upper := strings.ToUpper(cmd)

        // ---------------------------
        // LOCK
        // ---------------------------
        if upper == "LOCK" {
            msg := fmt.Sprintf("LOCK %s %s", resource, clientID)
            fmt.Printf("REQUESTING LOCK on %s...\n", resource)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            if reply == "OK" {
                fmt.Printf("LOCK ACQUIRED on %s\n", resource)
            } else {
                fmt.Println("ERROR:", reply)
                return
            }
            continue
        }

        // ---------------------------
        // UNLOCK
        // ---------------------------
        if upper == "UNLOCK" {
            msg := fmt.Sprintf("UNLOCK %s %s", resource, clientID)
            fmt.Printf("REQUESTING UNLOCK on %s...\n", resource)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            fmt.Println("UNLOCK reply:", reply)
            continue
        }

        // ---------------------------
        // READ
        // ---------------------------
        if upper == "READ" {
            msg := fmt.Sprintf("READ %s %s", resource, clientID)
            fmt.Printf("REQUESTING READ on %s...\n", resource)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            if strings.HasPrefix(reply, "ERROR") {
                fmt.Println("ERROR:", reply)
            } else {
                fmt.Printf("READ VALUE: '%s'\n", reply)
            }
            continue
        }

        // ---------------------------
        // WRITE:<value>
        // ---------------------------
        if strings.HasPrefix(upper, "WRITE:") {
            value := cmd[len("WRITE:"):] // original case-sensitive

            msg := fmt.Sprintf("WRITE %s %s %s", resource, clientID, value)
            fmt.Printf("REQUESTING WRITE on %s with value '%s'...\n", resource, value)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            if strings.HasPrefix(reply, "ERROR") {
                fmt.Println("ERROR:", reply)
            } else {
                fmt.Println("WRITE OK")
            }
            continue
        }

        fmt.Printf("UNKNOWN COMMAND: %s\n", cmd)
        return
    }
}
