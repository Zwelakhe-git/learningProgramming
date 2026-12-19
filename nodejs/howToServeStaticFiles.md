## add this after all other routes

```javascript
import express from 'express';

const app = express();

// see "dirname_cjs_esm" for how to create the variable __dirname
app.use('/static', express.static(path.join(__dirname, 'static')));
app.use('/', (req, res) => {
    res.sendFile(path.join(__dirname, 'static/index.html'));
});
```

