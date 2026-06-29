package main

import (
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func negotiateLogin (state *AppState, channel *amqp.Channel, replyQueue string) {
	delivery, err := channel.Consume(replyQueue, "", true, false, false, false, nil)
	if (err != nil) {
		state.logger.Panicf("failed to consume control queue:: %s", err)
	}
	loginRequest := LoginRequest{
		Type: LOGIN_REQUEST,
		Token: Config.AGENT_TOKEN,
		Queue: replyQueue,
	}

	rawRequest, err := json.Marshal(loginRequest)
	state.logger.Debugf(string(rawRequest))
	if (err != nil) {
		state.logger.Panicf("failed to encode login packet:: %s", err)
	}
	loginPacket := amqp.Publishing{ Body: rawRequest }

	err = channel.Publish(Config.CONTROL_EXCHANGE, Config.AGENT_PRIVATE, false, false, loginPacket)
	if (err != nil) {
		state.logger.Panicf("failed to publish login message:: %s", err)
	}
	var responsePacket amqp.Delivery;
	var responseData LoginResponse;

	select {
	case responsePacket = <- delivery:
	case <-time.After(15 * time.Second):
		state.logger.Panic("login timeout")
	}

	err = json.Unmarshal(responsePacket.Body, &responseData)
	if (err != nil) {
		state.logger.Panic("malformed or unexpected login response")
	}
	if (!responseData.Success) {
		// this may be unneccessary as the function panics right after
		state.lifeCycle <- PROGRAM_EXIT
		state.logger.Panic("login denied")
	}
	state.agentName = responseData.Name
	state.logger.Infof("logged in as `%s`", state.agentName)
	state.lifeCycle <- LOGIN_COMPLETE
}

func controlChannelHandler (state *AppState) {
	channel, err := state.rmqConnection.Channel()
	if (err != nil) {
		state.logger.Fatalf("failed to open control channel: %s", err)
	}
	defer channel.Close()

	queue, err := channel.QueueDeclare("", true, true, false, false, nil)
	if (err != nil) {
		state.logger.Fatalf("failed to declare control queue: %s", err)
	}
	defer channel.QueueDelete(queue.Name, false, false, false)

	state.logger.Info("attempting login")
	negotiateLogin(state, channel, queue.Name)

}
