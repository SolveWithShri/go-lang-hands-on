# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Package -
   - I/O - IO Utils package - https://pkg.go.dev/io/ioutil
   - Strings package - https://pkg.go.dev/strings
   - math/rand package - https://pkg.go.dev/math/rand


2. byte slice - www.asciitable.com - Computer friendly representation of string


3. Type conversion

```
	greet := "Hello, World!"
	fmt.Println(greet)                 // Hello, World!
	fmt.Println([]byte(greet))         // [72 101 108 108 111 44 32 87 111 114 108 100 33] // String to Byte slice
	fmt.Println(string([]byte(greet))) // Hello, World!  // String to Byte slice to string
```


4. Print
   - `Printf` - "Print Formatter" this function allows you to format numbers, variables and strings into the first string parameter you give it
   - `Print` - "Print" This cannot format anything, it simply takes a string and print it
   - `Println` - "Print Line" same thing as Print() however it will append a newline character `\n` at the end.


5. I/O - IO Utils package

- WriteFile writes data to a file named by filename.
   If the file does not exist, WriteFile creates it with permissions perm (before umask);
   otherwise WriteFile truncates it before writing, without changing permissions.
   ```
   func ioutil.WriteFile(filename string, data []byte, perm fs.FileMode) error
   ```

- ReadFile reads the file named by filename and returns the contents.
   A successful call returns err == nil, not err == EOF. Because ReadFile reads the whole file, it does not treat an EOF from Read as an error to be reported.
   ```
   func ioutil.ReadFile(filename string) ([]byte, error)
   ```


6. `nil`

var nil Type // Type must be a pointer, channel, func, interface, map, or slice type
nil is a predeclared identifier representing the zero value for a pointer, channel, func, interface, map, or slice type.
nil on pkg.go.dev


7. Strings package

- Join concatenates the elements of its first argument to create a single string. 
   The separator string sep is placed between elements in the resulting string.
   strings.Join on pkg.go.dev
   ```
   func strings.Join(elems []string, sep string) string
   ```


- Split slices s into all substrings separated by sep and returns a slice of the substrings between those separators.
   If s does not contain sep and sep is not empty, Split returns a slice of length 1 whose only element is s.
   If sep is empty, Split splits after each UTF-8 sequence. If both s and sep are empty, Split returns an empty slice.
   It is equivalent to SplitN with a count of -1.
   To split around the first instance of a separator, see Cut.
   strings.Split on pkg.go.dev
   ```
   func strings.Split(s string, sep string) []string
   ```
