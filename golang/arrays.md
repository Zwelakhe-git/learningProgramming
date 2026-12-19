

```golang
var serverIps[2]string

serverIps[0] = "100.109.170.77"
serverIps[0] = "100.108.77.80"


allowedOrigins := [2] = { serverIps[0], serverIps[1] }
```

## exercise

```golang
greeting := [3]string { "Hello World", "Hello World", "Hello World" }
nums := [3] { 1, 2, 3 }
```

# questions
* how do i delete elements from an array?

when creating arrays by using var we might want to initialize them on the same line like we do with the ":=" assignment.

```go
var allowedImageTypes []string = []string {"image/png", "image/jpeg"}
```

OR, we could exclude the type on the left

```go
var allowedImageTypes []string = []string {"image/png", "image/jpeg"}
```

we cannot use const