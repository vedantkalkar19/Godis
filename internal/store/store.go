package store

import (
    "encoding/json"
    "fmt"
    "os"
    "sync"
    "time"
)

type KvStore struct {
    mu       sync.RWMutex
    data     map[string]string
    ttl      map[string]time.Time
}

type Entry struct {
    Value string `json:"value"`
    TTL   string `json:"ttl,omitempty"`
}

type StoreData struct {
    Data map[string]Entry `json:"data"`
}

func NewKvStore() *KvStore {
    return &KvStore{
        data: make(map[string]string),
        ttl:  make(map[string]time.Time),
    }
}

func NewKvStoreFromFile(filename string) (*KvStore, error) {
    store := NewKvStore()
    file, err := os.Open(filename)
    if err != nil {
        if os.IsNotExist(err) {
            return store, nil
        }
        return nil, err
    }
    defer file.Close()

    decoder := json.NewDecoder(file)
    var data StoreData
    if err := decoder.Decode(&data); err != nil {
        return store, nil
    }

    for key, entry := range data.Data {
        store.data[key] = entry.Value
        if entry.TTL != "" {
            if expireTime, err := time.Parse(time.RFC3339, entry.TTL); err == nil {
                if time.Now().Before(expireTime) {
                    store.ttl[key] = expireTime
                }
            }
        }
    }

    return store, nil
}

func (s *KvStore) SaveToFile(filename string) error {
    s.mu.RLock()
    defer s.mu.RUnlock()

    data := make(map[string]Entry)
    for key, value := range s.data {
        entry := Entry{Value: value}
        if expireTime, exists := s.ttl[key]; exists {
            entry.TTL = expireTime.Format(time.RFC3339)
        }
        data[key] = entry
    }

    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    encoder := json.NewEncoder(file)
    return encoder.Encode(data)
}

func (s *KvStore) cleanupExpired() {
    now := time.Now()
    for key, expireTime := range s.ttl {
        if now.After(expireTime) {
            delete(s.data, key)
            delete(s.ttl, key)
        }
    }
}

func (s *KvStore) Set(key, value string) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.cleanupExpired()
    s.data[key] = value
    delete(s.ttl, key)
}

func (s *KvStore) SetWithTTL(key, value string, ttlSeconds int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.cleanupExpired()
    s.data[key] = value
    expireTime := time.Now().Add(time.Duration(ttlSeconds) * time.Second)
    s.ttl[key] = expireTime
}

func (s *KvStore) Get(key string) (string, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    s.cleanupExpired()
    val, exists := s.data[key]
    return val, exists
}

func (s *KvStore) Del(key string) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    _, existed := s.data[key]
    if existed {
        delete(s.data, key)
        delete(s.ttl, key)
    }
    return existed
}

func (s *KvStore) TTL(key string) (int, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    expireTime, exists := s.ttl[key]
    if !exists {
        return 0, false
    }
    if time.Now().After(expireTime) {
        delete(s.data, key)
        delete(s.ttl, key)
        return 0, false
    }
    return int(time.Until(expireTime).Seconds()), true
}

func (s *KvStore) Keys() []string {
    s.mu.RLock()
    defer s.mu.RUnlock()
    s.cleanupExpired()
    keys := make([]string, 0, len(s.data))
    for key := range s.data {
        keys = append(keys, key)
    }
    return keys
}

func (s *KvStore) DBSize() int {
    s.mu.RLock()
    defer s.mu.RUnlock()
    s.cleanupExpired()
    return len(s.data)
}

func init() {
    fmt.Println("[RedisGo] Store initialized with TTL support")
}