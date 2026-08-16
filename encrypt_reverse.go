package sprint

func encrypt_reverse(a string) string {
	result := "" // empty string

	for i := 0; i < len(a); i++ { // find the length of thhe tring in index form and start a for-loop.
		switch { // switch statemnet for comparing characters
		case a[i] <= 'z' && a[i] >= 'a': // for lower  case letters
			result += string('z' + 'a' - a[i])

		case a[i] <= 'Z' && a[i] >= 'A': // for upper  case letters
			result += string('Z' + 'A' - a[i])
<<<<<<< HEAD
=======
		
		case a[i] == ' ': // for the spaces
		result+=string(a[i])

		}
	}
	return result

}

func decrypt_reverse(a string) string {
	result := "" // empty string

	for i := 0; i < len(a); i++ { // find the length of thhe tring in index form and start a for-loop.
		switch { // switch statemnet for comparing characters
		case a[i] <= 'z' && a[i] >= 'a': // for lower  case letters
			result += string('z' + 'a' - a[i])

		case a[i] <= 'Z' && a[i] >= 'A': // for upper  case letters
			result += string('Z' + 'A' - a[i])
		
		case a[i] == ' ': // for the spaces
		result+=string(a[i])
>>>>>>> RailFence

		}
	}
	return result

}