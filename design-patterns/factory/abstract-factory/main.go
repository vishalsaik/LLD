package main

import "fmt"

// newGUIFactory is the one place that picks which family to use — a small,
// low-churn decision (how many OSes do you realistically support?), unlike
// simple-factory's switch, which grows every time a new product is added.
func newGUIFactory(os string) (GUIFactory, error) {
	switch os {
	case "windows":
		return WindowsFactory{}, nil
	case "mac":
		return MacFactory{}, nil
	default:
		return nil, fmt.Errorf("unsupported os: %s", os)
	}
}

// renderUI only ever talks to GUIFactory, Button, and Checkbox — it never
// references WindowsButton, MacCheckbox, etc. by name.
func renderUI(factory GUIFactory) {
	button := factory.CreateButton()
	checkbox := factory.CreateCheckbox()
	fmt.Println(button.Render())
	fmt.Println(checkbox.Render())
}

func main() {
	for _, os := range []string{"windows", "mac"} {
		factory, err := newGUIFactory(os)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("--- %s ---\n", os)
		renderUI(factory)
	}
}
