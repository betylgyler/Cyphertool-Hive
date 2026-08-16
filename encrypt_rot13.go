//This function will encrypt the user's text with ROT13.

func Encrypt_rot13(s string) string {
	
	var encrypt rune 
	var result string

	for _, i := range s {
		if i >= 'A' && i <= 'Z' { // Uppercase letters
			encrypt = 'A' + (i - 'A' + 13) %26 //The range is A-Z, adds 13 on every character to encrypt
		}else if i >= 'a' && i <= 'z' { // Lowercase letters
			encrypt = 'a' + (i - 'a' + 13) %26
		}else { //this is for the spaces and punctuation
			encrypt = i 
		}
		//This takes the encrypted character and adds it to result.
		result = result + string(encrypt)
	}

	return result
}
