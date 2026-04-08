package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/maxgum21/gote/cmd/server/api"
	"github.com/maxgum21/gote/cmd/server/db"
)

func getUrlFromEnv() string {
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
		fmt.Println("[?] POSTGRES_DB not found in ENV. Please enter DATABASE: ",);
		fmt.Scanf("%s", &dbname);
	}

	return fmt.Sprintf("postgres://%s:%s@localhost:%s/%s", user, passwd, port, dbname);
}

func main() {
	url := getUrlFromEnv();
	
	pg, err := db.ConnectDB(context.Background(), url);

	if err != nil {
		log.Fatal(err);
	}

	defer pg.Close();

	api.Init(pg);
	api.Run(":8080");
}
