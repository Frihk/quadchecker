# Presenter's Guide - Explaining Quadchecker to Your Team

This guide helps you explain the quadchecker program to others in simple, clear terms.

---

## Part 1: The Big Picture (2-3 minutes)

### What is Quadchecker?

"Imagine you have 5 different machines that print rectangles. Each machine uses different symbols:

- Machine A uses circles and lines
- Machine B uses slashes and asterisks
- Machine C uses the letters A, B, C
- Machine D uses letters arranged differently
- Machine E uses letters arranged differently again

Now, someone gives you a printed rectangle but doesn't tell you which machine printed it. The quadchecker program figures out which machine created it by comparing the pattern."

### Real World Analogy

"Think of it like handwriting recognition:

1. You see handwriting on a page
2. You compare it to 5 known people's handwriting samples
3. You figure out who wrote it
4. Quadchecker does the same thing with ASCII rectangles"

---

## Part 2: The 5 Patterns (5 minutes)

Show these examples one by one:

### Pattern 1: quadA (Simple Box)

```
o---o
|   |
o---o
```

"This uses circles for corners and lines for edges. Simple and clean."

### Pattern 2: quadB (Fancy Corners)

```
/---\
*   *
\---/
```

"This uses diagonal slashes for corners and asterisks for edges. More decorative."

### Pattern 3: quadC (Letters - Top/Bottom)

```
AAA
BBB
CCC
```

"This uses the letter A at the top, C at the bottom, and B for other edges."

### Pattern 4: quadD (Letters - Left/Right)

```
ACC
BCC
ACC
```

"This uses A on the left side, C on the right side, and B for top/bottom. Notice how it's different from quadC."

### Pattern 5: quadE (Letters - Diagonal)

```
ACC
BAB
CAA
```

"This uses A diagonally and C diagonally. The most different looking."

**Key Point:** "Sometimes patterns are so similar that a rectangle can match more than one pattern!"

---

## Part 3: How the Program Works (3-4 minutes)

### The Process (Show as you explain)

1. **Input**: Someone pipes a rectangle into the program

   ```bash
   ./quadA 5 3 | go run main.go
   ```

2. **Reading**: The program reads the ASCII art

   ```
   o---o
   |   |
   o---o
   ```

3. **Analyzing**: It figures out the dimensions (width=5, height=3)

4. **Generating**: It creates all 5 patterns with those dimensions

5. **Comparing**: It checks which patterns match the input

6. **Outputting**: It tells you which pattern(s) matched
   ```
   [quadA] [5] [3]
   ```

### What Makes It Smart

"The program doesn't just do a string search. It actually generates all 5 patterns from scratch and compares them pixel-by-pixel with the input. That's why it works perfectly - no guessing involved!"

---

## Part 4: Live Demonstration (5-10 minutes)

### Demo Setup

```bash
cd /home/mightpush/test-go/quadchecker
go build -o quadchecker main.go
```

### Demo 1: Single Pattern Match

```bash
./quadA 3 3 | go run main.go
```

**Expected:** `[quadA] [3] [3]`

**Explanation:** "We ran quadA with a 3×3 size, piped it through the checker, and it correctly identified it as quadA."

### Demo 2: Multiple Matches

```bash
./quadC 1 1 | go run main.go
```

**Expected:** `[quadC] [1] [1] || [quadD] [1] [1] || [quadE] [1] [1]`

**Explanation:** "Look at this! A 1×1 rectangle matches all three: quadC, quadD, and quadE. That's because with just one character, you can't see the difference between the patterns. The results are sorted alphabetically."

### Demo 3: Different Patterns

```bash
./quadB 5 3 | go run main.go
```

**Expected:** `[quadB] [5] [3]`

**Explanation:** "Different input, different output. This one only matches quadB."

### Demo 4: Invalid Input

```bash
echo "0 0" | go run main.go
```

**Expected:** `Not a quad function`

**Explanation:** "The program validates the input. It knows that 0 0 isn't a valid rectangle, so it returns 'Not a quad function'."

### Demo 5: Malformed Input

```bash
echo -n "o--o"$'\n'"|"$'\n'"o" | go run main.go
```

**Expected:** `Not a quad function`

**Explanation:** "This input has lines of different lengths, so it's not a valid rectangle. The program catches that and rejects it."

---

## Part 5: The Code (10 minutes)

### Walk Through main.go

#### Point 1: The Five Quad Functions

```go
func quadA(width, height int) string { ... }
func quadB(width, height int) string { ... }
// ... etc
```

"Each function takes a width and height and returns a string with the pattern."

#### Point 2: The Main Function - Input Reading

```go
info, err := io.ReadAll(os.Stdin)
input := string(info)
```

"First, we read all the input from the user. Simple."

#### Point 3: Dimension Extraction

```go
lines := strings.Split(input, "\n")
width := len(lines[0])
height := len(lines)
```

"We split the input into lines, then figure out the width and height."

#### Point 4: Validation

```go
for _, line := range lines {
    if len(line) != width {
        fmt.Println("Not a quad function")
        return
    }
}
```

"We check that all lines have the same width. If not, it's invalid."

#### Point 5: Pattern Comparison

```go
quadAResult := quadA(width, height)
if len(quadAResult) > 0 && quadAResult[len(quadAResult)-1] == '\n' {
    quadAResult = quadAResult[:len(quadAResult)-1]
}
if input == quadAResult {
    matches = append(matches, fmt.Sprintf("[quadA] [%d] [%d]", width, height))
}
```

"For each pattern, we generate it, trim the newline, and compare with input."

#### Point 6: Output

```go
sort.Strings(matches)
fmt.Println(strings.Join(matches, " || "))
```

"We sort the matches alphabetically and print them separated by ' || '."

**Key Insight:** "The program is very straightforward - it just generates, compares, and outputs. The comments explain every step!"

---

## Part 6: Creating Test Files (5 minutes)

### Why We Need Them

"To test the checker, we need a way to generate valid quad patterns. We created 5 separate programs (quadA, quadB, etc.) that do this."

### Important: Different Function Names

"Here's something interesting:

- In main.go, we have: `func quadA()`, `func quadB()`, etc.
- In quadA.go, we have: `func genA()`, `func genB()`, etc.

Why the difference? Because:

1. The checker uses quadA, quadB functions
2. The test generators use genA, genB functions
3. When we compile with 'go build -o quadA', the executable is named quadA (not genA)
4. This naming helps us understand the difference: quadA is the checker, genA is the generator"

### How They're Built

Show the build commands:

```bash
go build -o quadA quadA.go
go build -o quadB quadB.go
# ... etc
```

"Each .go file becomes an executable with the same name."

### After Building

"You can delete the .go files if you want to save space. The executables work independently."

---

## Part 7: Teaching Points to Emphasize

### 1. Pattern Recognition

"This is a great example of comparing known patterns against unknown input."

### 2. Input Validation

"The program checks that input is valid before processing it. This prevents crashes."

### 3. Edge Cases

"The fact that different patterns can match the same rectangle (like 1×1) is interesting. It shows the limits of pattern recognition."

### 4. Code Comments

"Notice how main.go has very detailed comments explaining what each part does. Good code comments are essential!"

### 5. Function Organization

"The code is organized clearly: 5 pattern functions, then a main function that uses them all."

### 6: Sorting Results

"When multiple matches exist, we sort them alphabetically. This ensures consistent output."

---

## Part 8: Common Questions & Answers

### Q: Why have two sets of functions (checker and generator)?

**A:** "The checker generates patterns to compare against input. The generators are separate programs for testing. They must produce the same output, which we verify by running tests."

### Q: What if the input is really large?

**A:** "The program should handle it fine. It's just comparing strings, and modern computers can handle that quickly even for large rectangles."

### Q: Can you add more quad patterns?

**A:** "Yes! You'd add:

1. A new function in main.go (e.g., `quadF`)
2. A new test file (e.g., `quadF.go`)
3. Logic to check and compare it
4. Make sure the logic in both is identical"

### Q: What if I type the rectangle wrong?

**A:** "If the lines have different widths or the pattern doesn't match any known quad, you get 'Not a quad function'."

### Q: Why does it use functions at all? Why not just strings?

**A:** "Functions are better because they:

1. Generate patterns dynamically (any size)
2. Are easier to understand and modify
3. Make the code more organized
4. Allow us to reuse the same logic"

---

## Part 9: Summary Slide

```
Quadchecker Program

What: Identifies which of 5 ASCII patterns was used
How: Generates all 5 patterns, compares with input, outputs matches
Input: ASCII rectangle from stdin
Output: [quadX] [width] [height] or "Not a quad function"

5 Patterns:
- quadA: circles and lines (o, -, |)
- quadB: slashes and asterisks (/, \, *)
- quadC: letters A, B, C
- quadD: letters A, B, C (different arrangement)
- quadE: letters A, B, C (diagonal arrangement)

Key Insight: Same rectangle can match multiple patterns!

Technology: Go (golang), stdin/stdout, string comparison
```

---

## Part 10: Interactive Activity (Optional)

### Challenge Your Team

"Let me give you a challenge:

1. I'll run `./quadE 2 2`
2. You tell me which patterns you think will match"

Run it:

```bash
./quadE 2 2
```

Output:

```
AC
CA
```

Let them guess, then run:

```bash
./quadE 2 2 | go run main.go
```

Result:

```
[quadE] [2] [2]
```

"You were right/wrong because..."

---

## Presentation Order

1. Big Picture (2-3 min)
2. The 5 Patterns (5 min)
3. How It Works (3-4 min)
4. Live Demo (5-10 min)
5. Code Walkthrough (10 min)
6. Creating Test Files (5 min)
7. Key Points (2 min)
8. Q&A (5-10 min)

**Total: 35-50 minutes**

---

## Tips for Success

✅ **Do:**

- Show the patterns visually
- Run live demos
- Explain the "why" not just the "what"
- Point out the detailed comments in the code
- Encourage questions

❌ **Don't:**

- Assume people know Go
- Rush through the patterns
- Dive into code without explaining concepts first
- Try to explain everything at once

---

## Handout Summary

Here are the 3 files to share:

1. **main.go** - The fully commented code (13 KB)
2. **README.md** - Detailed documentation (11 KB)
3. **QUICKSTART.md** - Quick reference guide (5 KB)

Plus the 5 test executables if they want to experiment.

---

Good luck with your presentation!
