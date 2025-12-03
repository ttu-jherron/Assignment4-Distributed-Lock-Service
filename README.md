# Assignment4-Distributed-Lock-Service
This project was completed for my Cloud Computing class. The goal was to build a simple distributed lock service that lets multiple clients safely coordinate access to shared resources. All communication is done using ZeroMQ with a REQ/REP pattern.

The system supports:

* Acquiring locks

* Releasing locks

* Reading and writing values on named resources

* Queueing clients in FIFO order when multiple clients want the same lock

* Dynamic resource naming (e.g., file_A, db1, etc.)

Only one client can hold a lock at a time, and other clients wait until the lock is released.

### Requirements

* Go (1.20+)

* ZeroMQ installed

* Go binding: github.com/pebbe/zmq4

Install the binding with:

```
go get github.com/pebbe/zmq4
```

### Building and Running

Build everything:

```bash
make
```

#### Start the server:

```bash
make run-server


Run a client (example):

make run-client ARGS="client1 file_A LOCK WRITE:Hello READ UNLOCK"
```

#### Clean binaries:

```bash
make clean

Example Run
Server (Terminal 1)
[SERVER] LOCK request from client1 for resource file_A
[SERVER] → granted lock on file_A to client1
[SERVER] WRITE request from client1 on file_A (value='Hello')
[SERVER] → wrote 'Hello' to file_A
[SERVER] READ request from client1 on file_A
[SERVER] → read 'Hello' from file_A
[SERVER] UNLOCK request from client1 for resource file_A
[SERVER] → lock on file_A released by client1

Client (Terminal 2)
CONNECTING to lock server at tcp://localhost:5555
REQUESTING LOCK on file_A...
LOCK ACQUIRED on file_A
REQUESTING WRITE on file_A with value 'Hello'...
WRITE OK
REQUESTING READ on file_A...
READ VALUE: 'Hello'
REQUESTING UNLOCK on file_A...
UNLOCK reply: OK
```

FIFO behavior is also supported: if another client tries to lock file_A while it’s locked, the server queues it and grants the lock after the first client unlocks.

### How It Works
LockTable

Stores:

* The current lock owner

* Any waiting clients (FIFO)

* The stored value for the resource

Uses:

* A mutex to protect shared state

* Channels to block/wake waiting clients

Server

* Runs a ZeroMQ REP socket

* Handles requests sequentially

* Grants locks immediately or queues clients if needed

Client

* Uses a REQ socket

* Can send individual commands or a batch like:

* LOCK WRITE:Hello READ UNLOCK

### Protocol Format

LOCK "resource" "clientID"

UNLOCK "resource" "clientID"

READ "resource" "clientID"


WRITE "resource" "clientID" "value"
