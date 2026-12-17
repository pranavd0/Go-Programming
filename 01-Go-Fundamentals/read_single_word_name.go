/*
 * File Name        : read_single_word_name.go
 * Description      : Accepts a single whitespace-delimited name token from standard input using fmt.Scan and prints it.
 * Author           : Pranav Dhawale
 * Input            : Single-word string from user (e.g., Pranav)
 * Output           : Your Name is : Pranav
 * Algorithm        : Prompt user with fmt.Print(), read one token via fmt.Scan(&name), and print via fmt.Println().
 * Time Complexity  : O(n) where n is the length of the input token
 * Space Complexity : O(n)
 * Assumptions      : fmt.Scan stops reading at whitespace; use bufio.NewScanner for multi-word lines.
 */

package main

import "fmt"

func main() {
	var name string = "" // In Go language, a string is a sequence of characters. It can contain whitespaces as well as multiple words.

	fmt.Print("Enter Your Name: ")
	fmt.Scan(&name) // fmt.Scan is used to accept a single word separated by whitespaces.

	fmt.Println("Your Name is :", name)
}
