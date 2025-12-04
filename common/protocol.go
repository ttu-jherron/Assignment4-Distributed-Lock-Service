package common

import (
	"errors"
	"strings"
)

// Request is the parsed representation of a client message.
// Action is one of LOCK, UNLOCK, READ, WRITE.
// Resource is the resource name, ClientID identifies the client.
// Value is only used for WRITE requests and may contain spaces.
type Request struct {
	Action   string
	Resource string
	ClientID string
	Value    string // used for WRITE
}

// Supported formats:
// LOCK <resource> <client>
// UNLOCK <resource> <client>
// READ <resource> <client>
// WRITE <resource> <client> <value...>

// ParseRequest takes a raw string and converts it into a Request struct.
// It returns an error if the message doesn't follow the expected format.
func ParseRequest(msg string) (*Request, error) {
	parts := strings.Fields(msg)
	if len(parts) < 3 {
		return nil, errors.New("invalid message: too few fields")
	}

	action := parts[0]

	switch action {

	case "LOCK", "UNLOCK", "READ":
		// ACTION resource client
		if len(parts) != 3 {
			return nil, errors.New(action + " requires exactly 3 fields")
		}
		return &Request{
			Action:   action,
			Resource: parts[1],
			ClientID: parts[2],
		}, nil

	case "WRITE":
		// WRITE needs at least 4 fields because value can contain spaces.
		if len(parts) < 4 {
			return nil, errors.New("WRITE requires: WRITE <resource> <client> <value...>")
		}
		// Re-join value parts so we preserve spaces in the written data.
		value := strings.Join(parts[3:], " ")
		return &Request{
			Action:   action,
			Resource: parts[1],
			ClientID: parts[2],
			Value:    value,
		}, nil

	default:
		return nil, errors.New("unknown action: " + action)
	}
}
