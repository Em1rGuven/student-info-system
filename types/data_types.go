package types

type YeniKonum struct {
	Konum string
}

type KonumYazdir struct {
	Konum string
}

func (KonumYazdir) TableName() string { // Yazdırılacak tablonun adını belirler
	return "subeler"
}

type OgrenciEkle struct {
	Isim   string
	Seviye int
}

func (OgrenciEkle) TableName() string { // Yazdırılacak tablonun adını belirler
	return "ogrenciler"
}

type SeviyeGuncelle struct {
	Seviye int
}

type OgretmenEkle struct {
	Isim  string
	Brans string
}

func (OgretmenEkle) TableName() string { // Yazdırılacak tablonun adını belirler
	return "ogretmenler"
}
