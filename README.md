# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Map -
    - Collection of `Key-Value` pair
    - All `Key` and `Value` must be of the ame type !


```
	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}
```


2. 3 way of declaring Map in Go

    2.1 - Declaring a map with string keys and string values

        ```
            colors := map[string]string{
            "red":   "#ff0000",
            "green": "#00ff00",
            "blue":  "#0000ff",
        }
        ```

    
    2.2 - Way 2: Declaring a map with string keys and string values using var

        ```
            var colors2 map[string]string
        ```


    2.3 - Declaring a map with string keys and string values using make function
        
        ```
            colors3 := make(map[string]string)
            colors3["white"] = "#ffffff"
            colors3["black"] = "#000000"
        ```

3. Map Vs Struts -

    - 3.1
        - Feature	- Purpose 
        - map	- Store dynamic key-value pairs
        - struct - Represent a fixed object/entity
    - 3.2
        - Feature	- Keys
        - map	- All keys must be the same type
        - struct - Field names are fixed identifiers
    - 3.3
        - Feature	- Values
        - map	- All values must be the same type
        - struct - Each field can have a different type
    - 3.4
        - Feature	- Compile-time knowledge
        - map	- Keys don't need to be known beforehand
        - struct - All fields must be defined at compile time
    - 3.5 
        - Feature	- Access
        - map	- m["name"]
        - struct - user.Name
    - 3.6 
        - Feature	- Iteration
        - map	- Easy to iterate over keys and values
        - struct - No built-in way to iterate over fields
    - 3.7 
        - Feature	- Type
        - map	- Reference type
        - struct - Value type


4. Iterate over Map

```
    c := map[string]string{
        "red":   "#ff0000",
        "green": "#00ff00",
        "blue":  "#0000ff",
    }
    for color, hex := range c {
		fmt.Printf("%s: %s\n", color, hex)
	}
```
