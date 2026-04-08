package api

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"

	"github.com/maxgum21/gote/cmd/server/db"
)

type Server struct {
	db *db.Postgres;
}

var ServerInstance *Server;
var serverOnce sync.Once;

func renderTemplate(name string) (*template.Template, error) {
	t, templErr := template.ParseFiles("template/" + name + ".html");
	if templErr != nil {
		return nil, fmt.Errorf("Couldn't render template: %w", templErr)
	}
	return t, nil
}

func handleNew(w http.ResponseWriter, r *http.Request) {
	t, err := renderTemplate("new")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError);
		return
	}
	t.Execute(w, nil);
}

func handleView(w http.ResponseWriter, r *http.Request) {
	t, tempErr := renderTemplate("view")
	if tempErr != nil {
		http.Error(w, tempErr.Error(), http.StatusInternalServerError);
		return
	}
	
	notes, qErr := ServerInstance.db.GetAllNotes(context.Background());
	if qErr != nil {
		http.Error(w, qErr.Error(), http.StatusInternalServerError);
	}

	data := map[string][]db.Note{"Data" : notes};

	t.Execute(w, data);
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	val := r.FormValue("note")
	n := db.Note{Text: val};
	err := ServerInstance.db.NewNote(context.Background(), n);
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError);
	}

	http.Redirect(w, r, "/", http.StatusTemporaryRedirect);
}

func Init(db *db.Postgres) *Server {
	serverOnce.Do(func() {
		ServerInstance = &Server{db: db};
	})
	return ServerInstance;
}

func Run(addr string) {
	http.HandleFunc("/view", handleView);
	http.HandleFunc("/save", handleSave);
	http.HandleFunc("/new", handleNew);
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./template/assets"))));

	log.Fatal(http.ListenAndServe(addr, nil))
}
