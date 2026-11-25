
```js
// routers/users.js
import { Router } from "express";

const router = Router();

router.get("/", (req, res) => {
  res.send("List of users");
});

router.get("/:id", (req, res) => {
  res.send(`User ${req.params.id}`);
});

router.post("/", (req, res) => {
  res.status(201).json(req.body);
});

export default router;
```

## usage
```js
// server.js
import myRouter from "./routers/users.js"
app.use("/users", myRouter);
```