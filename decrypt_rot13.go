//This function is for ShiftBy decryption.

func Decrypt_rot13(s string) string {
	
	var decrypt rune 
	var result string

	for _, i := range s {
		if i >= 'A' && i <= 'Z' { // Uppercase letters
			decrypt = 'A' + (i - 'A' + 13) %26 //The range is A-Z, subtracts 13 on every character to decrypt
		}else if i >= 'a' && i <= 'z' { // Lowercase letters
			decrypt = 'a' + (i - 'a' + 13) %26
		}else {
			decrypt = i 
		}

		result = result + string(decrypt)
	}

	return result
}
