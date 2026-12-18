package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"go-api/config"
)

type bookingRow struct {
	Tanggal      time.Time `gorm:"column:tgl_rencana"`
	TanggalStr   string    `gorm:"column:tanggal"`
	IDLogin      string    `gorm:"column:id_login"`
	NoDO         string    `gorm:"column:no_do"`
	NamaCustomer string    `gorm:"column:nama_customer"`
	IDProduk     string    `gorm:"column:id_produk"`
}

type txDetail struct {
	DocNo           string     `gorm:"column:doc_no"`
	SubmissionDate  *time.Time `gorm:"column:submission_date"`
	RequestedLoan   float64    `gorm:"column:requested_loan"`
	AdminCostAmount float64    `gorm:"column:admin_cost_amount"`
	OfferingName    string     `gorm:"column:offering_name"`
	ProductID       int        `gorm:"column:product_id"`
	CustomerName    string     `gorm:"column:full_name"`
	SalesEmployeeID int        `gorm:"column:sales_employee_id"`
	Gramasi         float64    `gorm:"column:gramasi"`
}

type userMeta struct {
	Nama      string `gorm:"column:nama"`
	IDJabatan int    `gorm:"column:id_jabatan"`
	NmJabatan string `gorm:"column:nm_jabatan"`
}

func resolveProjectedRate(idJabatan int, nmJabatan string) float64 {
	nmUpper := strings.ToUpper(strings.TrimSpace(nmJabatan))
	if strings.Contains(nmUpper, "TRAINEE") || strings.Contains(nmUpper, " TRN") || strings.HasSuffix(nmUpper, "TRN") {
		return 0.20
	}
	if strings.Contains(nmUpper, "SENIOR") || strings.Contains(nmUpper, " SEN") || strings.HasSuffix(nmUpper, "SEN") || idJabatan == 29 {
		return 0.35
	}
	return 0.25
}

func main() {
	fromFlag := flag.String("from", "2026-12-12", "Start booking date (YYYY-MM-DD)")
	toFlag := flag.String("to", "2026-12-18", "End booking date (YYYY-MM-DD)")
	applyFlag := flag.Bool("apply", false, "Apply changes to insentive.log_daily_incentive (default is dry-run)")
	flag.Parse()

	if _, err := time.Parse("2006-01-02", *fromFlag); err != nil {
		log.Fatalf("invalid --from date %q: %v", *fromFlag, err)
	}
	if _, err := time.Parse("2006-01-02", *toFlag); err != nil {
		log.Fatalf("invalid --to date %q: %v", *toFlag, err)
	}

	if err := config.LoadEnv(".env"); err != nil {
		log.Printf("peringatan .env: %v", err)
	}

	config.ConnectDatabases()
	if config.DBSelada == nil {
		log.Fatal("DBSelada tidak terhubung")
	}

	// Inspect actual columns on insentive.log_daily_incentive
	var colNames []string
	if err := config.DBSelada.Raw(`
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema = 'insentive' AND table_name = 'log_daily_incentive'
	`).Scan(&colNames).Error; err != nil {
		log.Fatalf("gagal membaca kolom insentive.log_daily_incentive: %v", err)
	}
	colSet := make(map[string]bool, len(colNames))
	for _, c := range colNames {
		colSet[strings.ToLower(strings.TrimSpace(c))] = true
	}

	var bookings []bookingRow
	err := config.DBSelada.Table("inquiry.tb_rencana_det rd").
		Select("rd.tgl_rencana, TO_CHAR(rd.tgl_rencana::date, 'YYYY-MM-DD') AS tanggal, COALESCE(NULLIF(TRIM(r.assigned_sales), ''), TRIM(r.id_login)) AS id_login, TRIM(rd.no_do) AS no_do, COALESCE(c.nama, 'Nasabah') AS nama_customer, COALESCE(CAST(rd.id_produk AS TEXT), '') AS id_produk").
		Joins("JOIN inquiry.tb_rencana r ON rd.id_rencana = r.id_rencana").
		Joins("LEFT JOIN master.tb_customer c ON r.id_customer = c.id_customer").
		Where("rd.id_hslaktiv = 7 AND COALESCE(TRIM(rd.no_do), '') <> '' AND COALESCE(rd.status, 1) <> 0").
		Where("rd.tgl_rencana::date BETWEEN ? AND ?", *fromFlag, *toFlag).
		Order("rd.tgl_rencana ASC, rd.id_rencana_det ASC").
		Scan(&bookings).Error
	if err != nil {
		log.Fatalf("gagal membaca booking dari tb_rencana_det: %v", err)
	}

	fmt.Printf("Periode booking: %s s/d %s | Ditemukan %d baris booking SBG\n", *fromFlag, *toFlag, len(bookings))
	if len(bookings) == 0 {
		return
	}

	docNoSet := make(map[string]struct{})
	var docNos []string
	for _, b := range bookings {
		if b.NoDO == "" {
			continue
		}
		if _, ok := docNoSet[b.NoDO]; !ok {
			docNoSet[b.NoDO] = struct{}{}
			docNos = append(docNos, b.NoDO)
		}
	}

	txByDoc := make(map[string]txDetail)
	if config.DBPostgres != nil && len(docNos) > 0 {
		var rows []txDetail
		if err := config.DBPostgres.Table("gadai.transactions t").
			Select("TRIM(t.doc_no) AS doc_no, t.submission_date, COALESCE(t.requested_loan, 0) AS requested_loan, COALESCE(t.admin_cost_amount, 0) AS admin_cost_amount, COALESCE(o.offering_name, '') AS offering_name, COALESCE(o.product_id, 1) AS product_id, COALESCE(c.full_name, 'Nasabah') AS full_name, COALESCE(t.sales_employee_id, 0) AS sales_employee_id, COALESCE(SUM(rg.net_weight), 0) AS gramasi").
			Joins("LEFT JOIN product.product_offerings o ON t.offering_id = o.offering_id").
			Joins("LEFT JOIN customer.customers c ON t.customer_id = c.customer_id").
			Joins("LEFT JOIN gadai.transaction_items rg ON rg.transaction_id = t.transaction_id").
			Where("TRIM(t.doc_no) IN ?", docNos).
			Group("TRIM(t.doc_no), t.submission_date, t.requested_loan, t.admin_cost_amount, o.offering_name, o.product_id, c.full_name, t.sales_employee_id").
			Scan(&rows).Error; err != nil {
			log.Printf("peringatan: gagal query gadai.transactions: %v", err)
		} else {
			for _, r := range rows {
				txByDoc[strings.ToUpper(strings.TrimSpace(r.DocNo))] = r
			}
		}
	}

	userCache := make(map[string]userMeta)
	getUserMeta := func(login string) userMeta {
		lk := strings.ToLower(login)
		if m, ok := userCache[lk]; ok {
			return m
		}
		var m userMeta
		if config.DBMysqlPos != nil {
			_ = config.DBMysqlPos.Table("tbl_user u").
				Select("COALESCE(u.nama, u.username) AS nama, COALESCE(u.id_jabatan, 0) AS id_jabatan, COALESCE(j.nm_jabatan, '') AS nm_jabatan").
				Joins("LEFT JOIN mst_jabatan j ON j.id_jabatan = u.id_jabatan").
				Where("LOWER(u.username) = LOWER(?)", login).
				Limit(1).
				Scan(&m).Error
		}
		userCache[lk] = m
		return m
	}

	filterExistingCols := func(row map[string]interface{}) map[string]interface{} {
		out := make(map[string]interface{}, len(row))
		for k, v := range row {
			if colSet[strings.ToLower(k)] {
				out[k] = v
			}
		}
		return out
	}

	seenDoc := make(map[string]bool)
	inserted, skipped := 0, 0
	for _, b := range bookings {
		login := strings.TrimSpace(b.IDLogin)
		docKey := strings.ToUpper(strings.TrimSpace(b.NoDO))
		if login == "" || docKey == "" || seenDoc[docKey] {
			continue
		}
		seenDoc[docKey] = true

		var existCount int64
		if colSet["no_sbg"] {
			_ = config.DBSelada.Table("insentive.log_daily_incentive").
				Where("UPPER(TRIM(COALESCE(no_sbg, ''))) = ?", docKey).
				Count(&existCount).Error
		}

		prodID := 1
		if b.IDProduk == "2" || b.IDProduk == "3" {
			prodID = 2
		}
		jenisTrx := "Emas"
		if prodID == 2 {
			jenisTrx = "Elektronik"
		}
		custName := b.NamaCustomer
		loan := 0.0
		adminCost := 0.0
		salesID := ""
		var tglSopiga *time.Time

		if td, ok := txByDoc[docKey]; ok {
			prodID = td.ProductID
			if strings.TrimSpace(td.OfferingName) != "" {
				jenisTrx = td.OfferingName
			} else if prodID == 2 || prodID == 3 {
				jenisTrx = "Elektronik"
			}
			if strings.TrimSpace(td.CustomerName) != "" && td.CustomerName != "Nasabah" {
				custName = td.CustomerName
			}
			loan = td.RequestedLoan
			adminCost = td.AdminCostAmount
			if td.SalesEmployeeID > 0 {
				salesID = fmt.Sprintf("%d", td.SalesEmployeeID)
			}
			tglSopiga = td.SubmissionDate
		}

		isNonEmas := prodID == 2 || prodID == 3 ||
			strings.Contains(strings.ToLower(jenisTrx), "elektronik") ||
			strings.Contains(strings.ToLower(jenisTrx), "non")
		divisor := 15000000.0
		if isNonEmas {
			divisor = 2000000.0
		}
		poin := math.Round((loan/divisor)*100) / 100
		meta := getUserMeta(login)
		rate := resolveProjectedRate(meta.IDJabatan, meta.NmJabatan)
		potensi := math.Round((adminCost * 0.45) * rate)

		status := "INSERT"
		if existCount > 0 {
			status = "SKIP"
		}
		fmt.Printf("[%s] %s | %-18s | %-18s | %-22s | Pinjaman:%12.0f | Poin:%5.2f | Potensi:%9.0f\n",
			status, b.TanggalStr, login, b.NoDO, custName, loan, poin, potensi)

		if !*applyFlag {
			continue
		}
		if existCount > 0 {
			skipped++
			continue
		}

		payload := filterExistingCols(map[string]interface{}{
			"no_sbg":           b.NoDO,
			"tgl_trx":          b.TanggalStr,
			"tglselada":        b.Tanggal,
			"tglsopigapro":     tglSopiga,
			"created_at":       time.Now(),
			"sales_id":         salesID,
			"user_login":       login,
			"jenis_trx":        jenisTrx,
			"nama_customer":    custName,
			"nominal_pinjaman": loan,
			"poin":             poin,
			"potensi_insentif": potensi,
			"product_id":       prodID,
			"is_bonus":         0,
		})
		if len(payload) == 0 {
			log.Fatalf("tidak ada kolom yang cocok pada insentive.log_daily_incentive (kolom ditemukan: %v)", colNames)
		}
		if err := config.DBSelada.Table("insentive.log_daily_incentive").Create(&payload).Error; err != nil {
			log.Fatalf("gagal insert log_daily_incentive (%s, %s): %v", b.TanggalStr, b.NoDO, err)
		}
		inserted++
	}

	if *applyFlag {
		fmt.Printf("\nSelesai migrate ke insentive.log_daily_incentive: %d inserted, %d skipped.\n", inserted, skipped)
	} else {
		fmt.Printf("\nDry-run selesai (%d booking). Jalankan dengan --apply untuk menyimpan ke database.\n", len(seenDoc))
	}
}
