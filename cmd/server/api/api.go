package api

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"

	"github.com/maxgum21/gote/cmd/server/db"
	"github.com/maxgum21/gote/internal/auth"
)

type Server struct {
	db *db.Postgres;
}

var ServerInstance *Server;
var serverOnce sync.Once;

func renderTemplate(name string) (*template.Template, error) {
	t, templErr := template.ParseFiles("template/" + name + ".html", "template/header.html");
	if templErr != nil {
		return nil, fmt.Errorf("Couldn't render template: %w", templErr)
	}
	return t, nil
}

func getUserData(w http.ResponseWriter, r *http.Request) auth.UserData {
	data, err := auth.ReadAuthCookie(w, r);
	if err != nil {
		return auth.UserData{};
	}
	return data;
}

func Init(db *db.Postgres) *Server {
	serverOnce.Do(func() {
		ServerInstance = &Server{db: db};
	})
	return ServerInstance;
}

func Run(addr string) {
	http.HandleFunc("/view", handleView);
	http.HandleFunc("/new", handleNew);
	http.HandleFunc("/edit/{id}", handleEditPrep);
	http.HandleFunc("/signup", handleSignup);
	http.HandleFunc("/api/new", handleSave);
	http.HandleFunc("/api/edit", handleEdit);
	http.HandleFunc("/api/delete/{id}", handleDelete);
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./template/assets"))));

	log.Fatal(http.ListenAndServe(addr, nil))
}
