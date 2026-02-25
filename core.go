package main

import (
	"errors"
	"sync"
)

// kv store
var store = struct {
	sync.RWMutex
	m map[string]string
}{m: make(map[string]string)}

// Put sets value to the given key
func Put(key string, value string) error {
	store.Lock()
	store.m[key] = value
	store.Unlock()

	return nil
}

var ErrorNoSuchKey = errors.New("No such key")

// Get return value given the key
func Get(key string) (string, error) {
	store.RLock()
	value, ok := store.m[key]
	store.RUnlock()

	if !ok {
		return "", ErrorNoSuchKey
	}

	return value, nil
}

// Delete removes kv pair from the store
func Delete(key string) error {
	store.Lock()
	delete(store.m, key)
	store.Unlock()

	return nil
}
