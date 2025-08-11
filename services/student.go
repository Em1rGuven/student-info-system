package services

import (
	"fiberGo/data"
	"fiberGo/database"
	"fiberGo/types"

	"github.com/gofiber/fiber/v2"
)

func AddStudent(c *fiber.Ctx) error {
	var s types.OgrenciEkle

	if err := c.BodyParser(&s); err != nil {
		return c.JSON(fiber.Map{
			"mesaj": "hatali islem",
		})
	}

	if res := database.DATABASE.Create(&s); res.Error != nil {
		return c.JSON(fiber.Map{
			"mesaj": "hatali islem",
		})
	}

	return c.JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}

func ListStudents(c *fiber.Ctx) error {
	var o []data.Ogrenciler
	if res := database.DATABASE.Find(&o); res.Error != nil {
		return c.JSON(fiber.Map{
			"mesaj": "hatali islem",
		})
	}

	return c.JSON(o)
}

func ListByLevel(c *fiber.Ctx) error {
	var ogr []data.Ogrenciler
	par := c.Params("seviye")
	if res := database.DATABASE.Model(&data.Ogrenciler{}).Where("seviye = ?", par).Find(&ogr); res.Error != nil {
		return c.JSON(fiber.Map{
			"mesaj": "hatali islem",
		})
	} else if len(ogr) == 0 {
		return c.JSON(fiber.Map{
			"mesaj": "hatali islem",
		})
	}
	return c.JSON(ogr)
}

func UpdateByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var up types.SeviyeGuncelle // Değişecekler up değişkenine atanır

	if err := c.BodyParser(&up); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"mesaj": "hatali istek",
		})
	}

	res := database.DATABASE.Model(&data.Ogrenciler{}).Where("id = ?", id).Updates(up)

	if res.RowsAffected == 0 {
		return c.Status(400).JSON(fiber.Map{
			"mesaj": "basarisiz islem",
		})
	}

	return c.JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}

func DeleteByStudentName(c *fiber.Ctx) error {
	name := c.Params("isim")

	result := database.DATABASE.Delete(&data.Ogrenciler{}, "isim = ?", name)

	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{
			"mesaj": "silinecek kayit bulunamadi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"mesaj": "islem basarili",
	})
}
