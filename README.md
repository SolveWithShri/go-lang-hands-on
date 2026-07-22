# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts


## Section 1

Install go and setup 

https://go.dev/doc/install



## Section 2

# Hello World !


```
$ go run main.go 
Hello, World!
```


```
$ go build  main.go 
```


```
$ ./main.exe 
Hello, World!
```


# Package - 
1. Executable package -> package main -> Compiled and then executed -> Must have function called `main`
2. Reusable package -> package calculator -> Package that can be used as dependency (Helper code)


# fmt is part of standard library of go 

import statement is to get access to tools/functions inside other packages

```
import "fmt"
```

Other standard go packages: 

https://pkg.go.dev/std


# File Organization

- Package declaration
- Import other package
- Declare functions