package auth

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/securecookie"
)

type UserData struct {
	ID int;
	Username string;
}

var cookieEnc securecookie.SecureCookie;

func InitSessionGenerator(hash_key string) {
	cookieEnc = *securecookie.New([]byte(hash_key), nil);
}


func WriteAuthCookie(w http.ResponseWriter, r *http.Request, id, name string) error {
	value := map[string]string{
		"UserID": id,
		"UserName" : name,
	};

	encoded, err := cookieEnc.Encode("session-token", value);
	if err != nil {
		return err;
	}

	cookie := http.Cookie {
		Name: "session-token",
		Value: encoded,
		Path: "/",
		MaxAge: 3600,
		HttpOnly: true,
	}

	http.SetCookie(w, &cookie);

	return nil;
}

func ReadAuthCookie(w http.ResponseWriter, r *http.Request) (UserData, error) {
	cookie, cErr := r.Cookie("session-token");
	if cErr != nil {
		switch {
			case errors.Is(cErr, http.ErrNoCookie):
				//http.Error(w, "cookie not found", http.StatusNotFound);
				return UserData{}, cErr;
			default:
				http.Error(w, cErr.Error(), http.StatusInternalServerError);
				return UserData{}, cErr
		}
	}

	var decoded = map[string]string{}
	err := cookieEnc.Decode("session-token", cookie.Value, &decoded);
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError);
		return UserData{}, err;
	}

	id, idErr := strconv.Atoi(decoded["UserID"]);
	if idErr != nil {
		http.Error(w, idErr.Error(), http.StatusInternalServerError);
		return UserData{}, cErr
	}
	username := decoded["UserID"];

	return UserData{ ID: id, Username: username}, nil;
}
