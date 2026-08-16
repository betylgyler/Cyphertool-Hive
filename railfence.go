/*
Rail Fence Cypher function
*/


package main

// import("fmt")

func encrypt_railfence(s string, railsNum int) string{

	// Declares and initiates parameters
	var wordLen int = 0
	var charStr string = ""	
	var railIndex int = 0
	var flagUp bool = true
	var encryptedStr string = ""
	
	rails := make([]string,railsNum)	// declares 2d-slice with  for the encryption because array cannot be used here
	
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
	rails := make([]string,railsNum)	// declares 2d-slice with  for the encryption because array cannot be used here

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

				if charIndex < wordLen-1 {
					charIndex ++
				}
				
			} 

		}
	
	}

	decryptedString = string(decryptByte)



	return decryptedString

}
