# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Interfaces Examples
    - 

2. HTTP package
    - https://pkg.go.dev/net/http
    - Example:
        ```
        type Response struct {
            Status     string
            ...
            ...
            Body       io.ReadCloser
        }
        ```
    - io.ReadCloser is a interface used as type for Body key in Response strut


3. We can use one interfac inside another
    - Example 
        ```
            package io
            
            type Reader interface {
                Read(p []byte) (n int, err error)
            }

            type Closer interface {
                Close() error
            }

            // ReadCloser is the interface that groups the basic Read and Close methods.
            type ReadCloser interface {
                Reader
                Closer
            }
        ```
