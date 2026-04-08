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
	Text string  `json:"text"`
	Posted_at time.Time `json:"posted_at"`
	Last_updated time.Time `json:"last_updated,omitempty"`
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

func (pg *Postgres) NewNote(cont context.Context, n Note) error {
	_, err := pg.db.Exec(cont, "insert into notes (note) values ($1)", n.Text);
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
		if err := rows.Scan(&n.ID, &n.Text, &n.Posted_at, &upd); err != nil {
			return notes, err;
		}
		n.Last_updated = upd.Time;
		notes = append(notes, n);
	}

	return notes, nil;
}

func (pg *Postgres) GetNoteByID(cont context.Context, id int) (Note, error, bool) {
	row := pg.db.QueryRow(cont, "select * from notes where id=$1", id);

	var n Note;
	var upd pgtype.Timestamptz;
	if err := row.Scan(&n.ID, &n.Text, &n.Posted_at, &upd); err != nil {
		return n, err, false; 
	}

	return n, nil, true;
}

func (pg *Postgres) UpdateNoteByID(cont context.Context, id int, text string) error {
	_, err := pg.db.Exec(cont, "update notes set note=($2), updated_at=now() where id=($1)", id, text);
	return err;
}

func (pg *Postgres) DeleteNoteByID(cont context.Context, id int) error {
	_, err := pg.db.Exec(cont, "delete from notes where id=$1", id);
	return err;
}
