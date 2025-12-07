// Package main - This is the main program file
// The quadchecker program identifies which "quad" pattern was used to create an ASCII art rectangle
// It reads ASCII art from input, checks it against 5 different quad patterns, and outputs which one(s) match
package main

import (
	"fmt"     // For printing output
	"io"      // For reading input from user
	"os"      // For accessing operating system functions
	"sort"    // For sorting results alphabetically
	"strings" // For working with text strings
)

// ============================================
// QUAD FUNCTION EXPLANATIONS
// ============================================
// Each quad function creates a rectangle border using different characters:
// - quadA uses: o (corners), - (top/bottom), | (sides)
// - quadB uses: /, \, / (diagonals), * (other edges)
// - quadC uses: A (top corners), C (bottom corners), B (other edges)
// - quadD uses: A (top-left/bottom-left), C (top-right/bottom-right), B (other edges)
// - quadE uses: A (top-left/bottom-right), C (top-right/bottom-left), B (other edges)

// ============================================
// quadA function - Creates a rectangle with circles and lines
// ============================================
// This function takes a width and height and creates a box like this:
//
//	o---o     (for width=5, height=3)
//	|   |
//	o---o
//
// Input: width (how many characters wide), height (how many lines tall)
// Output: a string with the rectangle pattern
func quadA(width, height int) string {
	// Check if dimensions are valid (must be positive numbers)
	if width <= 0 || height <= 0 {
		return "" // Return empty string if dimensions are invalid
	}

	result := "" // Start with an empty result string that we will fill

	// Loop through each row (line) of the rectangle
	for row := 0; row < height; row++ {
		// Loop through each column (position) in the current row
		for col := 0; col < width; col++ {
			// Check if we are at a corner (top-left, top-right, bottom-left, bottom-right)
			if (row == 0 && col == 0) || (row == 0 && col == width-1) ||
				(row == height-1 && col == 0) || (row == height-1 && col == width-1) {
				result += "o" // Put 'o' at corners
			} else if (row == 0 && col > 0 && col < width-1) ||
				(row == height-1 && col > 0 && col < width-1) {
				// Check if we are on top or bottom edge (but not corners)
				result += "-" // Put '-' on top and bottom edges
			} else if (col == 0 && row > 0 && row < height-1) ||
				(col == width-1 && row > 0 && row < height-1) {
				// Check if we are on left or right edge (but not corners)
				result += "|" // Put '|' on left and right edges
			} else {
				result += " " // Put space inside the rectangle
			}
		}
		result += "\n" // Add a new line after each row
	}
	return result // Return the completed rectangle pattern
}

// ============================================
// quadB function - Creates a rectangle with diagonal lines and asterisks
// ============================================
// This function creates a box like this:
//
//	/---\     (for width=5, height=3)
//	*   *
//	\---/
//
// Input: width (how many characters wide), height (how many lines tall)
// Output: a string with the rectangle pattern
func quadB(width, height int) string {
	// Check if dimensions are valid
	if width <= 0 || height <= 0 {
		return "" // Return empty string if dimensions are invalid
	}

	result := "" // Start with empty result

	// Loop through each row
	for row := 0; row < height; row++ {
		// Loop through each column
		for col := 0; col < width; col++ {
			// Check if we are at top-left corner or bottom-right corner
			if (row == 0 && col == 0) || (row == height-1 && col == width-1) {
				result += "/" // Put '/' at these corners
			} else if (row == 0 && col == width-1) || (row == height-1 && col == 0) {
				// Check if we are at top-right corner or bottom-left corner
				result += "\\" // Put '\' at these corners
			} else if row == 0 || row == height-1 || col == 0 || col == width-1 {
				// Check if we are on any edge
				result += "*" // Put '*' on all edges
			} else {
				result += " " // Put space inside the rectangle
			}
		}
		result += "\n" // Add a new line after each row
	}
	return result // Return the completed rectangle pattern
}

// ============================================
// quadC function - Creates a rectangle with letters (A, B, C)
// ============================================
// This function creates a box like this:
//
//	AAAAA     (for width=5, height=3)
//	BBBBB
//	CCCCC
//
// Where: A = top corners and top edge, C = bottom corners and bottom edge, B = other edges
// Input: width (how many characters wide), height (how many lines tall)
// Output: a string with the rectangle pattern
func quadC(width, height int) string {
	// Check if dimensions are valid
	if width <= 0 || height <= 0 {
		return "" // Return empty string if dimensions are invalid
	}

	result := "" // Start with empty result

	// Loop through each row
	for row := 0; row < height; row++ {
		// Loop through each column
		for col := 0; col < width; col++ {
			// Check if we are at top corners or top edge
			if (row == 0 && col == 0) || (row == 0 && col == width-1) {
				result += "A" // Put 'A' at top corners
			} else if (row == height-1 && col == 0) || (row == height-1 && col == width-1) {
				// Check if we are at bottom corners
				result += "C" // Put 'C' at bottom corners
			} else if row == 0 || row == height-1 || col == 0 || col == width-1 {
				// Check if we are on any other edge
				result += "B" // Put 'B' on remaining edges
			} else {
				result += " " // Put space inside the rectangle
			}
		}
		result += "\n" // Add a new line after each row
	}
	return result // Return the completed rectangle pattern
}

// ============================================
// quadD function - Creates a rectangle with letters arranged differently from quadC
// ============================================
// This function creates a box like this:
//
//	ACCCA     (for width=5, height=3)
//	BBBBB
//	ACCCA
//
// Where: A = top-left, bottom-left, top-right, bottom-right corners
//
//	C = top-right, bottom-right corners
//	B = other edges
//
// Input: width (how many characters wide), height (how many lines tall)
// Output: a string with the rectangle pattern
func quadD(width, height int) string {
	// Check if dimensions are valid
	if width <= 0 || height <= 0 {
		return "" // Return empty string if dimensions are invalid
	}

	result := "" // Start with empty result

	// Loop through each row
	for row := 0; row < height; row++ {
		// Loop through each column
		for col := 0; col < width; col++ {
			// Check if we are at top-left corner or bottom-left corner
			if (row == 0 && col == 0) || (row == height-1 && col == 0) {
				result += "A" // Put 'A' at these corners
			} else if (row == 0 && col == width-1) || (row == height-1 && col == width-1) {
				// Check if we are at top-right corner or bottom-right corner
				result += "C" // Put 'C' at these corners
			} else if row == 0 || row == height-1 || col == 0 || col == width-1 {
				// Check if we are on any other edge
				result += "B" // Put 'B' on remaining edges
			} else {
				result += " " // Put space inside the rectangle
			}
		}
		result += "\n" // Add a new line after each row
	}
	return result // Return the completed rectangle pattern
}

// ============================================
// quadE function - Creates a rectangle with letters arranged diagonally
// ============================================
// This function creates a box like this:
//
//	ACCCA     (for width=5, height=3)
//	BBBBB
//	CAAAC
//
// Where: A = top-left and bottom-right corners
//
//	C = top-right and bottom-left corners
//	B = other edges
//
// Input: width (how many characters wide), height (how many lines tall)
// Output: a string with the rectangle pattern
func quadE(width, height int) string {
	// Check if dimensions are valid
	if width <= 0 || height <= 0 {
		return "" // Return empty string if dimensions are invalid
	}

	result := "" // Start with empty result

	// Loop through each row
	for row := 0; row < height; row++ {
		// Loop through each column
		for col := 0; col < width; col++ {
			// Check special cases with switch statement for better organization
			switch {
			case row == 0 && col == 0:
				// Top-left corner
				result += "A"
			case row == 0 && col > 0 && col < width-1:
				// Top edge (not corners)
				result += "B"
			case row == 0 && col == width-1:
				// Top-right corner
				result += "C"
			case row == height-1 && col == 0:
				// Bottom-left corner
				result += "C"
			case row == height-1 && col > 0 && col < width-1:
				// Bottom edge (not corners)
				result += "B"
			case row == height-1 && col == width-1:
				// Bottom-right corner
				result += "A"
			case row > 0 && row < height-1 && (col == 0 || col == width-1):
				// Left and right edges (middle rows)
				result += "B"
			default:
				// Inside the rectangle
				result += " "
			}
		}
		result += "\n" // Add a new line after each row
	}
	return result // Return the completed rectangle pattern
}

// ============================================
// MAIN FUNCTION - The program entry point
// ============================================
// This is where the program starts. It reads input and checks which quad it matches.
func main() {
	// Step 1: Read all input from the user (stdin)
	// This reads everything the user types or pipes into the program
	info, err := io.ReadAll(os.Stdin)
	if err != nil {
		// If there is an error reading input, show error message
		fmt.Println("Not a quad function")
		return
	}

	// Step 2: Convert the bytes we read into a string
	input := string(info)

	// Step 3: Remove the trailing newline if it exists
	// (the last character at the end should be removed if it's a newline)
	if len(input) > 0 && input[len(input)-1] == '\n' {
		input = input[:len(input)-1] // Remove the last character
	}

	// Step 4: Check if input is empty after cleaning
	if input == "" {
		fmt.Println("Not a quad function")
		return
	}

	// Step 5: Split the input into lines (each row of the rectangle)
	// This helps us understand the structure of the input
	lines := strings.Split(input, "\n")

	// Step 6: Get the width and height from the input
	// Width is the length of the first line
	// Height is the number of lines
	width := len(lines[0])
	height := len(lines)

	// Step 7: Validate that all lines have the same width
	// This ensures the rectangle is properly formatted (all rows same length)
	for _, line := range lines {
		if len(line) != width {
			// If any line has a different width, it's not a valid quad
			fmt.Println("Not a quad function")
			return
		}
	}

	// Step 8: Create a list to store all matching quad functions
	matches := []string{}

	// Step 9: Check if input matches quadA pattern
	// Generate what quadA would look like and compare it with the input
	quadAResult := quadA(width, height)
	// Remove the trailing newline from the generated pattern (to match input format)
	if len(quadAResult) > 0 && quadAResult[len(quadAResult)-1] == '\n' {
		quadAResult = quadAResult[:len(quadAResult)-1]
	}
	// If they match, add this to our matches list
	if input == quadAResult {
		matches = append(matches, fmt.Sprintf("[quadA] [%d] [%d]", width, height))
	}

	// Step 10: Check if input matches quadB pattern
	quadBResult := quadB(width, height)
	if len(quadBResult) > 0 && quadBResult[len(quadBResult)-1] == '\n' {
		quadBResult = quadBResult[:len(quadBResult)-1]
	}
	if input == quadBResult {
		matches = append(matches, fmt.Sprintf("[quadB] [%d] [%d]", width, height))
	}

	// Step 11: Check if input matches quadC pattern
	quadCResult := quadC(width, height)
	if len(quadCResult) > 0 && quadCResult[len(quadCResult)-1] == '\n' {
		quadCResult = quadCResult[:len(quadCResult)-1]
	}
	if input == quadCResult {
		matches = append(matches, fmt.Sprintf("[quadC] [%d] [%d]", width, height))
	}

	// Step 12: Check if input matches quadD pattern
	quadDResult := quadD(width, height)
	if len(quadDResult) > 0 && quadDResult[len(quadDResult)-1] == '\n' {
		quadDResult = quadDResult[:len(quadDResult)-1]
	}
	if input == quadDResult {
		matches = append(matches, fmt.Sprintf("[quadD] [%d] [%d]", width, height))
	}

	// Step 13: Check if input matches quadE pattern
	quadEResult := quadE(width, height)
	if len(quadEResult) > 0 && quadEResult[len(quadEResult)-1] == '\n' {
		quadEResult = quadEResult[:len(quadEResult)-1]
	}
	if input == quadEResult {
		matches = append(matches, fmt.Sprintf("[quadE] [%d] [%d]", width, height))
	}

	// Step 14: Check if we found any matches
	// If no quad functions matched, show "Not a quad function"
	if len(matches) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	// Step 15: Sort the matches alphabetically
	// This ensures consistent output (quadA before quadB, etc.)
	sort.Strings(matches)

	// Step 16: Print the results separated by " || "
	// Example output: [quadA] [3] [3] || [quadC] [3] [3]
	fmt.Println(strings.Join(matches, " || "))
}
