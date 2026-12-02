package invoice

// Total returns the invoice amount in cents for the given quantity.
func Total(cents, quantity int) int {
	return cents * quantity
}
