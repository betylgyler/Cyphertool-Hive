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

	// rails := make([]string, railsNum)
	// // rails[0][0] = "test"
	// // rails[0][1] = "again"
	// rails[0] = "Test"
	// rails[1] = "again"
	// rails[0] += "again"
	// rails[0] += rails[1]

	// Concatenates the slices' element to form final string (encrypted string)
	for railIndex:=0; railIndex < railsNum; railIndex++ {
		encryptedStr += rails[railIndex]
	}
	// fmt.Println(rails[0][0], rails[0][1])
	// fmt.Println(rails[0]+rails[1]+rails[2])
	return encryptedStr
}


