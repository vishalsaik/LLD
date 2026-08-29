package main

func main() {
	processor := &NavigatorProcessor{}

	processor.SetStrategy(&DrivingStrategy{})
	processor.Process("Delhi", "Mumbai")

	processor.SetStrategy(&WalkingStrategy{})
	processor.Process("Delhi", "Mumbai")

	processor.SetStrategy(&CyclingStrategy{})
	processor.Process("Delhi", "Mumbai")
}
