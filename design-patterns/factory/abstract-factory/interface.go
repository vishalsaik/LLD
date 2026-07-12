package main

// Button and Checkbox are the product interfaces. A single GUIFactory
// always produces one of each — the two are guaranteed to come from the
// same family, unlike factory-method, which only guarantees one product
// at a time.
type Button interface {
	Render() string
}

type Checkbox interface {
	Render() string
}

// GUIFactory creates a whole family of related products. Nothing in this
// package lets a caller mix a WindowsButton with a MacCheckbox — whichever
// GUIFactory you hold, both CreateButton and CreateCheckbox come from it.
type GUIFactory interface {
	CreateButton() Button
	CreateCheckbox() Checkbox
}
