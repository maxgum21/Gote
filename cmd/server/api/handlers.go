package api

import (
	"net/http"
	"fmt"
	"context"
	"strconv"

	"github.com/maxgum21/gote/cmd/server/db"
	//"github.com/maxgum21/gote/internal/auth"
)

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

	data := map[string]any{"Data" : notes, "UserData" : getUserData(w, r)};

	t.Execute(w, data);
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	val := r.FormValue("note")
	n := db.Note{Text: val};
	err := ServerInstance.db.NewNote(context.Background(), n, -1);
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

	data := map[string]any{"Id":id, "Text":note.Text, "UserData":getUserData(w, r)};	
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

func handleSignup(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		fmt.Println("I got something: ", r.FormValue("username"));
		http.Redirect(w, r, "/view", http.StatusTemporaryRedirect);
	case "GET":
		t, tempErr := renderTemplate("signup");	
		if tempErr != nil {
			http.Error(w, tempErr.Error(), http.StatusInternalServerError);
			return
		}
		data := map[string]any{"UserData":getUserData(w, r)};	
		t.Execute(w, data);
	}
}
