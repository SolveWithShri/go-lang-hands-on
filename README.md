# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Go Routine:
    - Main go routine - 
        - Execute code line by line.
        - If any async operation in between (Any blocking function call) - it waits till the time its response is back.
        - We can launch new go routines to execute code outside of main go routine.
        - Main routine is created when we launched our program
    - Go routine:
        - `go` keyword creates a new thread go routune.
        - Child routines are created by the `go` keyword.
        - Example -
            ```
                go checkLink(link)
            ```
        - Once new go routine is created - control will again go back to Main go routine and rest of the program continue to execute.

2. Go Scheduler:
    - Scheduler runs one routine until it finishes or makes a blokcking call.
    - By default Go tries to use one core! [Even if you have multiple CPU cores on machine], 
    - But we can change that behaviour by changing one setting
    - Scheduler helps to run multiple go routines on multiple cores of machine.

3. Concurrent Programming:
    - Concurrency is not Parallelism !
    - Concurrency - We can schedule work and kind of change between them on the fly.
    - Parallelism - We can do multiple things at a same time.

4. Channel:
    - Channels are a used to communicate between different running go routines.
    - Channels are typed - The information/data that we share between these routines should be of same type.
    - Think channel as 2 way messaging device
    - To create channel -
        ```
            channel := make(chan string)
        ```
    - To send value "5" into this channel -
        ```
            channel <- "5"
        ```
    - To recive value "5" from this channel and save in local variable myNumber-
        ```
            myNumber <- channel
        ```
        - Here it will wait for a value to b sent into the channel and wehen ee get one, assign the valiue to 'myNumber'
        - Note: Receiving a messages from a channel is a blocking line of code - We need to wait for it.

5. Function Literal:
    - Function Literal is an unnamed function, that we used to wrap some line of code that 
