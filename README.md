# RedisGo – Educational Redis Clone

## Overview
A minimal, in‑memory key‑value store written in Go that mimics basic Redis commands. It includes a simple REPL, persistence to a JSON file, and optional Time‑To‑Live (TTL) support for keys. The implementation is intentionally small and easy to understand for learning purposes.

## Build
```bash
# From the project root
cd redisgo

go build -o redisgo ./cmd/main.go
```
The executable `redisgo` (or `redisgo.exe` on Windows) will be created in the same directory.

## Run
```bash
./redisgo            # or .\redisgo.exe on Windows
```
You will see a prompt:
```
Welcome to RedisGo - Educational Redis Clone
Available commands: SET key value, GET key, DEL key, PING, HELP, EXIT
```
Enter commands interactively.

## Commands
| Command | Description |
|---------|-------------|
| `SET key value [EX seconds]` | Store a value. Append `EX <seconds>` to set a TTL. |
| `GET key` | Retrieve a value; returns `(nil)` if missing or expired. |
| `DEL key` | Delete a key; returns `(integer) 1` if the key existed, otherwise `0`. |
| `EXPIRE key seconds` | Set or update the TTL of an existing key. |
| `TTL key` | Return remaining seconds until expiration, or `-1` if no TTL. |
| `KEYS` | List all stored keys. |
| `DBSIZE` | Return the number of keys currently stored. |
| `PING` | Health‑check, returns `PONG`. |
| `HELP` | Show this help. |
| `EXIT` / `QUIT` | Save data to `redisgo.data` and exit. |

## Persistence
All data is saved to a file named `redisgo.data` in JSON format when you exit (`EXIT`/`QUIT`). On startup the program attempts to load this file, restoring previous keys and TTLs.

## TTL (Time‑To‑Live)
* Set TTL at creation: `SET mykey "some value" EX 30` (expires after 30 seconds).
* Update TTL later: `EXPIRE mykey 60`.
* Check remaining time: `TTL mykey`.
Expired keys are automatically removed on any operation that accesses the store.

## Example Session
```
redis> SET foo "bar" EX 10
OK (expires in 10 seconds)
redis> GET foo
bar
redis> TTL foo
(integer) 9
redis> KEYS
(integer) 1
foo
redis> DBSIZE
(integer) 1
redis> EXIT
Data saved to redisgo.data
Goodbye!
```

## License
This educational project is released under the MIT License.
