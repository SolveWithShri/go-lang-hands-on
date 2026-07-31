# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Testing with go
   - Run `go mod init cards` command fiest to create go.mod file before running test command

2. deck_test.go - just write test file with `_test.go`

3. Command to run go tests - `go test`

4. Package - 
   - `testing` - 
   - `os` - 

5. `len`
   - func len(v Type) int
   - The len built-in function returns the length of v, according to its type:
      - Array: the number of elements in v.
      - Pointer to array: the number of elements in *v (even if v is nil).
      - Slice, or map: the number of elements in v; if v is nil, len(v) is zero.
      - String: the number of bytes in v.
      - Channel: the number of elements queued (unread) in the channel buffer; if v is nil, len(v) is zero.
   - For some arguments, such as a string literal or a simple array expression, the result can be a constant. See the Go language specification's "Length and capacity" section for details.
   - len on pkg.go.dev
