

## add this after all the other routes

```python
from fastapi.staticfiles import StaticFiles

if settings.STATIC_DIR.is_dir():
    app.mount("/", StaticFiles(directory=settings.STATIC_DIR, html=True), name="static")
```

