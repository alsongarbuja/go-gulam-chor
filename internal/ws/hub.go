package ws

import (
	"fmt"
	"gulam-chor/m/internal/game"
	"math/rand/v2"
	"strings"
	"sync"
	"time"
)


type RoomEntry struct {
	Game *game.Room
	Clients map[string]*Client
}

type Hub struct {
	mu sync.Mutex
	rooms map[string]*RoomEntry
	nextID int
}

func NewHub() *Hub {
	return &Hub {
		rooms : make(map[string]*RoomEntry),
	}
}

func (h *Hub) NewClientID() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.nextID++
	return fmt.Sprintf("p%d", h.nextID)
}

func (h *Hub) generateCodeLocked() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	for {
		var b strings.Builder
		for i := 0; i < 4; i++ {
			b.WriteByte(letters[rand.IntN(len(letters))])
		}
		code := b.String()
		if _, exists := h.rooms[code]; !exists {
			return code
		}
	}
}

func (h *Hub) HandleMessage(c *Client, msg InboundMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch msg.Type {
	case "CREATE_ROOM":
		name := strings.TrimSpace(msg.Name)
		if name == "" {
			c.SendError("Name is required")
			return
		}

		code := h.generateCodeLocked()
		entry := &RoomEntry{
			Game: game.NewRoom(code, c.ID, name),
			Clients: map[string]*Client{c.ID: c},
		}
		c.Name = name
		c.RoomCode = code
		h.rooms[code] = entry
		h.broadcastLocked(entry)

	case "JOIN_ROOM":
		name := strings.TrimSpace(msg.Name)
		code := strings.ToUpper(strings.TrimSpace(msg.Code))
		entry, ok := h.rooms[code]
		if !ok {
			c.SendError("Room not found.")
			return
		}
		if err := entry.Game.AddPlayer(c.ID, name); err != nil {
			c.SendError(err.Error())
			return
		}
		c.Name = name
		c.RoomCode = code
		entry.Clients[c.ID] = c
		h.broadcastLocked(entry)
		case "ADD_BOT":
		entry := h.rooms[c.RoomCode]
		if entry == nil || entry.Game.HostID != c.ID {
			return
		}
		if _, err := entry.Game.AddBot(); err != nil {
			c.SendError(err.Error())
			return
		}
		h.broadcastLocked(entry)

	case "REMOVE_BOT":
		entry := h.rooms[c.RoomCode]
		if entry == nil || entry.Game.HostID != c.ID {
			return
		}
		if err := entry.Game.RemoveBot(msg.BotID); err != nil {
			c.SendError(err.Error())
			return
		}
		h.broadcastLocked(entry)

	case "START_GAME":
		entry := h.rooms[c.RoomCode]
		if entry == nil || entry.Game.HostID != c.ID {
			return
		}
		if entry.Game.Phase == game.PhaseFinished {
			entry.Game.Phase = game.PhaseLobby
		}
		if err := entry.Game.StartGame(); err != nil {
			c.SendError(err.Error())
			return
		}
		h.broadcastLocked(entry)
		h.maybeScheduleBotLocked(entry)

	case "DRAW_CARD":
		entry := h.rooms[c.RoomCode]
		if entry == nil {
			return
		}
		if err := entry.Game.DrawCard(c.ID, msg.CardIndex); err != nil {
			c.SendError(err.Error())
			return
		}
		h.broadcastLocked(entry)
		h.maybeScheduleBotLocked(entry)
	case "LEAVE_ROOM":
		h.removeClientLocked(c)
		c.SendJSON(RoomClosedMessage{Type: "ROOM_CLOSED"})

	case "END_ROOM":
		entry := h.rooms[c.RoomCode]
		if entry == nil || entry.Game.HostID != c.ID {
			return
		}
		for _, client := range entry.Clients {
			client.RoomCode = ""
			client.SendJSON(RoomClosedMessage{
				Type:    "ROOM_CLOSED",
				Message: "The host ended the game.",
			})
		}
		delete(h.rooms, entry.Game.Code)
	}
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeClientLocked(c)
}

func (h *Hub) removeClientLocked(c *Client) {
	if c.RoomCode == "" {
		return
	}
	entry, ok := h.rooms[c.RoomCode]
	if !ok {
		c.RoomCode = ""
		return
	}

	delete(entry.Clients, c.ID)
	c.RoomCode = ""

	if len(entry.Clients) == 0 {
		delete(h.rooms, entry.Game.Code)
		return
	}

	// In LOBBY, remove the player seat completely.
	// During PLAYING/FINISHED, turn their seat into a bot so the table continues smoothly.
	if entry.Game.Phase == game.PhaseLobby {
		_ = entry.Game.RemovePlayer(c.ID)
	} else {
		for _, p := range entry.Game.Players {
			if p.ID == c.ID {
				p.IsBot = true
				p.Name = p.Name + " (Bot)"
				break
			}
		}
	}

	// Reassign host if the host left
	if entry.Game.HostID == c.ID {
		for id := range entry.Clients {
			entry.Game.HostID = id
			break
		}
	}

	h.broadcastLocked(entry)
	h.maybeScheduleBotLocked(entry)
}

func (h *Hub) broadcastLocked(entry *RoomEntry) {
	for id, client := range entry.Clients {
		view := entry.Game.ViewFor(id)
		client.SendJSON(StateMessage {
			Type: "GAME_STATE",
			GameStateView: view,
		})
	}
}

func (h *Hub) maybeScheduleBotLocked(entry *RoomEntry) {
	if entry.Game.Phase != game.PhasePlaying {
		return
	}
	cur := entry.Game.CurrentPlayer()
	if cur == nil || !cur.IsBot {
		return
	}

	botID := cur.ID
	code := entry.Game.Code
	delay := time.Duration(800+rand.IntN(600)) * time.Millisecond

	time.AfterFunc(delay, func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		liveEntry, ok := h.rooms[code]
		if !ok || liveEntry.Game.Phase != game.PhasePlaying {
			return
		}
		liveCur := liveEntry.Game.CurrentPlayer()
		if liveCur == nil || liveCur.ID != botID {
			return
		}
		idx, valid := liveEntry.Game.PickBotCardIndex()
		if !valid {
			return
		}
		if err := liveEntry.Game.DrawCard(botID, idx); err == nil {
			h.broadcastLocked(liveEntry)
			h.maybeScheduleBotLocked(liveEntry)
		}
	})
}
