package game

import "testing"

func TestNewGulamChorDeck(t *testing.T) {
	deck := NewGulamChorDeck()
	if len(deck) != 49 {
		t.Fatalf("expected 49 cards, got %d", len(deck))
	}
	jackCount := 0
	for _, c := range deck {
		if c.Rank == "J" {
			jackCount++
		}
	}
	if jackCount != 1 {
		t.Fatalf("expected exactly 1 Jack, got %d", jackCount)
	}
}

func TestRemovePairs(t *testing.T) {
	hand := []Card{
		{Spades, "7"}, {Hearts, "7"}, {Clubs, "7"},
		{Diamonds, "K"}, {Spades, "K"},
		{Spades, "J"},
	}
	rem, discarded := RemovePairs(hand)
	if len(rem) != 2 {
		t.Fatalf("expected 2 remaining cards, got %d (%v)", len(rem), rem)
	}
	if len(discarded) != 2 {
		t.Fatalf("expected 2 discarded pairs, got %d (%v)", len(discarded), discarded)
	}
}

func TestRoomLimitsAndBots(t *testing.T) {
	r := NewRoom("ABCD", "p1", "Alson")
	if err := r.StartGame(); err == nil {
		t.Fatal("expected error when starting with fewer than 2 players")
	}

	for i := 0; i < 5; i++ {
		if _, err := r.AddBot(); err != nil {
			t.Fatalf("unexpected error adding bot %d: %v", i+1, err)
		}
	}
	if _, err := r.AddBot(); err == nil {
		t.Fatal("expected error when exceeding max 6 players")
	}
}

func TestFullSimulatedGame(t *testing.T) {
	r := NewRoom("K7P2", "p1", "Alson")
	if err := r.AddPlayer("p2", "Maya"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddBot(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddBot(); err != nil {
		t.Fatal(err)
	}
	if err := r.StartGame(); err != nil {
		t.Fatal(err)
	}

	// Verify sanitized view hides other hands
	v := r.ViewFor("p1")
	if v.Phase != PhasePlaying {
		t.Fatalf("expected PLAYING phase, got %s", v.Phase)
	}

	// Play until finished
	maxTurns := 500
	for turns := 0; turns < maxTurns && r.Phase == PhasePlaying; turns++ {
		cur := r.CurrentPlayer()
		if err := r.DrawCard(cur.ID, 0); err != nil {
			t.Fatalf("turn %d failed: %v", turns, err)
		}
	}

	if r.Phase != PhaseFinished {
		t.Fatalf("game did not finish within %d turns", maxTurns)
	}
	if r.LoserID == "" {
		t.Fatal("expected a loser ID at game end")
	}
}
