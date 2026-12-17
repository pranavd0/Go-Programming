/*
 * File Name        : read_full_line_name.go
 * Description      : Accepts a full-line string (including spaces) from standard input using bufio.NewScanner and prints it.
 * Author           : Pranav Dhawale
 * Input            : Line of text from user (e.g., Pranav Dhawale)
 * Output           : Your Name is : Pranav Dhawale
 * Algorithm        : Initialize bufio.NewScanner(os.Stdin), read line with reader.Scan() and reader.Text(), then print output.
 * Time Complexity  : O(n) where n is the length of the input line
 * Space Complexity : O(n)
 * Dependencies     : Standard library packages bufio, fmt, os
 */

package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	var name string = ""
	reader := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter Your Name:\n")
	reader.Scan() //bufio reader can read the whole line input into a single variable

	name = reader.Text()

	fmt.Println("Your Name is :", name)
}
