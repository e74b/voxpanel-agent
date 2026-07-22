package main

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

const LOGIN_REQUEST = "login"

type RPCMessage struct {
	Type string
	Body any
}

type RPCRouting struct {
	ReplyRoute string
	CorrelationID string
}

type ControlState struct {
	channel *amqp.Channel
	appState *AppState
}

type LoginRequest struct {
	Type string
	Uuid string
	Token string
	Queue string
}

type LoginResponse struct {
	Success bool
	Name string
}

type PingResponse struct {
	Type string
}

func NewPingResponse () PingResponse {
	resp := PingResponse{
		Type: "ping_response",
	}
	return resp;
}

