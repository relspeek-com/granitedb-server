package main

import (
	"github.com/relspeek-com/granitedb"
	"github.com/relspeek-com/granitedb/indexedStore"
)

func main() {
	loadEnvFile(".env")

	graphStore, err := indexedStore.New("storage")
	if err != nil {
		panic(err)
	}

	session := granitedb.NewSession(graphStore)

	server := NewServer(session, 8080)
	if err := server.Serve(); err != nil {
		panic(err)
	}
}
