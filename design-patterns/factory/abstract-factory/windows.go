package main

type WindowsButton struct{}

func (WindowsButton) Render() string {
	return "[Windows Button]"
}

type WindowsCheckbox struct{}

func (WindowsCheckbox) Render() string {
	return "[Windows Checkbox]"
}

// WindowsFactory is one product family. CreateButton and CreateCheckbox
// always return the Windows-flavored pair — never mixed with Mac's.
type WindowsFactory struct{}

func (WindowsFactory) CreateButton() Button {
	return WindowsButton{}
}

func (WindowsFactory) CreateCheckbox() Checkbox {
	return WindowsCheckbox{}
}
