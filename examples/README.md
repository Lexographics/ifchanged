## Examples

Each example lives in its own directory so you can run `ifchanged` from there (config discovery is **not recursive**. it only looks for `*.ifchanged.yaml` in the directory you run it from).

- `basic/`: a minimal basic example to show how `ifchanged` works
- `sql-migrations/`: apply SQL migrations when they change
- `sql-rls-policies/`: (Postgres) RLS policy files
- `protobuf-generation/`: regenerate Go protobuf when `.proto` files change

Run them like:

```sh
./ifchanged examples/basic
./ifchanged examples/sql-migrations
./ifchanged examples/sql-rls-policies
./ifchanged examples/protobuf-generation
```
