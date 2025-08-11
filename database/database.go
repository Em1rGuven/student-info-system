package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DATABASE *gorm.DB // DATABASE değişkeni ile global olarak "dershabe.db" dosyasına erişilebilir

func errCheck(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func Connect() {
	db, err := gorm.Open(sqlite.Open("./database/dershane.db"))
	errCheck(err)
	DATABASE = db
}
