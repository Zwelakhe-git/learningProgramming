## files are read as bytes and buffers are given the bytes type

```golang
buf := make([]byte, 512)
n,_ := file.Read(buff)
```

## where to get the "file"

from a request sent through a form in the "file" field with a field name "file" for example

```golang
file, header, err := r.FormFiles("file")

```

