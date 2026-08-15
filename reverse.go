package sprint

func Reverse(a rune, b rune) string {

	numberA := string('z' + 'a' - a)
	numberB := string('z' + 'a' - b)
	return numberA + numberB

}