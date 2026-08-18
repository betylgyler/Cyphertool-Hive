# Cypher Tool
A cypher tool is an online application used in cryptography to encrypt, decrypt, encode, or decode hidden messages. In this project we used three techniques, such as ROT13, reverse, and rail fence. 

## Tools
* **ROT13:** Rotate by 13 Places (Encrypt and Decrypt)
* **Reverse:** String Reversal (Encrypt and Decrypt)
* **Rail Fence:** Zigzag Transposition (Encrypt and Decrypt)

### ROT13 (Rotate by 13 Places)
* **How it works:** Replaces each letter with the 13th letter that follows it in the alphabet. Because the alphabet has 26 letters, applying ROT13 twice gives you the original text back.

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

### Reverse (String Reversal)
Reverse technique flips the entire sequence of characters backwards from the last letter to the first. 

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

### Rail Fence (Zigzag Transposition)
This technique writes diagonally across a chosen number of "rails" (rows), then reads off the characters row by row.

#### How the encryption works
![This is an alt text.](https://user-images.githubusercontent.com/102183224/191761175-4e4f2b76-1702-4ada-93cf-de238915a7d8.png "This is a sample image.")

### Restrictions
* The key should be a positive integer greater than 1.
* The key should be less than the input. Otherwise, the encryption will be useless since it will output the same as input.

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
### Future Improvements on the code

**Encrypt > Rail Fence > Key**

If user enters **num + ch** on the key section <Please enter a key>: 
A warning message should show 
"WARNING: Invalid input! Please input number only."

