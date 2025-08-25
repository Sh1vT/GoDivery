package main

import (
	"encoding/json"
	"net/http"
	"notes-api/notes"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {

	store := &notes.FileStore{Filename: "notes.json"}
	store.Load()

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/notes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(store.ListNotes())
	})

	r.Post("/notes", func(w http.ResponseWriter, r *http.Request) {
		//tell the client that response is json
		w.Header().Set("Content-Type","application/json")
		
		//create an empty note and store incoming note
		note := notes.Note{}
		err := json.NewDecoder(r.Body).Decode(&note) //decoded body and put it in note

		//if decode wasnt possible
		if err!=nil {
			http.Error(w, "bad request", 400)
			return
		}

		//if note couldnt save
		note, err = store.AddNote(note)
		if err!=nil {
			http.Error(w, "could not save", 500)
		}

		//encode the note for response
		json.NewEncoder(w).Encode(note)
	})

	r.Put("/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json")
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid ID", http.StatusBadRequest)
			return
		}

		note := notes.Note{}
		err = json.NewDecoder(r.Body).Decode(&note) 
		if err!=nil {
			http.Error(w, "bad request", 400)
			return
		}

		note, err = store.UpdateNote(id, note)
		if err!=nil {
			http.Error(w, "could not save", 500)
			return
		}

		json.NewEncoder(w).Encode(note)
	})

	r.Delete("/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json")
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid ID", http.StatusBadRequest)
			return
		}

		err = store.DeleteNote(id)
		if err!=nil {
			http.Error(w, "could not save", 500)
		}

		json.NewEncoder(w).Encode(map[string]string{"message": "note deleted"})
	})

	http.ListenAndServe(":8080", r)
}