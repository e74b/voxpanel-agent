package main

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

const LOGIN_COMPLETE = "login-post"
const PROGRAM_EXIT = "prog-exit"

type AppState struct {
	logger zap.SugaredLogger
	podmanConnection *context.Context
	rmqConnection *amqp.Connection
	agentName string
	lifeCycle chan string
}

