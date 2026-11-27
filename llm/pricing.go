package llm

// Prices are microdollars per million tokens. Whole numbers on purpose:
// money cannot be summed in float, and all prices are multiples of a cent.
type Price struct {
	InputMicroPerMTok  int64
	OutputMicroPerMTok int64
}

var prices = map[string]Price{
	"claude-opus-5":    {5_000_000, 25_000_000},
	"claude-sonnet-5":  {3_000_000, 15_000_000},
	"claude-haiku-4-5": {1_000_000, 5_000_000},
	"claude-fable-5":   {10_000_000, 50_000_000},
}

// CostMicro computes the cost in microdollars. It returns an error for a
// model without a price: an unknown price means an unknown spending, and the
// whole point of the gateway is that the spending is known.
func CostMicro(model string, u Usage) (int64, error) {
	p, ok := prices[model]
	if !ok {
		return 0, ErrUnknownModel
	}
	in := int64(u.InputTokens) * p.InputMicroPerMTok / 1_000_000
	out := int64(u.OutputTokens) * p.OutputMicroPerMTok / 1_000_000
	return in + out, nil
}

// HasPrice reports whether the price of the model is known. It has to be
// asked BEFORE the call: learning about an unknown model from an error in
// the middle of a session means losing the session.
func HasPrice(model string) bool {
	_, ok := prices[model]
	return ok
}

// SetPrice registers the price of a model. For models outside the default
// table.
func SetPrice(model string, p Price) { prices[model] = p }
