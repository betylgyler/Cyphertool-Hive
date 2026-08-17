# Cypher-Tool Project
## Team
Stefanus Wirdatmadja, Betül Güler, Aida Kokko

## Project Contribution
* Interface (Welcome Screen): Stefanus Wirdatmadja
* ROT13: Aida Kokko
* Reverse: Betül Güler
* Rail Fence: Stefanus Wirdatmadja
* Test & Verification: Aida Kokko

## Project Description
* This is a program that encrypts and decrypts a secret message using three different techniques, such as ROT13, reverse, and rail fence. We divide the task by function. Aida for the ROT13 function, Betül for the Reverse function, and Stefanus for the Rail Fence, GetInput, and main function.

### ROT13
This uses similar logic with the ShiftBy task. But, in this task, we need to encrypt and decrypt the user's text by adding 13 for ROT13 and the range is ‘a’ to ‘z’. 

#### Statement used
* **For loop range:** This is to check every character with the range ‘a’ to ‘z’, %26 so it won't go beyond the range required which is until z(25).
* **Else:** Will take care of the spaces and punctuation.

#### Tools
* **encrypt_rot13.go:** This encrypts the text given by the user with ROT13, this function also takes care of the lowercase, uppercase, and special characters like (space, comma, punctuation, etc.)

#### Example of encryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
1

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
1

Enter the message:
Hive Helsinki

Encrypted message using ROT13:
Uvir Uryfvaxv
```

* **decrypt_rot13.go:** This decrypts the text the user wants to decrypt by adding 13 to the rune value of the given text to decrypt.

#### Example of decryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
2

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
1

Enter the message:
Uvir Uryfvaxv 

Decrypted message using ROT13:
Hive Helsinki

```

### Reverse
Used the same logic as reverseAlphabetValue task, but this time used a case-statement and a for-loop. Since we need a string in return, I found the reverse letters of both upper and lower cases. I also made sure spaces were included as well. 

#### Tools
* **encrypt_reverse.go:** takes a string of letters (it could be even a sentence) and then reverses it. 

#### Example of encryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
1    

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
2

Enter the message:
Hive Helsinki

Encrypted message using Reverse:
Srev Svohrmpr
```

* **decrypt_reverse.go:** takes the string again and reverses to original.  

#### Example of decryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
2

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
2

Enter the message:
Srev Svohrmpr

Decrypted message using Reverse:
Hive Helsinki
```

### Rail Fence
This cypher method using the zigzag structure for encryption. It requires 2 inputs, the message that we want to encrypt/decrypt, and the key (integer) to determine the amount of rows/rails.

#### How the encryption works
![This is an alt text.](https://user-images.githubusercontent.com/102183224/191761175-4e4f2b76-1702-4ada-93cf-de238915a7d8.png "This is a sample image.")

#### Tools
* **encrypt_railfence.go:** I used slice instead of array in Go because slice is more flexible. Array should be defined by constant, while slice can be defined by variable parameter. 

### Restrictions
The key should be a positive integer greater than 1.

#### Example of encryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
1

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
3

Enter cypher key (key > 1):
4

Enter the message:
I am studying at Hive Helsinki

Encrypted message using Rail Fence:
Itgil sun Hvesia dia eHikmyt n
```

* **decrypt_railfence.go:** This function is more complex because I used slice and I have to make the template zigzag pattern to determine the position of each character. Then I put the corresponding character to the position in different slice with data type of "byte".

#### Example of decryption

```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
2

Select cypher (1/2/3):
1. ROT13.
2. Reverse.
3. Rail Fence.
3

Enter cypher key (key > 1):
4

Enter the message:
Itgil sun Hvesia dia eHikmyt n

Decrypted message using Rail Fence:
I am studying at Hive Helsinki
```
#### Future Improvements

```
**1.Encrypt > 3.Rail Fence > Key**
***If user enters number+characters on the key section:*** A warning message should appear "WARNING: Invalid input! Please input number only."
```
