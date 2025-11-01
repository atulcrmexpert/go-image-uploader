package routes

import (
    "database/sql"
    "github.com/gorilla/mux"
    "go-image-uploader/handlers"
    "net/http"
)

func Setup(db *sql.DB) *mux.Router {
    r := mux.NewRouter()
    h := handlers.NewHandler(db)

    api := r.PathPrefix("/api").Subrouter()
    api.HandleFunc("/upload", h.Upload).Methods("POST")
    api.HandleFunc("/images/{id}", h.GetImage).Methods("GET")

    // serve static uploaded files at /uploads/
    r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads/"))))

    r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("go-image-uploader is running"))
    })

    return r
}
