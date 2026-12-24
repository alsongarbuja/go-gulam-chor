package game

import "math/rand/v2"


func (r *Room) PickBotCardIndex() (int, bool) {
	if r.Phase != PhasePlaying {
		return -1, false
	}
	cur := r.CurrentPlayer()
	tgt := r.TargetPlayer()
	if cur == nil || tgt == nil || !cur.IsBot || len(tgt.Hand) == 0 {
		return -1, false
	}
	return rand.IntN(len(tgt.Hand)), true
}
