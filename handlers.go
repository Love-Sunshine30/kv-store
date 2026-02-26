package main

import (
	"errors"
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

// localhost:3000/v1/{key}

// PutValue puts a kv pair to the store
func PutValue(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]

	value, err := io.ReadAll(r.Body)
	defer r.Body.Close()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = Put(key, string(value))

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// write the Put transactiong to the log file
	logger.WritePut(key, string(value))

	w.WriteHeader(http.StatusCreated)
}

// GetVate returns the value given the key
func GetValue(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]

	value, err := Get(key)
	if errors.Is(err, ErrorNoSuchKey) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(value))
}

// DeleteValue deletes kv pair given the key
func DeleteValue(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]

	_ = Delete(key)

	// write the delete transaction to the log
	logger.WriteDelete(key)

	w.Write([]byte("deleted"))
}
