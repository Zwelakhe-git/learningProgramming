
```sql
CREATE INDEX index_title ON movies (title);
CREATE UNIQUE INDEX IF NOT EXISTS index_uq_title ON movies (title);
```