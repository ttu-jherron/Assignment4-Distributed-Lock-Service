package main

import (
	"fmt"
	"log"

	zmq "github.com/pebbe/zmq4"
	"distributed-lock-service/common"
)

// Simple server using a REP socket to handle client requests.
// It uses the LockTable in common to manage resource locks and values.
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

	// Create the in-memory lock table shared by all requests.
	lt := common.NewLockTable()


	fmt.Println("Server is listening on tcp://*:5555")

	for {
		// Receive a message from the client
		msg, err := responder.Recv(0)
		if err != nil {
			// On error we log and continue (don't crash the server).
			log.Println("Error receiving message:", err)
			continue
		}

		// Parse the incoming message into a Request struct.
		req, err := common.ParseRequest(msg)
		if err != nil {
			// If parsing fails reply with an ERROR message.
			fmt.Println("Error parsing request:", err)
			responder.Send("ERROR: "+err.Error(), 0)
			continue
		}

		// Log the basic request info so we can follow what the server does.
		fmt.Printf("[SERVER] %s request from %s for resource %s\n",req.Action, req.ClientID, req.Resource)

		// Handle LOCK requests. This may block if the lock is held by someone else.
		if req.Action == "LOCK" {
			fmt.Printf("[SERVER] → processing LOCK request from %s for %s\n", req.ClientID, req.Resource)

			// Attempt to lock and get a channel that will signal when we have the lock.
			waitChan := lt.Lock(req.Resource, req.ClientID)

			// Determine if the Lock call gave us the lock immediately or queued us.
			immediate := false
			select {
			case <-waitChan:
				// Immediate path: the channel already had a token.
				immediate = true
			default:
			}

			if immediate {
				// Reply right away because client now holds the lock.
				fmt.Printf("[SERVER] → granted lock on %s to %s\n", req.Resource, req.ClientID)
				responder.Send("OK", 0)
				continue
			}

			// If not immediate, this request was queued. We must now wait.
			fmt.Printf("[SERVER] → queued %s (waiting for lock on %s)\n", req.ClientID, req.Resource)

			// Now actually block until signal comes
			<-waitChan

			// Now we hold the lock, reply to the client.
			fmt.Printf("[SERVER] → waking %s (now holds lock on %s)\n", req.ClientID, req.Resource)
			responder.Send("OK", 0)
			continue
		}

		// Handle UNLOCK requests: release the lock if the client is the owner.
		if req.Action == "UNLOCK" {
			fmt.Printf("[SERVER] UNLOCK request from %s for resource %s\n",
				req.ClientID, req.Resource)

			lt.Unlock(req.Resource, req.ClientID)
			fmt.Printf("[SERVER] → lock on %s released by %s\n", req.Resource, req.ClientID)

			responder.Send("OK", 0)
			continue
		}

		// WRITE request: require that client holds the lock, then write value.
		if req.Action == "WRITE" {
			fmt.Printf("[SERVER] WRITE request from %s on %s (value='%s')\n",
				req.ClientID, req.Resource, req.Value)

			// Ensure this writer holds the lock: Lock() returns a channel we wait on.
			waitChan := lt.Lock(req.Resource, req.ClientID)
			<-waitChan

			// Double-check ownership (defensive, should be owner after wait).
			if !lt.IsOwner(req.Resource, req.ClientID) {
				responder.Send("ERROR: client does not hold lock", 0)
				continue
			}

			// Perform the write by updating the resource's Value field.
			// Note: GetState returns a pointer to the LockState in the table.
			state := lt.GetState(req.Resource)
			state.Value = req.Value

			fmt.Printf("[SERVER] → wrote '%s' to %s\n", req.Value, req.Resource)

			responder.Send("OK", 0)
			continue
		}

		// READ request: client must hold the lock to read the current value.
		if req.Action == "READ" {
			fmt.Printf("[SERVER] READ request from %s on %s\n",
				req.ClientID, req.Resource)

			if !lt.IsOwner(req.Resource, req.ClientID) {
				// Deny reads from non-owners to enforce exclusive access.
				responder.Send("ERROR: client does not hold lock", 0)
				continue
			}

			// Return the stored value (may be empty string if never written).
			state := lt.GetState(req.Resource)

			fmt.Printf("[SERVER] → read '%s' from %s\n", state.Value, req.Resource)

			responder.Send(state.Value, 0)
			continue
		}
		
	}
	
}