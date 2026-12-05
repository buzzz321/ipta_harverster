Just some go learning while I try to port https://github.com/sikvall/ipta extractor parts from C

## Database backends

The backend is selected with `DbType` in `~/.ipta` (see `ipta.conf.example`; gcfg needs camelCase keys, they map to the struct fields via gcfg tags):

- `sqlite3` (default in the example config) — stores everything in a single
  file (`DbSqliteFilename`), no server needed. IPs are stored as the same
  uint32 integers MySQL's `INET_ATON()` produces.
- `mysql` — classic client/server setup, uses `DbHost`/`DbUser`/`DbPass`/`DbName`.

## Usage with sqlite3

    cp ipta.conf.example ~/.ipta
    go mod tidy          # fetches drivers, incl. github.com/mattn/go-sqlite3
    go build -o ipta_harvest .
    ./ipta_harvest -cd    # create the database file
    ./ipta_harvest -ct    # create the log table
    ./ipta_harvest -i big.log   # import a syslog file (single transaction)
    ./ipta_harvest -c     # clear the table
    ./ipta_harvest -dt    # drop the table

Run the tests (uses a temp sqlite file, no server needed):

    go test ./...
