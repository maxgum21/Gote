package api

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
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

	http.Redirect(w, r, "/view", http.StatusTemporaryRedirect);
}

func handleEditPrep(w http.ResponseWriter, r *http.Request) {
	t, tempErr := renderTemplate("edit");
	if tempErr != nil {
		http.Error(w, tempErr.Error(), http.StatusInternalServerError);
		return
	}

	id, idErr := strconv.Atoi(r.PathValue("id"));
	if idErr != nil {
		http.Error(w, idErr.Error(), http.StatusInternalServerError);
		return
	}

	note, qErr, is_found := ServerInstance.db.GetNoteByID(context.Background(), id);
	if qErr != nil {
		http.Error(w, qErr.Error(), http.StatusInternalServerError);
		return
	}
	if !is_found {
		http.Error(w, fmt.Sprintf("Note with id=%d not found", id), http.StatusNotFound);
		return
	}

	data := map[string]string{"Id":strconv.Itoa(id), "Text":note.Text};	
	t.Execute(w, data);
}

func handleEdit(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.Atoi(r.FormValue("id"));
	if idErr != nil {
		http.Error(w, idErr.Error(), http.StatusInternalServerError);
		return
	}

	note := r.FormValue("note");
	
	updErr := ServerInstance.db.UpdateNoteByID(context.Background(), id, note);
	if updErr != nil {
		http.Error(w, updErr.Error(), http.StatusInternalServerError);
		return
	}

	http.Redirect(w, r, "/view", http.StatusTemporaryRedirect);
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.Atoi(r.PathValue("id"));
	if idErr != nil {
		http.Error(w, idErr.Error(), http.StatusInternalServerError);
		return
	}

	dbErr := ServerInstance.db.DeleteNoteByID(context.Background(), id);
	if dbErr != nil {
		http.Error(w, dbErr.Error(), http.StatusInternalServerError);
		return
	}
	
	http.Redirect(w, r, "/view", http.StatusTemporaryRedirect);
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
	http.HandleFunc("/api/new", handleSave);
	http.HandleFunc("/api/edit", handleEdit);
	http.HandleFunc("/api/delete/{id}", handleDelete);
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./template/assets"))));

	log.Fatal(http.ListenAndServe(addr, nil))
}
