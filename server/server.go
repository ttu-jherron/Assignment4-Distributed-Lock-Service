package main

import (
	"fmt"
	"log"

	zmq "github.com/pebbe/zmq4"
	"distributed-lock-service/common"
)



func main() {
	// Create a new REP (reply) socket
	responder, err := zmq.NewSocket(zmq.REP)
	if err != nil {
		log.Fatalf("Failed to create REP socket: %v", err)
	}
	defer responder.Close()

	// Bind the socket to a TCP port 5555
	err = responder.Bind("tcp://*:5555")
	if err != nil {
		log.Fatalf("Failed to bind REP socket: %v", err)
	}

	lt := common.NewLockTable()


	fmt.Println("Server is listening on tcp://*:5555")

	for {
		// Receive a message from the client
		msg, err := responder.Recv(0)
		if err != nil {
			log.Println("Error receiving message:", err)
			continue
		}

		req, err := common.ParseRequest(msg)
		if err != nil {
			fmt.Println("Error parsing request:", err)
			responder.Send("ERROR: "+err.Error(), 0)
			continue
		}

		fmt.Printf("[SERVER] %s request from %s for resource %s\n",req.Action, req.ClientID, req.Resource)

		
		if req.Action == "LOCK" {
			fmt.Printf("[SERVER] → processing LOCK request from %s for %s\n", req.ClientID, req.Resource)

			waitChan := lt.Lock(req.Resource, req.ClientID)

			// Determine if queued or immediate
			immediate := false
			select {
			case <-waitChan:
				immediate = true
			default:
			}

			if immediate {
				fmt.Printf("[SERVER] → granted lock on %s to %s\n", req.Resource, req.ClientID)
				responder.Send("OK", 0)
				continue
			}

			// If we are here, this request is queued and we must block
			fmt.Printf("[SERVER] → queued %s (waiting for lock on %s)\n", req.ClientID, req.Resource)

			// Now actually block until signal comes
			<-waitChan

			fmt.Printf("[SERVER] → waking %s (now holds lock on %s)\n", req.ClientID, req.Resource)
			responder.Send("OK", 0)
			continue
		}



		if req.Action == "UNLOCK" {
			fmt.Printf("[SERVER] UNLOCK request from %s for resource %s\n",
				req.ClientID, req.Resource)

			lt.Unlock(req.Resource, req.ClientID)
			fmt.Printf("[SERVER] → lock on %s released by %s\n", req.Resource, req.ClientID)

			responder.Send("OK", 0)
			continue
		}

		// WRITE
		if req.Action == "WRITE" {
			fmt.Printf("[SERVER] WRITE request from %s on %s (value='%s')\n",
				req.ClientID, req.Resource, req.Value)

			waitChan := lt.Lock(req.Resource, req.ClientID)
			<-waitChan

			if !lt.IsOwner(req.Resource, req.ClientID) {
				responder.Send("ERROR: client does not hold lock", 0)
				continue
    		}

			// Perform write
			state := lt.GetState(req.Resource)
			state.Value = req.Value

			fmt.Printf("[SERVER] → wrote '%s' to %s\n", req.Value, req.Resource)

			responder.Send("OK", 0)
			continue
		}

		// READ
		if req.Action == "READ" {
			fmt.Printf("[SERVER] READ request from %s on %s\n",
				req.ClientID, req.Resource)

			if !lt.IsOwner(req.Resource, req.ClientID) {
				responder.Send("ERROR: client does not hold lock", 0)
				continue
			}

			state := lt.GetState(req.Resource)

			fmt.Printf("[SERVER] → read '%s' from %s\n", state.Value, req.Resource)

			responder.Send(state.Value, 0)
			continue
		}
		
	}
	
}