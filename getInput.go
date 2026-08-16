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
