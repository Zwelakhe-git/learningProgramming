The pattern is: create a Popen with stdin=subprocess.PIPE, then write to proc.stdin and close it so the child sees EOF.

```python
import subprocess

proc = subprocess.Popen(
    ["git", "push", "https://github.com/user/repo.git", "main"],
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE,
    text=True,
)

out, err = proc.communicate("username\npassword\n")
print(proc.returncode, out, err)
```
communicate() writes the input, closes stdin, and reads stdout/stderr until the process exits — all in one call, with no deadlock risk. This is the right tool for "feed it some input and wait for it to finish."