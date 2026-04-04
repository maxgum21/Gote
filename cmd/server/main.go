package main

import (
	"context"
	"fmt"
	"log"

	//"net"
	//"database/sql"
	"os"

	"github.com/jackc/pgx/v5"
	// WARNING: not concurently safe
	// TODO: Use package github.com/jackc/pgx/v5/pgxpool 
)

func main() {
	var user, passwd, port, dbname string;
	var exists bool;

	if user, exists = os.LookupEnv("POSTGRES_USER"); !exists {
		fmt.Println("[?] POSTGRES_USER not found in ENV. Please enter USER: ",);
		fmt.Scanf("%s", &user);
	}

	if passwd, exists = os.LookupEnv("POSTGRES_PASSWORD"); !exists {
		fmt.Println("[?] POSTGRES_PASSWORD not found in ENV. Please enter PASSWORD: ",);
		fmt.Scanf("%s", &passwd);
	}

	if port, exists = os.LookupEnv("POSTGRES_PORT"); !exists {
		fmt.Println("[?] POSTGRES_PORT not found in ENV. Please enter PORT: ",);
		fmt.Scanf("%s", &port);
	}

	if dbname, exists = os.LookupEnv("POSTGRES_DB"); !exists {
		fmt.Println("[?] POSTGRES_DB not found in ENV. Please enter database: ",);
		fmt.Scanf("%s", &dbname);
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@localhost:%s/%s", user, passwd, port, dbname);

	conn, err := pgx.Connect(context.Background(), dbURL);

	if err != nil {
		log.Fatal("Failed to connect to DB: ", err);
	}

	rows, err := conn.Query(context.Background(), "select * from notes");
	
	if err != nil {
		log.Fatal(err);
		return
	}

	notes, _ := pgx.CollectRows(rows, pgx.RowTo[string]);
	fmt.Println(notes);
}
