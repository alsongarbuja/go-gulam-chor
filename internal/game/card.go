package game

import "math/rand/v2"

type Suit string

const (
	Spades Suit = "spades"
	Hearts Suit = "hearts"
	Clubs Suit = "clubs"
	Diamonds Suit = "diamonds"
)

type Card struct {
	Suit Suit `json:"suit"`
	Rank string `json:"rank"`
}

var (
	allSuits = []Suit{Spades, Hearts, Clubs, Diamonds}
	allRanks = []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
)

func NewGulamChorDeck() []Card {
	deck := make([]Card, 0, 49)
	for _, suit := range allSuits {
		for _, rank := range allRanks {
			if rank == "J" && suit != Spades {
				continue
			}
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}

	return deck
}

func ShuffleDeck(cards []Card) {
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
}

func RemovePairs(hand []Card) (remaining []Card, discardedRanks []string, discardedCards []Card) {
	byRank := make(map[string][]Card)
	for _, c := range hand {
		byRank[c.Rank] = append(byRank[c.Rank], c)
	}

	remaining = make([]Card, 0, len(hand))
	for rank, cards := range byRank {
		pairs := len(cards) / 2
		for i := 0; i < pairs; i++ {
			discardedRanks = append(discardedRanks, rank)
			discardedCards = append(discardedCards, cards[i*2], cards[i*2+1])
		}
		if len(cards)%2 == 1 {
			remaining = append(remaining, cards[len(cards)-1])
		}
	}

	return remaining, discardedRanks, discardedCards
}
