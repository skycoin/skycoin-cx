package packageloader

// Contains reports whether list holds element.
func Contains[Element comparable](list []Element, element Element) bool {
	for _, elem := range list {
		if elem == element {
			return true
		}
	}
	return false
}

// DuplicatesRemove returns list without its repeated elements, in order.
func DuplicatesRemove[Element comparable](list []Element) []Element {
	var newList []Element
	for _, elem := range list {
		if !Contains(newList, elem) {
			newList = append(newList, elem)
		}
	}
	return newList
}
