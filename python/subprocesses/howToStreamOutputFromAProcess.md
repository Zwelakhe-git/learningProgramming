
run() buffers everything and returns at the end — fine for ls, bad for a long-running ffmpeg encode where you want live progress. For that, use subprocess.Popen and read from proc.stdout line by line

```python
proc = subprocess.Popen(["ffmpeg", "-i", "in.mp4", "out.mp4"],
stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
for line in proc.stderr: # ffmpeg logs progress to stderr
print(line, end="")
proc.wait()
print("exit code:", proc.returncode)
```
