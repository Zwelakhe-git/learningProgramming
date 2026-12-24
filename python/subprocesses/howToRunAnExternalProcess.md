```python
import subprocess

result = subprocess.run(["ls", "-l"], capture_output=True, text=True)

print(result.returncode)   # 0 on success, non-zero on failure
print(result.stdout)       # captured stdout as a string
print(result.stderr)       # captured stderr as a string
```
