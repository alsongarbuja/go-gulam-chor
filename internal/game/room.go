package game

import (
	"errors"
	"fmt"
)

const (
	MinPlayers = 2
	MaxPlayers = 6
)

type Phase string

const (
	PhaseLobby Phase = "LOBBY"
	PhasePlaying Phase = "PLAYING"
	PhaseFinished Phase = "FINISHED"
)

type PlayerStatus string

const (
	StatusActive PlayerStatus = "ACTIVE"
	StatusSafe PlayerStatus = "SAFE"
	StatusLoser PlayerStatus = "LOSER"
)

type Player struct {
	ID string
	Name string
	IsBot bool
	Status PlayerStatus
	Hand []Card
	FinishOrder int
}

type PublicPlayer struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	IsBot       bool         `json:"isBot"`
	CardCount   int          `json:"cardCount"`
	Status      PlayerStatus `json:"status"`
	FinishOrder int          `json:"finishOrder"`
}

type MoveEvent struct {
	Seq int `json:"seq"`
	DrawerID string `json:"drawerId"`
	TargetID string `json:"targetId"`
	CardIndex int `json:"cardIndex"`
	DiscardedCards []Card `json:"discardedCards,omitempty"`
}

type GameStateView struct {
	RoomCode       string         `json:"roomCode"`
	Phase          Phase          `json:"phase"`
	HostID         string         `json:"hostId"`
	CurrentTurnID  string         `json:"currentTurnId"`
	TargetPlayerID string         `json:"targetPlayerId"`
	MyHand         []Card         `json:"myHand"`
	DiscardedCards []Card         `json:"discardedCards"`
	Players        []PublicPlayer `json:"players"`
	LoserID        string         `json:"loserId,omitempty"`
	LastEvent      string         `json:"lastEvent"`
	LastMove			 *MoveEvent			`json:"lastMove,omitempty"`
}

type Room struct {
	Code           string
	Phase          Phase
	HostID         string
	Players        []*Player
	CurrentTurnIdx int
	SafeCount      int
	LoserID        string
	LastEvent      string
	DiscardedCards []Card
	botSeq         int
	LastMove			 *MoveEvent
	moveSeq				 int
}

func NewRoom(code, hostID, hostName string) *Room {
	return &Room {
		Code: code,
		Phase: PhaseLobby,
		HostID: hostID,
		Players: []*Player {
			{ ID: hostID, Name: hostName, IsBot: false, Status: StatusActive },
		},
		LastEvent: fmt.Sprintf("%s created the room.", hostName),
	}
}

func (r *Room) AddPlayer(id, name string) error {
	if r.Phase != PhaseLobby {
		return errors.New("game has already started")
	}
	if len(r.Players) >= MaxPlayers {
		return errors.New("room is full (max 6 players)")
	}
	r.Players = append(r.Players, &Player {
		ID: id,
		Name: name,
		IsBot: false,
		Status: StatusActive,
	})
	r.LastEvent = fmt.Sprintf("%s joined the room.", name)
	return nil
}

func (r *Room) AddBot() (*Player, error) {
	if r.Phase != PhaseLobby {
		return nil, errors.New("cannot add bots in middle of the game")
	}
	if len(r.Players) >= MaxPlayers {
		return nil, errors.New("room is full (max 6 players)")
	}
	r.botSeq++
	bot := &Player {
		ID: fmt.Sprintf("bot-%d", r.botSeq),
		Name: fmt.Sprintf("Bot %d", r.botSeq),
		IsBot: true,
		Status: StatusActive,
	}
	r.Players = append(r.Players, bot)
	r.LastEvent = fmt.Sprintf("%s joined the table.", bot.Name)
	return bot, nil
}

func (r *Room) RemoveBot(botID string) error {
	if r.Phase != PhaseLobby {
		return errors.New("cannot remove bots in middle of the game.")
	}
	for i, p := range r.Players {
		if p.ID == botID && p.IsBot {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			r.LastEvent = fmt.Sprintf("%s was removed.", p.Name)
			return nil
		}
	}
	return errors.New("bot not found")
}

func (r *Room) StartGame() error {
	if r.Phase != PhaseLobby {
		return errors.New("game already started")
	}
	if len(r.Players) < MinPlayers {
		return errors.New("need at least 2 players to start")
	}

	r.LastMove = nil

	deck := NewGulamChorDeck()
	ShuffleDeck(deck)

	for _, p := range r.Players {
		p.Hand = nil
		p.Status = StatusActive
		p.FinishOrder = 0
	}

	for i, card := range deck {
		idx := i % len(r.Players)
		r.Players[idx].Hand = append(r.Players[idx].Hand, card)
	}

	r.SafeCount = 0
	for _, p := range r.Players {
		remaining, _, discardedCards := RemovePairs(p.Hand)
		r.DiscardedCards = append(r.DiscardedCards, discardedCards...)
		ShuffleDeck(remaining)
		p.Hand = remaining
		if len(p.Hand) == 0 {
			r.markSafe(p)
		}
	}

	r.Phase = PhasePlaying
	r.CurrentTurnIdx = r.findNextActiveFrom(-1)
	r.LastEvent = "Game Started! Pairs have been discarded."
	r.checkGameOver()
	return nil
}

func (r *Room) DrawCard(playerID string, cardIndex int) error {
	if r.Phase != PhasePlaying {
		return errors.New("game is not in progress")
	}
	if r.Players[r.CurrentTurnIdx].ID != playerID {
		return errors.New("not your turn")
	}

	drawer := r.Players[r.CurrentTurnIdx]
	targetIdx := r.findNextActiveFrom(r.CurrentTurnIdx)
	if targetIdx == -1 || targetIdx == r.CurrentTurnIdx {
		return errors.New("no valid target player found")
	}
	target := r.Players[targetIdx]

	if cardIndex < 0 || cardIndex >= len(target.Hand) {
		return errors.New("invalid card index")
	}

	drawn := target.Hand[cardIndex]
	target.Hand = append(target.Hand[:cardIndex], target.Hand[cardIndex+1:]...)

	drawer.Hand = append(drawer.Hand, drawn)
	remaining, discardedRanks, discardedCards := RemovePairs(drawer.Hand)
	r.moveSeq++
	r.LastMove = &MoveEvent{
		Seq: r.moveSeq,
		DrawerID: drawer.ID,
		TargetID: target.ID,
		CardIndex: cardIndex,
		DiscardedCards: discardedCards,
	}
	if len(discardedRanks) > 0 {
		r.DiscardedCards = append(r.DiscardedCards, discardedCards...)
	}
	ShuffleDeck(remaining)
	drawer.Hand = remaining

	if len(target.Hand) == 0 {
		r.markSafe(target)
	}
	if len(drawer.Hand) == 0 {
		r.markSafe(drawer)
	}

	if len(discardedRanks) > 0 {
		r.LastEvent = fmt.Sprintf("%s drew from %s and discarded a pair of %s's!", drawer.Name, target.Name, discardedRanks[0])
	} else {
		r.LastEvent = fmt.Sprintf("%s drew a card from %s.", drawer.Name, target.Name)
	}

	if r.checkGameOver() {
		return nil
	}

	r.CurrentTurnIdx = r.findNextActiveFrom(r.CurrentTurnIdx)
	return nil
}

func (r *Room) CurrentPlayer() *Player {
	if r.Phase != PhasePlaying || len(r.Players) == 0 {
		return nil
	}
	return r.Players[r.CurrentTurnIdx]
}

func (r *Room) TargetPlayer() *Player {
	if r.Phase != PhasePlaying || len(r.Players) == 0 {
		return nil
	}
	idx := r.findNextActiveFrom(r.CurrentTurnIdx)
	if idx == -1 || idx == r.CurrentTurnIdx {
		return nil
	}
	return r.Players[idx]
}

func (r *Room) ViewFor(playerID string) GameStateView {
	view := GameStateView{
		RoomCode:  r.Code,
		Phase:     r.Phase,
		HostID:    r.HostID,
		Players:   make([]PublicPlayer, len(r.Players)),
		LoserID:   r.LoserID,
		LastEvent: r.LastEvent,
	}

	if cur := r.CurrentPlayer(); cur != nil {
		view.CurrentTurnID = cur.ID
	}
	if tgt := r.TargetPlayer(); tgt != nil {
		view.TargetPlayerID = tgt.ID
	}

	for i, p := range r.Players {
		view.Players[i] = PublicPlayer{
			ID:          p.ID,
			Name:        p.Name,
			IsBot:       p.IsBot,
			CardCount:   len(p.Hand),
			Status:      p.Status,
			FinishOrder: p.FinishOrder,
		}
		if p.ID == playerID {
			handCopy := make([]Card, len(p.Hand))
			copy(handCopy, p.Hand)
			view.MyHand = handCopy
		}
	}

	if len(r.DiscardedCards) > 0 {
		discCopy := make([]Card, len(r.DiscardedCards))
		copy(discCopy, r.DiscardedCards)
		view.DiscardedCards = discCopy
	}

	if r.LastMove != nil {
		mv := *r.LastMove
		view.LastMove = &mv
	}

	return view
}

func (r *Room) markSafe(p *Player) {
	if p.Status == StatusSafe {
		return
	}
	r.SafeCount++
	p.Status = StatusSafe
	p.FinishOrder = r.SafeCount
}

func (r *Room) findNextActiveFrom(startIdx int) int {
	n := len(r.Players)
	for step := 1; step <= n; step++ {
		idx := (startIdx + step) % n
		if r.Players[idx].Status == StatusActive {
			return idx
		}
	}
	return -1
}

func (r *Room) checkGameOver() bool {
	var active []*Player
	for _, p := range r.Players {
		if p.Status == StatusActive {
			active = append(active, p)
		}
	}

	if len(active) <= 1 {
		r.Phase = PhaseFinished
		if len(active) == 1 {
			active[0].Status = StatusLoser
			r.LoserID = active[0].ID
			r.LastEvent = fmt.Sprintf("Game finished! %s is the Gulam Chor!", active[0].Name)
		}
		return true
	}
	return false
}

func (r *Room) RemovePlayer(playerID string) error {
	for i, p := range r.Players {
		if p.ID == playerID {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			r.LastEvent = fmt.Sprintf("%s left the room.", p.Name)
			return nil
		}
	}
	return errors.New("player not found")
}
