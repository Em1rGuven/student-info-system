package main

import (
	"fiberGo/data"
	"fiberGo/database"
	"fiberGo/services"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect() // Veritabanı açılır
	database.DATABASE.AutoMigrate(&data.Ogrenciler{})
	database.DATABASE.AutoMigrate(&data.Ogretmenler{})

	app := fiber.New()

	app.Static("/", "./public")

	app.Get("/ogrenciler", services.ListStudents)
	app.Post("/ogrenciler", services.AddStudent)
	app.Get("/ogrenciler/:seviye", services.ListByLevel)
	app.Put("/ogrenciler/:id", services.UpdateByID)
	app.Delete("/ogrenciler/:isim", services.DeleteByStudentName)

	app.Get("/ogretmenler", services.ListTeachers)
	app.Post("/ogretmenler", services.AddTeacher)
	app.Put("/ogretmenler/:isim", services.UpdateByName)
	app.Delete("ogretmenler/:isim", services.DeleteByTeacherName)

	app.Listen(":8080") // localhost 8080'de açılır
}
