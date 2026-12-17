# Go-Programming

## Overview
A topic-wise collection of **30 standalone Go programs** covering Go fundamentals (`fmt` vs `bufio` console I/O), control statements (range validation guards, `for` loops, Go's `while`-style condition loops, `break`, factor and digit analysis), typed functions (`float32` and `float64` unit conversions), and string / byte-slice (`[]byte`) manipulation, organized across a 19-module Go curriculum structure.

## Repository Structure
```text
Go-Programming/
├── 01-Go-Fundamentals/
├── 02-Variables-and-Data-Types/          (.gitkeep)
├── 03-Operators/                         (.gitkeep)
├── 04-Control-Statements/
├── 05-Functions/
├── 06-Pointers/                          (.gitkeep)
├── 07-Arrays-and-Slices/                 (.gitkeep)
├── 08-Strings-and-Runes/
├── 09-Maps/                              (.gitkeep)
├── 10-Structs-and-Methods/               (.gitkeep)
├── 11-Interfaces/                        (.gitkeep)
├── 12-Error-Handling/                    (.gitkeep)
├── 13-Packages-and-Modules/              (.gitkeep)
├── 14-Goroutines-and-Concurrency/        (.gitkeep)
├── 15-Channels-and-Select/               (.gitkeep)
├── 16-File-Handling-and-IO/              (.gitkeep)
├── 17-Generics/                          (.gitkeep)
├── 18-Testing-and-Benchmarking/          (.gitkeep)
├── 19-Standard-Library-and-Networking/   (.gitkeep)
├── .gitignore
└── README.md
```

### Topics Covered
| Module | Programs | Focus Areas |
| :--- | :---: | :--- |
| `01-Go-Fundamentals/` | 3 | `package main`, `fmt.Println()`, `fmt.Scan()` single-word input vs `bufio.NewScanner(os.Stdin)` full-line input |
| `04-Control-Statements/` | 18 | Early-return range guards, ascending/descending `for` loops, condition-only `for` (`while` equivalent), `break`, digit extraction, factor/non-factor math |
| `05-Functions/` | 2 | Strongly typed value-returning helper functions (`float64` Fahrenheit-to-Celsius and `float32` square-feet-to-meter) |
| `08-Strings-and-Runes/` | 7 | Immutable `string` to mutable `[]byte` conversions, ASCII case toggling/lowercasing, byte search, character frequency, first/last index lookup, in-place reversal |
| `02-Variables-and-Data-Types/`, `03-Operators/`, `06-Pointers/`, `07-Arrays-and-Slices/`, `09-Maps/`–`19-Standard-Library-and-Networking/` | — | Curriculum placeholders (`.gitkeep`) |

## Highlights
- **`snake_case` Go File Naming**: Every `.go` source file uses descriptive `snake_case` naming matching its exact responsibility (avoiding OS/arch or `_test.go` build-tag suffixes).
- **Standardized Header Blocks**: Each `.go` file opens with a structured comment block documenting file name, description, author, inputs, expected output, algorithm, time/space complexity, and assumptions/dependencies.
- **Console Input Comparison**: `01-Go-Fundamentals/` contrasts `fmt.Scan(&name)` (`read_single_word_name.go`) against `bufio.NewScanner(os.Stdin)` (`read_full_line_name.go`) for whitespace-delimited vs full-line input.
- **Go `string` vs `[]byte` Immutability**: `08-Strings-and-Runes/` demonstrates converting Go's immutable `string` into a mutable `[]byte` slice for character case conversion and in-place reversal.

## Technologies & Prerequisites
- **Go Toolchain**: Go 1.20+ recommended (verified with `go1.26.11` on `linux/amd64`)
- **Standard Library Packages**: `fmt`, `bufio`, `os`

## Usage

### Clone
```bash
git clone https://github.com/pranavd0/Go-Programming.git
cd Go-Programming
```

### Run Any Standalone Program
Because each topic folder holds multiple independent `package main` examples, pass the specific `.go` file path directly to `go run` or `go build`:
```bash
go run 01-Go-Fundamentals/hello_world.go
go run 04-Control-Statements/sum_even_in_range_loop.go
go run 08-Strings-and-Runes/reverse_string_in_place_bytes.go
```

### Build a Standalone Binary
```bash
go build -o hello_world 01-Go-Fundamentals/hello_world.go
./hello_world
```

## Sample Outputs

**`01-Go-Fundamentals/hello_world.go`**
```text
Jay Ganesh...
```

**`01-Go-Fundamentals/read_full_line_name.go`** (Input: `Pranav Dhawale`)
```text
Enter Your Name:
Your Name is : Pranav Dhawale
```

**`04-Control-Statements/sum_even_in_range_loop.go`** (Inputs: `10`, `19`)
```text
Enter the Starting point :Enter the Ending point :Sum is :  70
```

**`05-Functions/fahrenheit_to_celsius_function.go`** (Input: `98.6`)
```text
Enter the Temperature in farenhite:Temperature in Celcius: 37
```

**`08-Strings-and-Runes/toggle_string_case_bytes.go`** (Input: `Marvellous OS`)
```text
Enter the String
mARVELLOUS os
```

**`08-Strings-and-Runes/reverse_string_in_place_bytes.go`** (Input: `Marvellous`)
```text
Enter the String :
Reversed String is : suollevraM
```

## Key Concepts Covered
- **Console I/O (`fmt` vs `bufio`)**: Choosing `fmt.Scan` for single tokens vs `bufio.NewScanner(os.Stdin)` for full lines with spaces, and handling leftover newlines after `fmt.Scanf("%c", ...)`.
- **Unified `for` Construct**: Using Go's single `for` keyword as a C-style counter loop, a condition-only `while` loop (`for iNo > 0`), and a decrementing loop.
- **Explicit Numeric Types**: Distinguishing `float64` vs `float32` parameters and floating-point division literals (`5.0 / 9.0`) in typed Go functions.
- **Immutable Strings & `[]byte` Slices**: Mutating ASCII characters safely by converting `string` to `[]byte` and back via `string(bArr)`.

## Verification & Notes
- **Build, Vet & Format Check (`go1.26.11`)**: All **30 `.go` files** passed `go vet`, `go build`, and `gofmt -l` formatting verification cleanly with zero errors or formatting diffs.
- **Source Adaptation Note**: `04-Control-Statements/sum_even_in_range_loop.go` completed missing Go package/import/function/variable syntax from an incomplete JavaScript-to-Go draft in `byu/go/program11_4.go` while keeping the original classroom algorithm intact.
- **Placeholders**: 15 upcoming curriculum folders (`02-Variables-and-Data-Types/`, `03-Operators/`, `06-Pointers/`, `07-Arrays-and-Slices/`, and `09-Maps/` through `19-Standard-Library-and-Networking/`) contain `.gitkeep` placeholders awaiting future coursework.

## Author
- **Name**: Pranav Dhawale
- **GitHub**: [pranavd0](https://github.com/pranavd0)
- **Email**: pranavdhawale2609@gmail.com

## Acknowledgements
- Guidance and classroom foundation from **Marvellous Infosystems** (Piyush Khairnar).
