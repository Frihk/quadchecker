# Quick Start Guide - Quadchecker

## Files You Have

```
quadchecker/
├── go.mod                    # Module definition
├── main.go                   # The main checker program (fully commented)
├── README.md                 # Detailed documentation
├── quadA, quadB, quadC, quadD, quadE  # Test executables (optional)
└── quadA.go, quadB.go, etc.          # Source code for executables (optional)
```

## Quick Commands

### Build the checker

```bash
cd /home/mightpush/test-go/quadchecker
go build -o quadchecker main.go
```

### Test it

```bash
# Test 1: quadA
./quadA 3 3 | go run main.go
# Output: [quadA] [3] [3]

# Test 2: Multiple matches
./quadC 1 1 | go run main.go
# Output: [quadC] [1] [1] || [quadD] [1] [1] || [quadE] [1] [1]

# Test 3: Invalid
echo "0 0" | go run main.go
# Output: Not a quad function
```

## Understanding the Code

### Main Functions (in main.go)

| Function  | Character Used      | Purpose                                    |
| --------- | ------------------- | ------------------------------------------ |
| `quadA()` | o, -, \|            | Generates pattern for comparison           |
| `quadB()` | /, \, \*            | Generates pattern for comparison           |
| `quadC()` | A, B, C             | Generates pattern for comparison           |
| `quadD()` | A, B, C (different) | Generates pattern for comparison           |
| `quadE()` | A, B, C (diagonal)  | Generates pattern for comparison           |
| `main()`  | N/A                 | Reads input, finds matches, prints results |

### Main Steps in main()

1. Read input from user
2. Remove trailing newline
3. Extract dimensions (width, height)
4. Validate all lines have same width
5. Generate all 5 patterns
6. Compare with input
7. Sort matches alphabetically
8. Print results

## Why Function Names Are Different

| Location | Function Names                    | Reason                         |
| -------- | --------------------------------- | ------------------------------ |
| main.go  | quadA, quadB, quadC, quadD, quadE | Main program checker functions |
| quadA.go | genA (inside)                     | Test file generator function   |
| quadB.go | genB (inside)                     | Test file generator function   |
| etc.     | etc.                              | etc.                           |

**Important:** When you compile `quadA.go` with `go build -o quadA quadA.go`, it creates an executable named `quadA`. The function inside (`genA`) doesn't matter for the executable name - the `-o` flag sets the output name.

## Common Mistakes to Avoid

❌ **Wrong:** Running the program without piping input

```bash
go run main.go
# This just waits for input - not useful
```

✅ **Correct:** Pipe a quad program's output into the checker

```bash
./quadA 5 3 | go run main.go
```

---

❌ **Wrong:** Modifying the logic in quadA() but not in genA()

```go
// This would cause tests to fail - the outputs wouldn't match!
```

✅ **Correct:** Keep the logic identical in both places

---

❌ **Wrong:** Changing function names in main.go

```go
func myQuadA() // Wrong - it's hard-coded as quadA in main
```

✅ **Correct:** Keep function names as quadA, quadB, etc.

## What Each Test Shows

| Test   | Command                                | What It Tests            |
| ------ | -------------------------------------- | ------------------------ |
| Test 1 | `./quadA 3 3 \| go run main.go`        | Single quad matches      |
| Test 2 | `./quadC 1 1 \| go run main.go`        | Multiple quads can match |
| Test 3 | `echo "0 0" \| go run main.go`         | Invalid input handling   |
| Test 4 | `echo "o--o\n\|\no" \| go run main.go` | Malformed input handling |

## Explanation For Your Team

### What the program does

"This program identifies which of 5 different ASCII art patterns (called quadA, quadB, quadC, quadD, quadE) was used to create a rectangle. You give it an ASCII rectangle, and it tells you which pattern it matches."

### How it works (simple version)

"It generates all 5 patterns with the same size as your input, compares them, and tells you which one(s) match."

### The 5 patterns

- **quadA**: Uses o for corners, - for top/bottom, | for sides
- **quadB**: Uses /, \, and \* for edges
- **quadC**: Uses A for top, C for bottom, B for sides
- **quadD**: Uses A for left side, C for right side, B for top/bottom
- **quadE**: Uses A diagonally, C diagonally, B for other edges

### Why we created separate test files

"We made quadA, quadB, quadC, quadD, quadE programs so we can generate test patterns. Instead of manually typing rectangles, we just run `./quadA 3 3` to get a 3×3 quadA pattern."

### About the different function names

"In main.go we have functions named quadA, quadB, etc. (the checker). In the test files, we use functions named genA, genB, etc. (the generators). This is just naming convention - it helps people understand these are different things: one checks, one generates."

---

## File Sizes

- `main.go`: ~16 KB (includes all comments and explanations)
- `go.mod`: ~28 bytes
- `README.md`: ~12 KB
- Each quad executable: ~2.3 MB (compiled binary)
- Each quad.go source: ~500-700 bytes

**Tip:** You can delete the .go source files if you want to save space - the executables work without them!

---

## Next Steps

1. **Understand the code:** Read main.go with all the comments
2. **Run tests:** Try the commands in the Quick Commands section
3. **Experiment:** Try `./quadB 4 2` or other dimensions
4. **Show others:** Use the explanations above when presenting to your team

---

## Quick Facts

- Written in: Go (golang)
- Number of patterns: 5
- Needs: go 1.21 or later
- Input method: stdin (piped input)
- Output format: `[quadX] [width] [height]` or "Not a quad function"
- Works on: Linux, Mac, Windows (with Go installed)
