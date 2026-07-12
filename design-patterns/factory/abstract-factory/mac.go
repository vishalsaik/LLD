package main

type MacButton struct{}

func (MacButton) Render() string {
	return "[Mac Button]"
}

type MacCheckbox struct{}

func (MacCheckbox) Render() string {
	return "[Mac Checkbox]"
}

// MacFactory is the other product family. Same contract as WindowsFactory,
// deliberately incompatible products.
type MacFactory struct{}

func (MacFactory) CreateButton() Button {
	return MacButton{}
}

func (MacFactory) CreateCheckbox() Checkbox {
	return MacCheckbox{}
}
