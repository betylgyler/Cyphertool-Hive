package main

import (
	"fmt"
	"bufio"
	"os"
	// "strconv"
	// "strings"
)


// Main logic, envoking other functions
func main() {

	var operationName, cypherName, message string
	var toEncrypt bool
	var railsNum int
	var resultString string

	toEncrypt, cypherName, message, railsNum = getInput()
	switch toEncrypt {
		case true:
			operationName = "Encrypted"
		case false:
			operationName = "Decrypted"
	}

	if toEncrypt {
		switch cypherName {
		case "ROT13":
			resultString = encrypt_rot13(message)
		case "Reverse":
			resultString = encrypt_reverse(message)
		case "Rail Fence":
			resultString = encrypt_railfence(message, railsNum)
		}

	} else {
		switch cypherName {
		case "ROT13":
			resultString = decrypt_rot13(message)
		case "Reverse":
			resultString = decrypt_reverse(message)
		case "Rail Fence":
			resultString = decrypt_railfence(message, railsNum)
		}
	}
	fmt.Printf("%s message using %s:\n", operationName, cypherName)
	fmt.Println(resultString)

	
}

// Get the input data required for the operation
func getInput() (toEncrypt bool, encoding string, message string, railsNum int) {
	var operationNum, cypherNum int = 0, 0

	
	fmt.Printf("Welcome to the Cypher Tool!\n\n")

	// Continues loop until it gives the valid input
	for true{
		fmt.Println("Select operation (1/2):")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.")
		fmt.Scan(&operationNum)
		fmt.Println()

		// Choose the operation (encrypt or decrypt)
		if operationNum==1 || operationNum==2 {
			
			switch operationNum {
			case 1:
				toEncrypt = true
			case 2:
				toEncrypt = false
			}

			break
		// error message if the input is not 1 or 2
		} else {
			fmt.Printf("WARNING: Invalid input! Please input only 1 or 2.\n\n")
			continue
		}

	}
	
	// Continues loop until it gives the valid input
	for true{
		fmt.Println("Select cypher (1/2/3):")
		fmt.Println("1. ROT13.")
		fmt.Println("2. Reverse.")
		fmt.Println("3. Rail Fence.")
		fmt.Scan(&cypherNum)
		fmt.Println()

		// chooses the cypher type
		if cypherNum==1 || cypherNum==2 {
			switch cypherNum {
			case 1:
				encoding = "ROT13"
			case 2:
				encoding = "Reverse"
				
			}
			break
		
		// for railfence type, there is another requirement which is key number
		} else if cypherNum==3{
			encoding = "Rail Fence"

			for true {
				fmt.Println("Enter cypher key (key > 1):")
				fmt.Scan(&railsNum)

				// gives error warning if the key input is 0 or negative value
				if railsNum <= 1 {
					fmt.Printf("WARNING: Invalid input! Please input numbers greater than 1.\n\n")
					continue
				} else {
					break
				}
			}
			
		} else {
			// warning input if the cypher type is not 1 of the 3 options
			fmt.Printf("WARNING: Invalid input! Please input only 1 or 2 or 3.\n\n")
			continue
		}
		fmt.Println()
		break
	}

	// obtains the message to be encrypted
	fmt.Println("Enter the message:")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	message = scanner.Text()
	fmt.Println()

	return toEncrypt, encoding, message, railsNum
}

// Encrypt the message with rot13
func encrypt_rot13(s string) string {
	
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

// Encrypt the message with reverse
func encrypt_reverse(a string) string {
	result := "" // empty string

	for i := 0; i < len(a); i++ { // find the length of thhe tring in index form and start a for-loop.
		switch { // switch statemnet for comparing characters
		case a[i] <= 'z' && a[i] >= 'a': // for lower  case letters
			result += string('z' + 'a' - a[i])

		case a[i] <= 'Z' && a[i] >= 'A': // for upper  case letters
			result += string('Z' + 'A' - a[i])
		
        default: // for the spaces and special characters
		result+=string(a[i])

		}
	}
	return result

}

// Encrypt the message with railfence
func encrypt_railfence(s string, railsNum int) string{

	// Declares and initiates parameters
	var wordLen int = 0
	var charStr string = ""	
	var railIndex int = 0
	var flagUp bool = true
	var encryptedStr string = ""
	
	rails := make([]string,railsNum)	// declares slice with  for the encryption because array cannot be used here
	
	wordLen = len(s)
	for charIndex:=0; charIndex<wordLen; charIndex++{
		charStr = string(s[charIndex])	// gets the char one by one from in the input
		
		rails[railIndex] += charStr

		if flagUp {
			railIndex++
		} else {
			railIndex--
		}

			// if we are in the highest/maximum rail, go to reverse direction
			if railIndex == railsNum-1 {
				flagUp = false
			
			// if we are in the lowest/minimum rail, go to reverse direction
			} else if railIndex == 0 {
				flagUp = true

			// default, do nothing
			} else {
				flagUp = flagUp
			}
	}

	// Concatenates the slices' element to form final string (encrypted string)
	for railIndex:=0; railIndex < railsNum; railIndex++ {
		encryptedStr += rails[railIndex]
	}
	// fmt.Println(rails[0][0], rails[0][1])
	// fmt.Println(rails[0]+rails[1]+rails[2])
	return encryptedStr
}

// Decrypt the message with rot13
func decrypt_rot13(s string) string {
	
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

// Decrypt the message with reverse
func decrypt_reverse(a string) string {
	result := "" // empty string

	for i := 0; i < len(a); i++ { // find the length of thhe tring in index form and start a for-loop.
		switch { // switch statemnet for comparing characters
		case a[i] <= 'z' && a[i] >= 'a': // for lower  case letters
			result += string('z' + 'a' - a[i])

		case a[i] <= 'Z' && a[i] >= 'A': // for upper  case letters
			result += string('Z' + 'A' - a[i])
		
        default: // for the spaces and special characters
		result+=string(a[i])

		}
	}
	return result

}

// Decrypt the message with railfence
func decrypt_railfence(s string, railsNum int) string{

	var wordLen int = 0
	// var railIndex int = 0
	var flagUp bool = true
	var icon string = "+"
	var selRail int = 0
	var railLen int = 0
	var selChar byte
	var tempString string = ""
	var decryptedString string = ""


	wordLen = len(s)
	rails := make([]string,railsNum)	// declares slice with  for the encryption because array cannot be used here

	// creates slice template
	for charIndex:=0; charIndex<wordLen; charIndex++{

		// finds which rail to put the '+' sign
		
		for railIndex:=0; railIndex<railsNum; railIndex++{
			if railIndex == selRail {
				icon = "+"
			} else {
				icon = "-"
			}

			rails[railIndex] += icon
		}

		// sets the direction up or down
		if selRail == 0 {
			flagUp = true
		} else if selRail == railsNum-1 {
			flagUp = false
		}

		// determines the increment or decrement to put the '+' sign
		if flagUp {
			selRail++
		} else {
			selRail--
		}

		// for railIndex:=0; railIndex<railsNum; railIndex++{
		// 	fmt.Println(rails[railIndex])
		// }

	}

	decryptByte := make([]byte, wordLen)
	charIndex := 0
	// putting the characters to the correct places in slices
	// loop for rails from 0 to the last rail
	for railIndex:=0; railIndex<railsNum; railIndex++{
		railLen = len(rails[railIndex])	// obtains the rail length
		tempString = rails[railIndex]
		
		// loop through every character in a rail to find the position of "+"
		for i:=0; i<railLen; i++{
			selChar = s[charIndex]

			// if positive is found, put the char to the dycryptByte slice (position-wise)
			if string(tempString[i]) == "+" {
				decryptByte[i] = selChar

				// next character if the position of the previous character has been discovered
				if charIndex < wordLen-1 {
					charIndex ++
				}
				
			} 

		}
	
	}

	decryptedString = string(decryptByte)



	return decryptedString

}

