package main

// Notifier is the product interface — same role as Notification in
// simple-factory, just renamed to avoid confusion between the two folders.
type Notifier interface {
	Notify(message string) error
}

// NotifierFactory is the "factory method" interface. Each implementation
// knows how to create exactly one kind of Notifier. Calling code depends
// only on this interface, never on a concrete factory or a concrete Notifier.
type NotifierFactory interface {
	CreateNotifier() Notifier
}
