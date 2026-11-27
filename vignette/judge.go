package vignette

// The judge is a COLD adjudicator: it turns the player's free input into a
// typed Ruling, blind to the player's wishes and to the secret of the scene
// (it does not see the truth). The core then carries out the verdict with an
// honest die. The idle case / the delimiter / the meta-insurance live HERE —
// as robustness and hygiene (so the player does not lose on garbage/a typo
// and so an injection does not reach the narrative), and NOT as protection
// from a hostile player: anti-leak is held by the construction (the Master
// does not get the truth), not by these filters (ADR-0007/0009).

// JudgeObject — a present object of the scene (what is visible), for matching
// the target.
type JudgeObject struct {
	ID   string
	Name string
}

// JudgeView — what the judge sees: the present objects, the position, the
// atmosphere, the physical context. Neither the truth nor the closed tiers
// are here.
type JudgeView struct {
	Objects  []JudgeObject
	Position string
	Ambient  string
	OffPath  bool
	Mire     int
}

// Judge — turns the player's phrase into a Ruling.
type Judge interface {
	Rule(text string, v JudgeView) Ruling
}
