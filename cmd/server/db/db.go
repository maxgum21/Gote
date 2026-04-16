package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct  {
	db *pgxpool.Pool;
}

type Note struct {
	ID int `json:"id"`
	UserID int `json:"user_id"`
	Text string  `json:"text"`
	PostedAt time.Time `json:"posted_at"`
	LastUpdated time.Time `json:"last_updated,omitempty"`
}

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
	PwdHash string `json:"pwd_hash"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	pgInstance *Postgres;
	pgOnce sync.Once;
)

func ConnectDB(cont context.Context, url string) (*Postgres, error) {
	var err error;

	pgOnce.Do(func() {
		db, dbErr := pgxpool.New(cont, url);

		if dbErr != nil {
			err = fmt.Errorf("Error opening database connection: %w", dbErr);
			return
		}

		pgInstance = &Postgres{db};
	})

	return pgInstance, err;
}

func (pg *Postgres) Close() {
	pg.db.Close();
}

func (pg *Postgres) NewNote(cont context.Context, n Note, uid int) error {
	_, err := pg.db.Exec(cont, "insert into notes (note, user_id) values ($1, $2)", n.Text, uid);
	return err;
}

func (pg *Postgres) GetAllNotes(cont context.Context) ([]Note, error) {
	rows, err := pg.db.Query(cont, "select * from notes");
	if err != nil {
		return nil, err;
	}
	defer rows.Close();

	var notes []Note;
	for rows.Next() {
		var n Note;
		var upd pgtype.Timestamptz;
		if err := rows.Scan(&n.ID, &n.UserID, &n.Text, &n.PostedAt, &upd); err != nil {
			return notes, err;
		}
		n.LastUpdated = upd.Time;
		notes = append(notes, n);
	}

	return notes, nil;
}


func (pg *Postgres) GetNoteByID(cont context.Context, id int) (Note, error, bool) {
	row := pg.db.QueryRow(cont, "select * from notes where id=$1", id);

	var n Note;
	var upd pgtype.Timestamptz;
	if err := row.Scan(&n.ID, &n.UserID, &n.Text, &n.PostedAt, &upd); err != nil {
		return n, err, false; 
	}

	return n, nil, true;
}

func (pg *Postgres) GetFullNoteByID(cont context.Context, id int) (Note, string, error, bool) {
	row := pg.db.QueryRow(cont, "select * from notes join users on notes.user_id = users.id where notes.id=$1", id);

	var username string;
	var n Note;
	var upd pgtype.Timestamptz;
	if err := row.Scan(&n.ID, &n.UserID, &n.Text, &n.PostedAt, &upd, &username); err != nil {
		return n, username, err, false; 
	}

	return n, username, nil, true;
}

func (pg *Postgres) UpdateNoteByID(cont context.Context, id int, text string) error {
	_, err := pg.db.Exec(cont, "update notes set note=($1), updated_at=now() where id=($2)", text, id);
	return err;
}

func (pg *Postgres) DeleteNoteByID(cont context.Context, id int) error {
	_, err := pg.db.Exec(cont, "delete from notes where id=$1", id);
	return err;
}

func (pg *Postgres) GetAllUsers(cont context.Context) ([]User, error) {
	rows, err := pg.db.Query(cont, "select * from users");
	if err != nil {
		return nil, err;
	}
	defer rows.Close();

	var users []User;
	for rows.Next() {
		var u User;
		if err := rows.Scan(&u.ID, &u.Name, &u.PwdHash, &u.CreatedAt); err != nil {
			return users, err;
		}
		users = append(users, u);
	}

	return users, nil;
}

func (pg *Postgres) GetUserByID(cont context.Context, id int) (User, error, bool) {
	row := pg.db.QueryRow(cont, "select * from users where id=$1", id);

	var u User;
	if err := row.Scan(&u.ID, &u.Name, &u.PwdHash, &u.CreatedAt); err != nil {
		return u, err, false; 
	}

	return u, nil, true;
}

func (pg *Postgres) UpdateUser(cont context.Context, u *User) error {
	_, err := pg.db.Exec(cont, "update users set name=($1) pwd_hash=($2) where id=($3)", u.Name, u.PwdHash, u.ID);
	return err;
}

func (pg *Postgres) DeleteUserByID(cont context.Context, id int) error {
	_, err := pg.db.Exec(cont, "delete from users where id=int");
	return err;
}
