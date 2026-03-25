package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Initialize the menu items using the food struct
	burger := food{preptime: 15}
	chips := food{preptime: 10}
	nuggets := food{preptime: 12}

	// Match the order string to the correct struct value
	if order == "burger" {
		return burger.preptime
	} else if order == "chips" {
		return chips.preptime
	} else if order == "nuggets" {
		return nuggets.preptime
	}

	// Return 404 if the item doesn't exist
	return 404
}
