# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Embedding Structs -
    - One struct use another struct

```
type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

type contactInfo struct {
	email   string
	zipCode int
}
```


2. Struct with receiver function

```
func (p person) print() {
	fmt.Printf("Name: %s %s\n", p.firstName, p.lastName)
	fmt.Printf("Contact: %s, %d\n", p.contact.email, p.contact.zipCode)
}
```


3. Pointers in go
    - Go is pass by value language


- Way 1 - [Pointer Operation]
    
    ```
    func (pointerToPerson *person) updateFirstNamePointer(newFirstName string) {
	    (*pointerToPerson).firstName = newFirstName
    }

    var p3 person
	pointerToPerson := &p3
	pointerToPerson.updateFirstNamePointer("Shrikant Updated with pointer receiver")
	pointerToPerson.print()
    ```

    - You can turn a `struct value` into a `pointer address` by using the `&` operator -> Example: pointerToPerson := &p3
    - You can turn a `pointer address` into a `struct valu`e by using the `*` operator -> Example: (*pointerToPerson).firstName = newFirstName
    - You can represent struct's pointer with * operator before struct name -> Example: (pointerToPerson *person)


 - Way 2 - [Pointer Shortcut]

    ```
    func (p *person) updateFirstName(newFirstName string) {
        (*p).firstName = newFirstName
    }

    var p2 person
    p2.updateFirstName("Shrikant Updated")
    p2.print()
    ```

    - Here we are able to call fucntion, that accept struct pointer on type of its pointer structs instance
    - updateFirstName function expect - pointer to person struct value is passed
    - but we are passing (calling) it on p2 which is instance of struct value


4. Value types - 
    - int
    - float
    - string
    - bool
    - structs
    - Note: Use pointers to change these types value in a functions


5. Reference types -
    - slices
    - maps
    - channels
    - pointers
    - functions
    - Note: Dont worry about pointers with this types