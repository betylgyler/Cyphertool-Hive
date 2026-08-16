//This function will decrypt the encrypted text with ROT13.

func Decrypt_rot13(s string) string {
	
	var decrypt rune 
	var result string

	for _, i := range s {
		if i >= 'A' && i <= 'Z' { // Uppercase letters
			decrypt = 'A' + (i - 'A' + 13) %26 //The range is A-Z, adds 13 on every character to decrypt
		}else if i >= 'a' && i <= 'z' { // Lowercase letters
			decrypt = 'a' + (i - 'a' + 13) %26
		}else { //this is for the spaces and punctuation
			decrypt = i 
		}
		//This takes the decrypted character and adds it to result.
		result = result + string(decrypt) 
	}

	return result
}
