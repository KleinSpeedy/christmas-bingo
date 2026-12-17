package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/kleinspeedy/christmas-bingo/internal/db"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
	"github.com/kleinspeedy/christmas-bingo/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type passwordCliFlags struct {
	help, version bool

	username string
	password string
}

var ()

func parseFlags() passwordCliFlags {
	version := flag.Bool("v", false, "-v")
	help := flag.Bool("h", false, "-h")
	username := flag.String("u", "", "-u")
	password := flag.String("p", "", "-p")
	flag.Parse()

	return passwordCliFlags{*help, *version, *username, *password}
}

func main() {
	cfg := parseFlags()
	if cfg.help {
		fmt.Printf("Usage: %s -u {username} -p {passowrd}\n", os.Args[0])
		return
	}

	if cfg.version {
		v, err := utils.GetVersion()
		if err != nil {
			log.Fatalf("Reading version: %v", err)
		}
		fmt.Printf("%s: %s\n", os.Args[0], v)
		return
	}

	// TODO: Max name length
	if cfg.username == "" {
		log.Fatal("Provide a username")
	}

	// TODO: Password length checks!
	if cfg.password == "" || len(cfg.password) < 8 {
		log.Fatal("Invalid password")
	}

	database, err := db.Open(os.Getenv("DATABASE_PATH"))
	if err != nil {
		log.Fatalf("initialize database: %v", err)
	}

	ur := repository.NewUserRepository(database)
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Hashing password: %v", err)
	}

	err = ur.ChangePassswordFromCli(cfg.username, hash)
	if err != nil {
		log.Fatalf("Changing password: %v", err)
	}

	fmt.Println("Changed password successfully for user: ", cfg.username)
}
