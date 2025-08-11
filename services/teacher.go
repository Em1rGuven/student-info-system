package services

import (
	"fiberGo/data"
	"fiberGo/database"
	"fiberGo/types"

	"github.com/gofiber/fiber/v2"
)

func AddTeacher(c *fiber.Ctx) error {
	var nt types.OgretmenEkle
	if err := c.BodyParser(&nt); err != nil {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	if res := database.DATABASE.Create(&nt); res.Error != nil {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	return c.JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}

func ListTeachers(c *fiber.Ctx) error {
	var lt []data.Ogretmenler

	if err := database.DATABASE.Find(&lt); err.Error != nil {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	return c.JSON(lt)
}

func UpdateByName(c *fiber.Ctx) error {
	var ut data.Ogretmenler
	name := c.Params("isim")

	if err := c.BodyParser(&ut); err != nil {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	if res := database.DATABASE.Model(&data.Ogretmenler{}).Where("isim = ?", name).Updates(ut); res.RowsAffected == 0 {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	return c.JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}

func DeleteByTeacherName(c *fiber.Ctx) error {
	var dt data.Ogretmenler
	name := c.Params("isim")

	if err := c.BodyParser(&dt); err != nil {
		return c.JSON(fiber.Map{
			"mesaj": "islem basarisiz",
		})
	}

	if res := database.DATABASE.Delete(&data.Ogretmenler{}, "isim = ?", name); res.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{
			"mesaj": "silinecek veri bulunamadi",
		})
	}

	return c.JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}
