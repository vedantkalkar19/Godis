package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"

    "redisgo/internal/store"
)

func main() {
    // Try to load existing data
    kvStore, err := store.NewKvStoreFromFile("redisgo.data")
    if err != nil {
        fmt.Printf("Warning: Could not load data file: %v\n", err)
        kvStore = store.NewKvStore()
    }
    reader := bufio.NewReader(os.Stdin)

    fmt.Println("Welcome to RedisGo - Educational Redis Clone")
    fmt.Println("Available commands: SET key value, GET key, DEL key, PING, HELP, EXIT")
    fmt.Println()

    for {
        fmt.Print("redis> ")
        input, err := reader.ReadString('\n')
        if err != nil {
            fmt.Printf("Error reading input: %v\n", err)
            continue
        }

        input = strings.TrimSpace(input)
        if input == "" {
            continue
        }

        parts := strings.Fields(input)
        if len(parts) == 0 {
            continue
        }
        command := strings.ToUpper(parts[0])

        switch command {
        case "SET":
            if len(parts) < 3 {
                fmt.Println("Usage: SET key value [EX seconds]")
                break
            }
            key := parts[1]
            value := strings.Join(parts[2:], " ")
            ttlSeconds := -1
            if len(parts) >= 4 && strings.ToUpper(parts[2]) == "EX" {
                if seconds, err := strconv.Atoi(parts[3]); err == nil {
                    ttlSeconds = seconds
                } else {
                    fmt.Println("Error: Invalid TTL value")
                    break
                }
            }
            if ttlSeconds > 0 {
                kvStore.SetWithTTL(key, value, ttlSeconds)
                fmt.Printf("OK (expires in %d seconds)\n", ttlSeconds)
            } else {
                kvStore.Set(key, value)
                fmt.Println("OK")
            }

        case "GET":
            if len(parts) != 2 {
                fmt.Println("Usage: GET key")
                break
            }
            if value, exists := kvStore.Get(parts[1]); exists {
                fmt.Println(value)
            } else {
                fmt.Println("(nil)")
            }

        case "DEL":
            if len(parts) != 2 {
                fmt.Println("Usage: DEL key")
                break
            }
            if kvStore.Del(parts[1]) {
                fmt.Println("(integer) 1")
            } else {
                fmt.Println("(integer) 0")
            }

        case "EXPIRE":
            if len(parts) != 3 {
                fmt.Println("Usage: EXPIRE key seconds")
                break
            }
            key := parts[1]
            if seconds, err := strconv.Atoi(parts[2]); err == nil {
                if _, exists := kvStore.Get(key); !exists {
                    fmt.Println("Error: Key does not exist")
                } else {
                    kvStore.SetWithTTL(key, kvStore.GetIfExists(key), seconds)
                    fmt.Println("OK")
                }
            } else {
                fmt.Println("Error: Invalid TTL value")
            }

        case "TTL":
            if len(parts) != 2 {
                fmt.Println("Usage: TTL key")
                break
            }
            key := parts[1]
            if ttl, exists := kvStore.TTL(key); exists {
                fmt.Printf("(integer) %d\n", ttl)
            } else {
                fmt.Printf("(integer) -1\n")
            }

        case "KEYS":
            keys := kvStore.Keys()
            fmt.Printf("(integer) %d\n", len(keys))
            for _, key := range keys {
                fmt.Println(key)
            }

        case "DBSIZE":
            fmt.Printf("(integer) %d\n", kvStore.DBSize())

        case "PING":
            fmt.Println("PONG")

        case "HELP":
            fmt.Println("Available commands:")
            fmt.Println("  SET key value [EX seconds]   - Store a value")
            fmt.Println("  GET key                       - Retrieve a value")
            fmt.Println("  DEL key                       - Delete a key (returns 1 if existed, else 0)")
            fmt.Println("  EXPIRE key seconds            - Set expiration time")
            fmt.Println("  TTL key                        - Get remaining TTL")
            fmt.Println("  KEYS                           - Get all keys")
            fmt.Println("  DBSIZE                        - Get number of keys")
            fmt.Println("  PING                           - Test connection")
            fmt.Println("  HELP                           - Show this help")
            fmt.Println("  EXIT or QUIT                   - Exit the program")

        case "EXIT", "QUIT":
            // Save data before exiting
            err := kvStore.SaveToFile("redisgo.data")
            if err != nil {
                fmt.Printf("Error saving data: %v\n", err)
            } else {
                fmt.Println("Data saved to redisgo.data")
            }
            fmt.Println("Goodbye!")
            return

        default:
            fmt.Printf("Unknown command: %s\n", command)
            fmt.Println("Type HELP for available commands.")
        }
    }
}
