//This function is for ShiftBy encryption. Before validating the input, it has 
//To be trimmed (remove whitespaces from the beginning and the end of the input)

func Encrypt_rot13(s string) string {
	
	var encrypt rune 
	var result string

	for _, i := range s {
		if i >= 'A' && i <= 'Z' { // Uppercase letters
			encrypt = 'A' + (i - 'A' + 13) %26 //The range is A-Z, adds 13 on every character to encrypt
		}else if i >= 'a' && i <= 'z' { // Lowercase letters
			encrypt = 'a' + (i - 'a' + 13) %26
		}else {
			encrypt = i 
		}

		result = result + string(encrypt)
	}

	return result
}
