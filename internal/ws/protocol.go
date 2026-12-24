package ws

import "gulam-chor/m/internal/game"

type InboundMessage struct {
	Type      string `json:"type"`
	Name      string `json:"name,omitempty"`
	Code      string `json:"code,omitempty"`
	BotID     string `json:"botId,omitempty"`
	CardIndex int    `json:"cardIndex,omitempty"`
}

type WelcomeMessage struct {
	Type     string `json:"type"`
	PlayerID string `json:"playerId"`
}

type ErrorMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type StateMessage struct {
	Type string `json:"type"`
	game.GameStateView
}

type RoomClosedMessage struct {
	Type    string `json:"type"`
	Message string `json:"message,omitempty"`
}
