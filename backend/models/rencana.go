package models

import "time"

// Rencana represents the tb_rencana table in PostgreSQL Selada
type Rencana struct {
	IDRencana    int    `gorm:"column:id_rencana;primaryKey;autoIncrement"`
	IDCustomer   int    `gorm:"column:id_customer"`
	IDLogin      string `gorm:"column:id_login"`
	IDSumbercust string `gorm:"column:id_sumbercust"`
	IDAktivitas  string `gorm:"column:id_aktivitas"`
	IDJenis      string `gorm:"column:id_jenis"`
}

// TableName overrides the default table name for Rencana
func (Rencana) TableName() string {
	return "inquiry.tb_rencana"
}

// RencanaDet represents the tb_rencana_det table in PostgreSQL Selada
type RencanaDet struct {
<<<<<<< Updated upstream
	KetAktivitas string    `gorm:"column:ket_aktivitas"`
	IDRencanaDet int       `gorm:"column:id_rencana_det;primaryKey;autoIncrement"`
	IDRencana    int       `gorm:"column:id_rencana"`
	TglRencana   time.Time `gorm:"column:tgl_rencana"`
	KetRencana   string    `gorm:"column:ket_rencana"`
	IDHslaktiv   int       `gorm:"column:id_hslaktiv"`
	Status       int       `gorm:"column:status"`
	RO           string    `gorm:"column:ro"`
	NoDO         string    `gorm:"column:no_do"`
=======
	KetAktivitas string     `gorm:"column:ket_aktivitas"`
	IDRencanaDet int        `gorm:"column:id_rencana_det;primaryKey;autoIncrement"`
	IDRencana    int        `gorm:"column:id_rencana"`
	TglRencana   time.Time  `gorm:"column:tgl_rencana"`
	TglFollowUp  *time.Time `gorm:"column:tgl_followup"`
	KetRencana   string     `gorm:"column:ket_rencana"`
	IDHslaktiv   int        `gorm:"column:id_hslaktiv"`
	Status       int        `gorm:"column:status"`
	RO           string     `gorm:"column:ro"`
	NoDO         string     `gorm:"column:no_do"`
>>>>>>> Stashed changes
}

type ApplicationSource struct {
	Code string `json:"code" gorm:"column:code"`
	Name string `json:"name" gorm:"column:name"`
}

// TableName overrides the default table name for RencanaDet
func (RencanaDet) TableName() string {
	return "inquiry.tb_rencana_det"
}

// HslAktivitas represents the master.tb_hslaktiv table in PostgreSQL Selada
type HslAktivitas struct {
	IDHslaktiv   int    `gorm:"column:id_hslaktiv;primaryKey"`
	NamaHslaktiv string `gorm:"column:nama_hslaktiv"`
}

// TableName overrides the default table name for HslAktivitas
func (HslAktivitas) TableName() string {
	return "master.tb_hslaktiv"
}

// CronDetPointFn represents the tb_crondetpointfn table in PostgreSQL Selada
type CronDetPointFn struct {
	ID        int    `gorm:"column:id;primaryKey;autoIncrement"`
	Bln       int    `gorm:"column:bln"`
	Thn       int    `gorm:"column:thn"`
	IDSales   string `gorm:"column:id_sales"`
	Pleads    int    `gorm:"column:pleads"`
	Pfu       int    `gorm:"column:pfu"`
	Pdo       int    `gorm:"column:pdo"`
	Pakurdat  int    `gorm:"column:pakurdat"`
	Leadstodo int    `gorm:"column:leadstodo"`
	Leadspal  int    `gorm:"column:leadspal"`
}

// TableName overrides the default table name for CronDetPointFn
func (CronDetPointFn) TableName() string {
	return "tb_crondetpointfn"
}
