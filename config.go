package main;

import (
	"github.com/joho/godotenv"
	"os"
)

type _Config struct {
	AGENT_UUID string
	AGENT_TOKEN string
	RABBITMQ_URL string
	PODMAN_SOCKET_URL string

	LOG_EXCHANGE string
	CONTROL_EXCHANGE string
	AGENT_GLOBAL string
	SERVER_EXCHANGE string
	AGENT_PRIVATE string
}

var Config _Config;

func loadConfig (state *AppState) {
	godotenv.Load()

	value, exists := os.LookupEnv("VP_AGENT_UUID")
	if (!exists) {
		state.logger.Panic("no agent authentication uuid environment variable specified (`VP_AGENT_UUID`)")
	}
	Config.AGENT_UUID = value

	value, exists = os.LookupEnv("VP_AGENT_TOKEN")
	if (!exists) {
		state.logger.Panic("no agent authentication token environment variable specified (`VP_AGENT_TOKEN`)")
	}
	Config.AGENT_TOKEN = value

	value, exists = os.LookupEnv("RABBITMQ_URL")
	if (!exists) {
		state.logger.Panic("no rabbitmq url environment variable specified (`RABBITMQ_URL`)")
	}
	Config.RABBITMQ_URL = value

	value, exists = os.LookupEnv("PODMAN_SOCK")
	if (!exists) {
		state.logger.Info("no podman socket url specified, fallback to default")
		Config.PODMAN_SOCKET_URL = "unix:///run/user/1000/podman/podman.sock"
	} else {
		Config.PODMAN_SOCKET_URL = value
	}

	// These aren't configurable yet as I don't think you should change them
	// But the exchange names are pretty generic, so you can change them here
	// If you _really_ need to
	Config.LOG_EXCHANGE = "logs"
	Config.CONTROL_EXCHANGE = "control"
	Config.SERVER_EXCHANGE = "server"
	Config.AGENT_GLOBAL = "agent-global"
	Config.AGENT_PRIVATE = "agent-private"
}
