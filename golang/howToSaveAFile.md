

```go
dir := filepath.Join("uploads", "avatars")
os.MkdirAll(dir, 0755)

dst, err := os.Create(filepath.Join(dir,name))
if err != nil {}
defer dst.Close()

file.Seek(0,io.SeekStart)
if _,err := io.Copy(dst,file); err != nil {}
```

