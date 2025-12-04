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

    // Connect to the server, this is a hard-coded address used for the assignment.
    fmt.Println("CONNECTING to lock server at tcp://localhost:5555")
    requester, err := zmq.NewSocket(zmq.REQ)
    if err != nil {
        log.Fatalf("Failed to create REQ socket: %v", err)
    }
    defer requester.Close()

    if err := requester.Connect("tcp://localhost:5555"); err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }

    // Process each command in order. Commands are simple strings handled here.
    for _, cmd := range commands {
        upper := strings.ToUpper(cmd)

        // ---------------------------
        // LOCK
        // ---------------------------
        if upper == "LOCK" {
            // Build protocol message "LOCK <resource> <client>"
            msg := fmt.Sprintf("LOCK %s %s", resource, clientID)
            fmt.Printf("REQUESTING LOCK on %s...\n", resource)

            // Send request and wait for reply (blocking send/recv because REQ/REP)
            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            // Server replies with "OK" on success or an error string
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
            // Build "UNLOCK <resource> <client>" and wait for reply
            msg := fmt.Sprintf("UNLOCK %s %s", resource, clientID)
            fmt.Printf("REQUESTING UNLOCK on %s...\n", resource)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            // We just print what server said 
            fmt.Println("UNLOCK reply:", reply)
            continue
        }

        // ---------------------------
        // READ
        // ---------------------------
        if upper == "READ" {
            // Only allowed while client holds the lock, server enforces
            msg := fmt.Sprintf("READ %s %s", resource, clientID)
            fmt.Printf("REQUESTING READ on %s...\n", resource)

            requester.Send(msg, 0)
            reply, _ := requester.Recv(0)

            if strings.HasPrefix(reply, "ERROR") {
                fmt.Println("ERROR:", reply)
            } else {
                // Server returns the stored value may be empty string
                fmt.Printf("READ VALUE: '%s'\n", reply)
            }
            continue
        }

        // ---------------------------
        // WRITE
        // ---------------------------
        if strings.HasPrefix(upper, "WRITE:") {
            // Keep the original case for value so writes preserve case
            value := cmd[len("WRITE:"):] // original case-sensitive

            // Protocol: "WRITE <resource> <client> <value...>"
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

        // Unknown command handling
        fmt.Printf("UNKNOWN COMMAND: %s\n", cmd)
        return
    }
}
