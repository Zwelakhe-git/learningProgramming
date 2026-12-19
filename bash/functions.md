

```bash
runserver(){
    local host="$1"
    local port="$2"
    source /home/username/venv/bin/activate || exit 1
    cd /home/username/project/backend || exit 1
    uvicorn app.main:app --host "$host" --port "$port" --reload
}

runserver 0.0.0.0 8000
```