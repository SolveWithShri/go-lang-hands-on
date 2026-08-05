# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Interfaces:
    - We use interfaces to define method/function set
    - Interface is a type that specifies a set of method signatures.
    - A value of interface type can hold any value that implements those methods.
    - In Go, interfaces are implemented implicitly, meaning that a type satisfies an interface by implementing its methods,
        without explicitly declaring that it does so.
    - Example: 
        ```
        type bot interface {
            getGreeting(string) string
        }
        ```
    - Interfaces are `not generic types` as we have in JAVA or Typescript. 
        - [Note: Go do not have support for generic types example <T>]
    - Interfaces are `implicit` - We dont need to explicitly define to use iterfaces [Like implements in JAVA or Typescript]
    - Interfaces are a contract to help us manage types
    - Interfaces are tough. Step #1 is understandig how to read them in Go

2. Types:
    - Concrete Type
        - We can create value out of it
        - Example - map, struct, int, string 
    - Interface Type
        - We can't create value out of it
        - interface
