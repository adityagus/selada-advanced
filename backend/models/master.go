package models

import "time"

// ==============================================================================
// SCHEMA: insentive
//   - insentive.log_daily_incentive
//   - insentive.leaderboard
// ==============================================================================

type LogDailyIncentive struct {
	ID                int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Tanggal           time.Time `gorm:"column:tanggal" json:"tanggal"`
	IDLogin           string    `gorm:"column:id_login" json:"id_login"`
	NamaSales         string    `gorm:"column:nama_sales" json:"nama_sales"`
	IDJabatan         int       `gorm:"column:id_jabatan" json:"id_jabatan"`
	NmJabatan         string    `gorm:"column:nm_jabatan" json:"nm_jabatan"`
	IDCabang          int       `gorm:"column:id_cabang" json:"id_cabang"`
	NmCabang          string    `gorm:"column:nm_cabang" json:"nm_cabang"`
	TotalEmas         float64   `gorm:"column:total_emas" json:"total_emas"`
	TotalNonEmas      float64   `gorm:"column:total_non_emas" json:"total_non_emas"`
	GramasiEmas       float64   `gorm:"column:gramasi_emas" json:"gramasi_emas"`
	BiayaAdminEmas    float64   `gorm:"column:biaya_admin_emas" json:"biaya_admin_emas"`
	BiayaAdminNonEmas float64   `gorm:"column:biaya_admin_non_emas" json:"biaya_admin_non_emas"`
	PoinTotal         float64   `gorm:"column:poin_total" json:"poin_total"`
	TargetPoin        float64   `gorm:"column:target_poin" json:"target_poin"`
	IsQualified       int       `gorm:"column:is_qualified" json:"is_qualified"`
	AppliedRate       float64   `gorm:"column:applied_rate" json:"applied_rate"`
	BonusGramasi      float64   `gorm:"column:bonus_gramasi" json:"bonus_gramasi"`
	BonusElektronik   float64   `gorm:"column:bonus_elektronik" json:"bonus_elektronik"`
	IsBonus           int       `gorm:"column:is_bonus" json:"is_bonus"`
	EstimasiInsentif  float64   `gorm:"column:estimasi_insentif" json:"estimasi_insentif"`
	TotalTakeHome     float64   `gorm:"column:total_take_home" json:"total_take_home"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"created_at"`
}

func (LogDailyIncentive) TableName() string {
	return "insentive.log_daily_incentive"
}

type Leaderboard struct {
	ID                int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PeriodeTahun      int       `gorm:"column:periode_tahun" json:"periode_tahun"`
	PeriodeBulan      int       `gorm:"column:periode_bulan" json:"periode_bulan"`
	PeriodeKode       string    `gorm:"column:periode_kode" json:"periode_kode"`
	RankPosition      int       `gorm:"column:rank_position" json:"rank_position"`
	SalesEmployeeID   int       `gorm:"column:sales_employee_id" json:"sales_employee_id"`
	IDLogin           string    `gorm:"column:id_login" json:"id_login"`
	NamaSales         string    `gorm:"column:nama_sales" json:"nama_sales"`
	IDCabang          int       `gorm:"column:id_cabang" json:"id_cabang"`
	NmCabang          string    `gorm:"column:nm_cabang" json:"nm_cabang"`
	TotalEmas         float64   `gorm:"column:total_emas" json:"total_emas"`
	TotalNonEmas      float64   `gorm:"column:total_non_emas" json:"total_non_emas"`
	TotalOmzet        float64   `gorm:"column:total_omzet" json:"total_omzet"`
	Points            float64   `gorm:"column:points" json:"points"`
	GapToNext         float64   `gorm:"column:gap_to_next" json:"gap_to_next"`
	TotalParticipants int       `gorm:"column:total_participants" json:"total_participants"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Leaderboard) TableName() string {
	return "insentive.leaderboard"
}

// ==============================================================================
// SCHEMA: master
//   - master.tb_aktivitas
//   - master.tb_target
//   - master.tb_katcust
//   - master.tb_customer (in customer.go)
//   - master.tb_hslaktiv (in rencana.go / here)
// ==============================================================================

type Aktivitas struct {
	IDAktiv   int    `gorm:"column:id_aktiv;primaryKey;autoIncrement" json:"id_aktiv"`
	NamaAktiv string `gorm:"column:nama_aktiv" json:"nama_aktiv"`
	KetAktiv  string `gorm:"column:ket_aktiv" json:"ket_aktiv"`
	Status    int    `gorm:"column:status" json:"status"`
}

func (Aktivitas) TableName() string {
	return "master.tb_aktivitas"
}

type Target struct {
	IDTarget     int     `gorm:"column:id_target;primaryKey;autoIncrement" json:"id_target"`
	IDJabatan    int     `gorm:"column:id_jabatan" json:"id_jabatan"`
	NmJabatan    string  `gorm:"column:nm_jabatan" json:"nm_jabatan"`
	TargetPoin   float64 `gorm:"column:target_poin" json:"target_poin"`
	TargetOmzet  float64 `gorm:"column:target_omzet" json:"target_omzet"`
	TargetLeads  int     `gorm:"column:target_leads" json:"target_leads"`
	TargetDO     int     `gorm:"column:target_do" json:"target_do"`
	RateInsentif float64 `gorm:"column:rate_insentif" json:"rate_insentif"`
	Bulan        int     `gorm:"column:bulan" json:"bulan"`
	Tahun        int     `gorm:"column:tahun" json:"tahun"`
	Status       int     `gorm:"column:status" json:"status"`
}

func (Target) TableName() string {
	return "master.tb_target"
}

type KatCust struct {
	IDKatcust   int    `gorm:"column:id_katcust;primaryKey;autoIncrement" json:"id_katcust"`
	NamaKatcust string `gorm:"column:nama_katcust" json:"nama_katcust"`
	KetKatcust  string `gorm:"column:ket_katcust" json:"ket_katcust"`
}

func (KatCust) TableName() string {
	return "master.tb_katcust"
}

type HslAktiv struct {
	IDHslaktiv   int    `gorm:"column:id_hslaktiv;primaryKey;autoIncrement" json:"id_hslaktiv"`
	NamaHslaktiv string `gorm:"column:nama_hslaktiv" json:"nama_hslaktiv"`
	KetHslaktiv  string `gorm:"column:ket_hslaktiv" json:"ket_hslaktiv"`
	Status       int    `gorm:"column:status" json:"status"`
}

func (HslAktiv) TableName() string {
	return "master.tb_hslaktiv"
}

// ==============================================================================
// SCHEMA: audit
//   - audit.tb_audittrail
// ==============================================================================

type AuditTrail struct {
	IDAudit    int       `gorm:"column:id_audit;primaryKey;autoIncrement" json:"id_audit"`
	TglAudit   time.Time `gorm:"column:tgl_audit" json:"tgl_audit"`
	IDLogin    string    `gorm:"column:id_login" json:"id_login"`
	Aksi       string    `gorm:"column:aksi" json:"aksi"`
	Modul      string    `gorm:"column:modul" json:"modul"`
	Keterangan string    `gorm:"column:keterangan" json:"keterangan"`
	IPAddress  string    `gorm:"column:ip_address" json:"ip_address"`
	UserAgent  string    `gorm:"column:user_agent" json:"user_agent"`
}

func (AuditTrail) TableName() string {
	return "audit.tb_audittrail"
}

// ==============================================================================
// SCHEMA: inquiry
//   - inquiry.tb_rencana (in rencana.go)
//   - inquiry.tb_rencana_det (in rencana.go)
//   - inquiry.tb_img
//   - inquiry.tb_cronkpi
// ==============================================================================

type Img struct {
	IDImg     int       `gorm:"column:id_img;primaryKey;autoIncrement" json:"id_img"`
	DetrenImg int       `gorm:"column:detren_img" json:"detren_img"`
	NameImg   string    `gorm:"column:name_img" json:"name_img"`
	URLImg    string    `gorm:"column:url_img" json:"url_img"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Img) TableName() string {
	return "inquiry.tb_img"
}

type CronKPI struct {
	IDCronkpi   int       `gorm:"column:id_cronkpi;primaryKey;autoIncrement" json:"id_cronkpi"`
	Tanggal     time.Time `gorm:"column:tanggal" json:"tanggal"`
	Bulan       int       `gorm:"column:bulan" json:"bulan"`
	Tahun       int       `gorm:"column:tahun" json:"tahun"`
	IDLogin     string    `gorm:"column:id_login" json:"id_login"`
	IDCabang    int       `gorm:"column:id_cabang" json:"id_cabang"`
	Leads       int       `gorm:"column:leads" json:"leads"`
	Prospect    int       `gorm:"column:prospect" json:"prospect"`
	HotProspect int       `gorm:"column:hot_prospect" json:"hot_prospect"`
	DoSBG       int       `gorm:"column:do_sbg" json:"do_sbg"`
	Batal       int       `gorm:"column:batal" json:"batal"`
	Poin        float64   `gorm:"column:poin" json:"poin"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (CronKPI) TableName() string {
	return "inquiry.tb_cronkpi"
}

// ==============================================================================
// SCHEMA: report
//   - report.report_insentive
//   - report.report_performance_sales
// ==============================================================================

type ReportInsentive struct {
	ID                 int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PeriodeTahun       int       `gorm:"column:periode_tahun" json:"periode_tahun"`
	PeriodeBulan       int       `gorm:"column:periode_bulan" json:"periode_bulan"`
	PeriodeKode        string    `gorm:"column:periode_kode" json:"periode_kode"`
	IDCabang           int       `gorm:"column:id_cabang" json:"id_cabang"`
	NmCabang           string    `gorm:"column:nm_cabang" json:"nm_cabang"`
	IDSales            string    `gorm:"column:id_sales" json:"id_sales"`
	NamaSales          string    `gorm:"column:nama_sales" json:"nama_sales"`
	IDJabatan          int       `gorm:"column:id_jabatan" json:"id_jabatan"`
	NmJabatan          string    `gorm:"column:nm_jabatan" json:"nm_jabatan"`
	TotalEmas          float64   `gorm:"column:total_emas" json:"total_emas"`
	TotalNonEmas       float64   `gorm:"column:total_non_emas" json:"total_non_emas"`
	GramasiEmas        float64   `gorm:"column:gramasi_emas" json:"gramasi_emas"`
	BiayaAdminEmas     float64   `gorm:"column:biaya_admin_emas" json:"biaya_admin_emas"`
	BiayaAdminNonEmas  float64   `gorm:"column:biaya_admin_non_emas" json:"biaya_admin_non_emas"`
	TotalAdminAlokasi  float64   `gorm:"column:total_admin_alokasi" json:"total_admin_alokasi"`
	PoinEmas           float64   `gorm:"column:poin_emas" json:"poin_emas"`
	PoinNonEmas        float64   `gorm:"column:poin_non_emas" json:"poin_non_emas"`
	PoinTotal          float64   `gorm:"column:poin_total" json:"poin_total"`
	TargetPoin         float64   `gorm:"column:target_poin" json:"target_poin"`
	IsQualified        bool      `gorm:"column:is_qualified" json:"is_qualified"`
	AppliedRate        float64   `gorm:"column:applied_rate" json:"applied_rate"`
	BonusGramasi       float64   `gorm:"column:bonus_gramasi" json:"bonus_gramasi"`
	BonusElektronik    float64   `gorm:"column:bonus_elektronik" json:"bonus_elektronik"`
	EstimasiInsentif   float64   `gorm:"column:estimasi_insentif" json:"estimasi_insentif"`
	TotalTakeHome      float64   `gorm:"column:total_take_home" json:"total_take_home"`
	IsLocked           bool      `gorm:"column:is_locked" json:"is_locked"`
	SnapshotAt         time.Time `gorm:"column:snapshot_at" json:"snapshot_at"`
}

func (ReportInsentive) TableName() string {
	return "report.report_insentive"
}

type ReportPerformanceSales struct {
	ID               int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PeriodeTahun     int       `gorm:"column:periode_tahun" json:"periode_tahun"`
	PeriodeBulan     int       `gorm:"column:periode_bulan" json:"periode_bulan"`
	PeriodeKode      string    `gorm:"column:periode_kode" json:"periode_kode"`
	IDCabang         int       `gorm:"column:id_cabang" json:"id_cabang"`
	NmCabang         string    `gorm:"column:nm_cabang" json:"nm_cabang"`
	IDSales          string    `gorm:"column:id_sales" json:"id_sales"`
	NamaSales        string    `gorm:"column:nama_sales" json:"nama_sales"`
	TotalLeads       int       `gorm:"column:total_leads" json:"total_leads"`
	TotalProspect    int       `gorm:"column:total_prospect" json:"total_prospect"`
	TotalHotProspect int       `gorm:"column:total_hot_prospect" json:"total_hot_prospect"`
	TotalSBGDeal     int       `gorm:"column:total_sbg_deal" json:"total_sbg_deal"`
	TotalBatal       int       `gorm:"column:total_batal" json:"total_batal"`
	TotalBooking     int       `gorm:"column:total_booking" json:"total_booking"`
	NewCIF           int       `gorm:"column:new_cif" json:"new_cif"`
	TotalTrxCount    int       `gorm:"column:total_trx_count" json:"total_trx_count"`
	EstimasiUPCair   float64   `gorm:"column:estimasi_up_cair" json:"estimasi_up_cair"`
	RealisasiOmzet   float64   `gorm:"column:realisasi_omzet" json:"realisasi_omzet"`
	ConversionRate   float64   `gorm:"column:conversion_rate" json:"conversion_rate"`
	IsLocked         bool      `gorm:"column:is_locked" json:"is_locked"`
	SnapshotAt       time.Time `gorm:"column:snapshot_at" json:"snapshot_at"`
}

func (ReportPerformanceSales) TableName() string {
	return "report.report_performance_sales"
}
