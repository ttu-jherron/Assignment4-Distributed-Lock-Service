package common

import (
    "errors"
    "strings"
)

type Request struct {
    Action   string
    Resource string
    ClientID string
    Value    string // used for WRITE
}

// Supported formats:
//
// LOCK <resource> <client>
// UNLOCK <resource> <client>
// READ <resource> <client>
// WRITE <resource> <client> <value...>
//
func ParseRequest(msg string) (*Request, error) {
    parts := strings.Fields(msg)
    if len(parts) < 3 {
        return nil, errors.New("invalid message: too few fields")
    }

    action := parts[0]

    switch action {

    case "LOCK", "UNLOCK", "READ":
        if len(parts) != 3 {
            return nil, errors.New(action + " requires exactly 3 fields")
        }
        return &Request{
            Action:   action,
            Resource: parts[1],
            ClientID: parts[2],
        }, nil

    case "WRITE":
        if len(parts) < 4 {
            return nil, errors.New("WRITE requires: WRITE <resource> <client> <value...>")
        }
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
