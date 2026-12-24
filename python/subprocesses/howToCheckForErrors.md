```python
try:
result = subprocess.run(["ffmpeg", "-i", "input.mp4", "output.mp4"],
capture_output=True, text=True, check=True)
except subprocess.CalledProcessError as e:
print("failed with code", e.returncode)
print(e.stderr)
```
