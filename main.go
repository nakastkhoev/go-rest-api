package main

import (
	"log"
	"net/http"
	"os"

	"github.com/nakastkhoev/go-rest-api.git/internal/taskstore"
)

type taskServer struct {

	store *taskstore.TaskStore

}

func NewTaskServer() *taskServer {

	store := taskstore.New()
	return &taskServer{store: store}


}

func (ts *taskServer) taskHandler(w *http.ResponseWriter, req *http.Request) { // тип получателя - указатель на сервер taskServer 

	if req.URL.Path == "/task/" {

		

	}



}




func main() {

	mux := http.NewServeMux
	server := NewTaskServer()

	mux.HandleFunc("/task/", server.taskHandler)
	mux.HandleFunc("/tag/", server.tagHandler)
	mux.HandleFunc("due/", server.dueHandler)

	log.Fatal(http.ListenAndServe("localhost:"+os.Getenv("SERVERPORT"), mux))

}