package shopping

// Quantity represents an ingredient amount in thousandths of its unit.
type Quantity int64

// Portions represents a serving count in hundredths of a portion.
type Portions int64

// ScaleQuantity adjusts an ingredient quantity from recipePortions to plannedPortions.
// Both portion counts must be positive.
func ScaleQuantity(quantity Quantity, recipePortions, plannedPortions Portions) Quantity {
	return Quantity(int64(quantity) * int64(plannedPortions) / int64(recipePortions))
}
