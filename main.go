package main

import (
	"context"

	podman "github.com/containers/podman/v5/pkg/bindings"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

func setupLogger (state *AppState) {
	rootLogger, _ := zap.NewDevelopment()
	state.logger = *rootLogger.Sugar()
}

func podmanConnect (state *AppState) {
	connection, err := podman.NewConnection(
		context.Background(),
		Config.PODMAN_SOCKET_URL,
	)
	if (err != nil) {
		state.logger.Fatalf("failed to connect to podman socket: %s", err);
	}
	state.podmanConnection = &connection
	state.logger.Info("connected to podman socket")
}

func ipcConnect (state *AppState) {
	connection, err := amqp.Dial(Config.RABBITMQ_URL);

	if (err != nil) {
		state.logger.Fatalf("failed to connect to rabbitmq: %s", err)
	}
	state.rmqConnection = connection;
	state.logger.Info("connected to rabbitmq")

	channel, err := state.rmqConnection.Channel();
	if (err != nil) {
		state.logger.Fatalf("failed to open rabbitmq channel: %s", err)
	}
	defer channel.Close()

	channel.ExchangeDeclare(Config.CONTROL_EXCHANGE, amqp.ExchangeTopic, true, false, false, false, nil)
	channel.ExchangeDeclare(Config.LOG_EXCHANGE, amqp.ExchangeFanout, true, false, false, false, nil)
	channel.ExchangeDeclare(Config.SERVER_EXCHANGE, amqp.ExchangeDirect, true, false, false, false, nil)
	channel.QueueDeclare(Config.AGENT_GLOBAL, true, false, false, false, nil)
}

func resourceCleanup (state *AppState) {
	state.rmqConnection.Close()
	state.logger.Info("cleanup complete")
}

func main () {
	var state AppState;
	setupLogger(&state)
	loadConfig(&state)
	podmanConnect(&state)
	ipcConnect(&state)
	// defer resourceCleanup(&state);

	state.lifeCycle = make(chan string)

	go controlChannelHandler(&state)

	for phase := range state.lifeCycle {
		if (phase == PROGRAM_EXIT) {
			resourceCleanup(&state);
			break
		}
	}
	// go commandChannelHandler()
	// leaky rabbitmq connection
	// leaky podman connection
}
