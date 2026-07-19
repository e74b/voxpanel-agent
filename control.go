package main

import (
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func attemptLogin(state *AppState, channel *amqp.Channel, replyQueue string) (<-chan amqp.Delivery) {
	delivery, err := channel.Consume(replyQueue, "", true, false, false, false, nil)
	if (err != nil) {
		state.logger.Panicf("failed to consume control queue:: %s", err)
	}
	loginRequest := LoginRequest{
		Type: LOGIN_REQUEST,
		Uuid: Config.AGENT_UUID,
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

	return delivery
}

func rpcReply (state *ControlState, routing RPCRouting, body any) {
	rawData, err := json.Marshal(body)
	if (err != nil) {
		state.appState.logger.Error("rpc failed to marshall response. response dropped.")
		return
	}
	state.channel.Publish(Config.CONTROL_EXCHANGE, routing.ReplyRoute, false, false, amqp.Publishing{
		Body: rawData,
		CorrelationId: routing.CorrelationID,
	})
}

func controlChannelHandler (state *AppState) {
	channel, err := state.rmqConnection.Channel()
	if (err != nil) {
		state.logger.Fatalf("failed to open control channel: %s", err)
	}
	controlState := ControlState{
		channel: channel,
		appState: state,
	}
	defer channel.Close()

	queue, err := channel.QueueDeclare("", true, true, false, false, nil)
	if (err != nil) {
		state.logger.Fatalf("failed to declare control queue: %s", err)
	}
	defer channel.QueueDelete(queue.Name, false, false, false)

	state.logger.Info("attempting login")
	recvChannel := attemptLogin(state, channel, queue.Name)

	for message := range recvChannel {
		var container RPCMessage;
		routing := RPCRouting{ReplyRoute: message.ReplyTo, CorrelationID: message.CorrelationId}
		err := json.Unmarshal(message.Body, &container)
		if (err != nil) {
			state.logger.Warnf("received invalid message, ignoring")
			continue
		}
		state.logger.Infof("received rpc command `%s`", container.Type)

		switch (container.Type) {
		case "ping":
			rpcReply(&controlState, routing, PingResponse{Type: "response"})
		}
	}

}
