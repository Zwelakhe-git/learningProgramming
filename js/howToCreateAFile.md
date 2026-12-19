## text file
```js
const content = "im a text"
const file = new File([content], "example.txt", {
    type: "text/plain"
})
```

## with blob parts, possibly from audio chunks
```js
const file = new File([blobParts], "file.ext", { type: "fileType" });
```