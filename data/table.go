package data

type Ogrenciler struct {
	ID     int    `json:"id"`
	Isim   string `json:"isim"`
	Seviye int    `json:"seviye"`
}

func (Ogrenciler) TableName() string {
	return "ogrenciler"
}

type Ogretmenler struct {
	ID    int    `json:"id"`
	Isim  string `json:"isim"`
	Brans string `json:"brans"`
}

func (Ogretmenler) TableName() string {
	return "ogretmenler"
}
