package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go-api/config"
	"go-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func nowWIBWallClock() time.Time {
	loc := time.FixedZone("WIB", 7*3600)
	t := time.Now().In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}

func resolveJabatanFromPOS(c *gin.Context) (int, string) {
	idJabatan := c.GetInt("id_jabatan")
	nmJabatan := c.GetString("nm_jabatan")
	username := strings.TrimSpace(c.GetString("username"))
	if username == "" {
		return idJabatan, nmJabatan
	}
	if config.DBMysqlPos == nil {
		config.ConnectMySQLPos()
	}
	if config.DBMysqlPos != nil {
		var posMeta struct {
			IDJabatan int    `gorm:"column:id_jabatan"`
			NmJabatan string `gorm:"column:nm_jabatan"`
		}
		if err := config.DBMysqlPos.Table("tbl_user u").
			Select("u.id_jabatan, COALESCE(j.nm_jabatan, '') AS nm_jabatan").
			Joins("LEFT JOIN mst_jabatan j ON j.id_jabatan = u.id_jabatan").
			Where("LOWER(u.username) = LOWER(?)", username).
			Limit(1).
			Scan(&posMeta).Error; err == nil {
			if posMeta.IDJabatan > 0 {
				idJabatan = posMeta.IDJabatan
			}
			if posMeta.NmJabatan != "" {
				nmJabatan = posMeta.NmJabatan
			}
		}
	}
	return idJabatan, nmJabatan
}

func isITSpv(c *gin.Context) bool {
	_, nmJabatan := resolveJabatanFromPOS(c)
	return strings.Contains(strings.ToUpper(nmJabatan), "IT SPV")
}

// InquiryCountsHandler returns the counts for badge indicators
func InquiryCountsHandler(c *gin.Context) {
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada tidak terhubung"})
		return
	}

	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	targetUser := userId.(string)
	if salesParam := c.Query("sales_user"); salesParam != "" {
		targetUser = salesParam
	} else if userParam := c.Query("user"); userParam != "" {
		targetUser = userParam
	}

	type ScanResult struct {
		IdHslaktiv int
		Total      int
	}

	var results []ScanResult
	query := config.DBSelada.Table("inquiry.tb_rencana_det rd_sub").
		Select("rd_sub.id_hslaktiv, COUNT(*) as total").
		Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) as max_id FROM inquiry.tb_rencana_det WHERE COALESCE(status, 1) <> 0 GROUP BY id_rencana) latest ON rd_sub.id_rencana_det = latest.max_id").
		Joins("JOIN inquiry.tb_rencana a ON rd_sub.id_rencana = a.id_rencana").
		Where("COALESCE(rd_sub.status, 1) <> 0")

	if !isITSpv(c) {
		u := userId.(string)
		query = query.Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?))", u, u)
	} else if targetUser != "" && strings.ToLower(targetUser) != "all" && targetUser != "*" && targetUser != userId.(string) {
		query = query.Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?))", targetUser, targetUser)
	}

	err := query.Group("rd_sub.id_hslaktiv").
		Scan(&results).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data counts"})
		return
	}

	counts := gin.H{
		"all":         0,
		"leads":       0,
		"prospect":    0,
		"hotprospect": 0,
		"sbg":         0,
		"batal":       0,
	}

	leads := 0
	prospect := 0
	hotprospect := 0

	for _, r := range results {
		switch r.IdHslaktiv {
		case 1:
			counts["leads"] = r.Total
			leads = r.Total
		case 2:
			counts["prospect"] = r.Total
			prospect = r.Total
		case 3:
			counts["hotprospect"] = r.Total
			hotprospect = r.Total
		case 7:
			counts["sbg"] = r.Total
		case 6:
			counts["batal"] = r.Total
		}
	}

	counts["all"] = leads + prospect + hotprospect
	c.JSON(http.StatusOK, counts)
}

// InquiryItem represents inquiry record in Datatables response
type InquiryItem struct {
	IDRencana      int    `json:"id_rencana" gorm:"column:id_rencana"`
	IDCustomer     int    `json:"id_customer" gorm:"column:id_customer"`
	Nama           string `json:"nama" gorm:"column:nama"`
	Hp             string `json:"hp" gorm:"column:hp"`
	Alamat         string `json:"alamat" gorm:"column:alamat"`
	Rt             string `json:"rt" gorm:"column:rt"`
	Rw             string `json:"rw" gorm:"column:rw"`
	Kelurahan      string `json:"kelurahan" gorm:"column:kelurahan"`
	Kecamatan      string `json:"kecamatan" gorm:"column:kecamatan"`
	Kota           string `json:"kota" gorm:"column:kota"`
	TglRencana     string `json:"tgl_rencana" gorm:"column:tgl_rencana"`
	NamaHslaktiv   string `json:"nama_hslaktiv" gorm:"column:nama_hslaktiv"`
	IDHslaktiv     int    `json:"id_hslaktiv" gorm:"column:id_hslaktiv"`
	KetRencana     string `json:"ket_rencana" gorm:"column:ket_rencana"`
	IDRencanaDet   int    `json:"id_rencana_det" gorm:"column:id_rencana_det"`
	KetAktivitas   string `json:"ket_aktivitas" gorm:"column:ket_aktivitas"`
	Aktivitas      string `json:"aktivitas" gorm:"column:aktivitas"`
	Jenis          string `json:"jenis" gorm:"column:jenis"`
	Tujuan         string `json:"tujuan" gorm:"column:tujuan"`
	StatusCustomer string `json:"status_customer" gorm:"column:status_customer"`
	AssignedSales  string `json:"assigned_sales" gorm:"column:assigned_sales"`
	IsLocked       bool   `json:"is_locked" gorm:"column:is_locked"`
	IDSumbercust   string `json:"id_sumbercust" gorm:"column:id_sumbercust"`
	UrlImg         string `json:"url_img" gorm:"column:url_img"`
	NameImg        string `json:"name_img" gorm:"column:name_img"`
	SelisihHari    int    `json:"selisih_hari" gorm:"column:selisih_hari"`
	NoDO           string `json:"no_do" gorm:"column:no_do"`
}

// InquiryListRequest represents Datatables query parameters
type InquiryListRequest struct {
	ID           string `form:"id"`
	StatusFilter string `form:"status_filter"`
	Status       string `form:"status"`
	Search       string `form:"search[value]"`
	SearchDirect string `form:"search"`
	Start        int    `form:"start"`
	Length       int    `form:"length"`
}

func normalizeMasterScalar(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(s), &obj); err == nil {
			for _, key := range []string{"id", "code", "kd_ref_cust", "name", "nm_ref_cust"} {
				if v, ok := obj[key]; ok && v != nil {
					str := strings.TrimSpace(fmt.Sprintf("%v", v))
					if str != "" && str != "<nil>" {
						return str
					}
				}
			}
		}
	}
	return s
}

// InquiryListHandler handles GET /api/inquiry/filter
func InquiryListHandler(c *gin.Context) {
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada tidak terhubung"})
		return
	}

	searchParam := c.Query("search")

	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req InquiryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter tidak valid"})
		return
	}

	if req.Length <= 0 {
		req.Length = 10
	}

	var items []InquiryItem

	targetUser := userId.(string)
	if salesParam := c.Query("sales_user"); salesParam != "" {
		targetUser = salesParam
	} else if userParam := c.Query("user"); userParam != "" {
		targetUser = userParam
	}

	baseQuery := config.DBSelada.Table("inquiry.tb_rencana a").
		Joins("JOIN master.tb_customer b ON b.id_customer = a.id_customer").
		Joins("JOIN inquiry.tb_rencana_det rd ON rd.id_rencana = a.id_rencana").
		Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) as max_id FROM inquiry.tb_rencana_det WHERE COALESCE(status, 1) <> 0 GROUP BY id_rencana) latest ON rd.id_rencana_det = latest.max_id").
		Joins("LEFT JOIN master.tb_hslaktiv ha ON ha.id_hslaktiv = rd.id_hslaktiv").
		Joins("LEFT JOIN LATERAL (SELECT i.url_img, i.name_img FROM inquiry.tb_img i JOIN inquiry.tb_rencana_det rd2 ON rd2.id_rencana_det = i.detren_img WHERE rd2.id_rencana = a.id_rencana AND (COALESCE(i.url_img, '') <> '' OR COALESCE(i.name_img, '') <> '') ORDER BY (rd2.id_rencana_det = rd.id_rencana_det) DESC, i.detren_img DESC LIMIT 1) img ON true").
		Where("COALESCE(rd.status, 1) <> 0")

	idFilter := strings.TrimSpace(req.ID)
	if idFilter == "" && searchParam == "" {
		baseQuery = baseQuery.Where("rd.id_hslaktiv NOT IN ?", []int{6})
	}

	if !isITSpv(c) {
		u := userId.(string)
		baseQuery = baseQuery.Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?))", u, u)
	} else if targetUser != "" && strings.ToLower(targetUser) != "all" && targetUser != "*" {
		baseQuery = baseQuery.Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?))", targetUser, targetUser)
	}

	if idFilter != "" {
		baseQuery = baseQuery.Where("(CAST(a.id_rencana AS TEXT) = ? OR CAST(a.id_customer AS TEXT) = ? OR CAST(rd.id_rencana_det AS TEXT) = ?)", idFilter, idFilter, idFilter)
	} else {
		filterStatus := req.StatusFilter
		if filterStatus == "" {
			filterStatus = req.Status
		}

		switch strings.ToLower(filterStatus) {
		case "leads":
			baseQuery = baseQuery.Where("(rd.id_hslaktiv = 1 OR ha.nama_hslaktiv ILIKE ?)", "%lead%")
		case "prospect":
			baseQuery = baseQuery.Where("(rd.id_hslaktiv = 2 OR ha.nama_hslaktiv ILIKE ? OR ha.nama_hslaktiv ILIKE ?)", "%prospect%", "%prospek%")
		case "hot prospect", "hotprospect", "hot_prospect":
			baseQuery = baseQuery.Where("(rd.id_hslaktiv = 3 OR ha.nama_hslaktiv ILIKE ?)", "%hot%")
		case "sbg", "deal", "do":
			baseQuery = baseQuery.Where("(rd.id_hslaktiv = 7 OR ha.nama_hslaktiv ILIKE ? OR ha.nama_hslaktiv ILIKE ?)", "%sbg%", "%deal%")
		case "batal":
			baseQuery = baseQuery.Where("(rd.id_hslaktiv = 6 OR ha.nama_hslaktiv ILIKE ?)", "%batal%")
		case "all", "":
			if searchParam == "" {
				baseQuery = baseQuery.Where("rd.id_hslaktiv != ?", 6)
			}
		default:
			baseQuery = baseQuery.Where("(ha.nama_hslaktiv ILIKE ? OR CAST(rd.id_hslaktiv AS TEXT) = ?)", "%"+filterStatus+"%", filterStatus)
		}

		searchVal := req.Search
		if searchVal == "" {
			searchVal = req.SearchDirect
		}

		if searchVal != "" {
			likeSearch := "%" + searchVal + "%"
			baseQuery = baseQuery.Where("(b.nama ILIKE ? OR b.hp ILIKE ? OR ha.nama_hslaktiv ILIKE ? OR CAST(a.id_rencana AS TEXT) = ? OR CAST(a.id_customer AS TEXT) = ?)", likeSearch, likeSearch, likeSearch, searchVal, searchVal)
		}

		if strings.EqualFold(c.Query("exclude_sbg"), "true") {
			baseQuery = baseQuery.Where("rd.id_hslaktiv != ?", 7)
		}

		if sourceKeysParam := strings.TrimSpace(c.Query("source_keys")); sourceKeysParam != "" {
			rawKeys := strings.Split(sourceKeysParam, ",")
			var keys []string
			for _, k := range rawKeys {
				kTrim := strings.ToLower(strings.TrimSpace(k))
				if kTrim != "" {
					keys = append(keys, kTrim)
				}
			}
			if len(keys) > 0 {
				baseQuery = baseQuery.Where("LOWER(COALESCE(a.id_sumbercust, '')) IN ?", keys)
			}
		}
	}

	var totalRecords int64
	if err := baseQuery.Session(&gorm.Session{}).Count(&totalRecords).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghitung total data"})
		return
	}

	err := baseQuery.
		Select("a.id_rencana, a.id_customer, b.nama, b.hp, b.alamat, b.rt, b.rw, b.kelurahan, b.kecamatan, b.kota, rd.tgl_rencana, ha.nama_hslaktiv, rd.id_hslaktiv, rd.ket_rencana, rd.id_rencana_det, rd.ket_aktivitas, a.id_sumbercust, b.nama as nama_cust, COALESCE(img.url_img, '') as url_img, COALESCE(img.name_img, '') as name_img, COALESCE(NULLIF(a.id_aktivitas, ''), b.aktivitas, '') as aktivitas, COALESCE(NULLIF(a.id_jenis, ''), b.jenis, '') as jenis, COALESCE(NULLIF(a.tujuan, ''), b.tujuan, '') as tujuan, COALESCE(NULLIF(a.status_customer, ''), b.status_customer, '') as status_customer, COALESCE(a.assigned_sales, '') as assigned_sales, COALESCE(a.is_locked, false) as is_locked, COALESCE(rd.selisih_hari, 0) as selisih_hari, COALESCE(TRIM(rd.no_do), '') as no_do").
		Order("rd.id_rencana_det DESC").
		Offset(req.Start).
		Limit(req.Length).
		Scan(&items).Error

	if err != nil {
		log.Printf("Gagal mengambil list inquiry: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil list inquiry"})
		return
	}

	cityIDSet := make(map[int]struct{})
	var cityIDs []int
	for idx := range items {
		items[idx].IDSumbercust = normalizeMasterScalar(items[idx].IDSumbercust)
		items[idx].Aktivitas = normalizeMasterScalar(items[idx].Aktivitas)
		items[idx].Jenis = normalizeMasterScalar(items[idx].Jenis)
		items[idx].UrlImg = normalizeInquiryImageURL(items[idx].UrlImg, items[idx].NameImg)
		if cid, convErr := strconv.Atoi(strings.TrimSpace(items[idx].Kota)); convErr == nil && cid > 0 {
			if _, exists := cityIDSet[cid]; !exists {
				cityIDSet[cid] = struct{}{}
				cityIDs = append(cityIDs, cid)
			}
		}
	}

	if len(cityIDs) > 0 && config.DBPostgres != nil {
		type cityRow struct {
			CityID   int    `gorm:"column:city_id"`
			CityName string `gorm:"column:city_name"`
		}
		var cities []cityRow
		if err := config.DBPostgres.Table("master.city").
			Select("city_id, city_name").
			Where("city_id IN ?", cityIDs).
			Scan(&cities).Error; err == nil {
			cityMap := make(map[string]string, len(cities))
			for _, city := range cities {
				cityMap[strconv.Itoa(city.CityID)] = city.CityName
			}
			for idx := range items {
				if name, ok := cityMap[strings.TrimSpace(items[idx].Kota)]; ok && name != "" {
					items[idx].Kota = name
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":            items,
		"recordsTotal":    totalRecords,
		"recordsFiltered": totalRecords,
	})
}

// InputRencanaRequest represents the payload for inputting plans
type InputRencanaRequest struct {
	KeteranganBarang *string `json:"keterangan_barang"`
	IDRencana        int     `json:"id_rencana"`
	Cust             string  `json:"cust"` // "Lama" or "Baru"
	CustLama         int     `json:"custlama"`
	Nama             string  `json:"nm"`
	Hp               string  `json:"hp"`
	SumberCust       string  `json:"sumbercust"`
	HslAktiv         int     `json:"hslaktiv"`
	KatCust          string  `json:"katcust"`
	Ket              string  `json:"ket"`
	Aktiv            int     `json:"aktiv"`
	Alamat           string  `json:"alamat"`
	Rt               string  `json:"rt"`
	Rw               string  `json:"rw"`
	Kelurahan        string  `json:"kelurahan"`
	Kecamatan        string  `json:"kecamatan"`
	Kota             string  `json:"kota"`
	KdKota           string  `json:"kd_kota"`
	TglRencana       string  `json:"tgl_rencana"`
	JamRencana       string  `json:"jam_rencana"`
	TglFollowUp      string  `json:"tgl_followup"`
	NoSbg            string  `json:"no_sbg"`
	SOA              string  `json:"soa"`
	Aktifitas        string  `json:"aktifitas"`
	JenisAplikasi    string  `json:"jenis_aplikasi"`
	Tujuan           string  `json:"tujuan"`
	StatusCustomer   string  `json:"status_customer"`
	AssignedSales    string  `json:"assigned_sales"`
	IsLocked         bool    `json:"is_locked"`
	UrlImg           string  `json:"url_img"`
	NameImg          string  `json:"name_img"`
}

func isSecurityUser(c *gin.Context) bool {
	if nmJabatan, ok := c.Get("nm_jabatan"); ok {
		jLower := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", nmJabatan)))
		return strings.Contains(jLower, "security") || strings.Contains(jLower, "satpam")
	}
	return false
}

func normalizeSecurityStatusCustomer(tujuan, statusCustomer string) string {
	tLower := strings.ToLower(strings.TrimSpace(tujuan))
	if strings.Contains(tLower, "pelunasan") || strings.Contains(tLower, "perpanjang") {
		return "Aktif"
	}
	return strings.TrimSpace(statusCustomer)
}

// parseFollowUpDateTime parses an optional follow-up date ("YYYY-MM-DD" or RFC3339/datetime)
// and optional time ("HH:MM") into a wall-clock time.Time, returning nil when empty or invalid.
func parseFollowUpDateTime(dateStr, timeStr string) *time.Time {
	d := strings.TrimSpace(dateStr)
	if d == "" {
		return nil
	}
	tStr := strings.TrimSpace(timeStr)

	if len(d) == 10 {
		if tStr != "" {
			if parsed, err := time.Parse("2006-01-02 15:04", d+" "+tStr); err == nil {
				return &parsed
			}
		}
		if parsed, err := time.Parse("2006-01-02", d); err == nil {
			parsed = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 9, 0, 0, 0, time.UTC)
			return &parsed
		}
	}

	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04"} {
		if parsed, err := time.Parse(layout, d); err == nil {
			wall := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC)
			return &wall
		}
	}
	return nil
}

// InputRencanaHandler handles POST /api/rencana/input
func InputRencanaHandler(c *gin.Context) {
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada tidak terhubung"})
		return
	}

	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req InputRencanaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("InputRencanaHandler invalid payload: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
		return
	}

	// Default values
	if req.Cust == "" {
		if req.CustLama > 0 {
			req.Cust = "Lama"
		} else {
			req.Cust = "Baru"
		}
	}

	hslAktiv := req.HslAktiv
	if hslAktiv <= 0 {
		hslAktiv = 1
	}

	var idCustomer int
	var ro string = "0"
	var targetIDRencana int = req.IDRencana

	tx := config.DBSelada.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if req.Cust == "Lama" {
		if targetIDRencana > 0 {
			var existingRencana models.Rencana
			if err := tx.Table("inquiry.tb_rencana").Where("id_rencana = ?", targetIDRencana).First(&existingRencana).Error; err == nil {
				if existingRencana.IsLocked && isSecurityUser(c) {
					tx.Rollback()
					c.JSON(http.StatusForbidden, gin.H{"error": "Data Leads ini sudah dikunci dan diserahkan ke Sales, tidak dapat diubah lagi."})
					return
				}
				idCustomer = existingRencana.IDCustomer
			}
		}

		if idCustomer == 0 && req.CustLama > 0 {
			// Check if req.CustLama is an id_customer in master.tb_customer
			var cust models.Customer
			if err := tx.Table("master.tb_customer").Where("id_customer = ?", req.CustLama).First(&cust).Error; err == nil && cust.IDCustomer > 0 {
				idCustomer = cust.IDCustomer
			} else {
				// Fallback: check if req.CustLama is an id_rencana
				var renc models.Rencana
				if err := tx.Table("inquiry.tb_rencana").Where("id_rencana = ?", req.CustLama).First(&renc).Error; err == nil && renc.IDCustomer > 0 {
					idCustomer = renc.IDCustomer
					if targetIDRencana == 0 {
						targetIDRencana = renc.IDRencana
					}
				}
			}
		}

		if targetIDRencana == 0 && idCustomer > 0 {
			var activePlanCount int64
			err := tx.Table("inquiry.tb_rencana r").
				Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) AS max_id FROM inquiry.tb_rencana_det WHERE COALESCE(status, 1) <> 0 GROUP BY id_rencana) latest ON latest.id_rencana = r.id_rencana").
				Joins("JOIN inquiry.tb_rencana_det rd ON rd.id_rencana_det = latest.max_id").
				Where("r.id_customer = ? AND COALESCE(rd.status, 1) <> 0 AND rd.id_hslaktiv NOT IN (6, 7)", idCustomer).
				Count(&activePlanCount).Error
			if err == nil && activePlanCount >= 2 {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": "Batas maksimal rencana / leads per customer hanya boleh 2. Customer ini sudah memiliki 2 rencana aktif."})
				return
			}
		}
	} else {
		if strings.TrimSpace(req.Nama) == "" {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nama customer baru wajib diisi dan tidak boleh kosong."})
			return
		}

		// Clean phone number: keep only digits
		telp := regexp.MustCompile(`\D`).ReplaceAllString(req.Hp, "")
		if len(telp) >= 2 && telp[0:2] == "62" {
			telp = "0" + telp[2:]
		}

		if telp == "" {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor HP customer baru wajib diisi dan tidak boleh kosong."})
			return
		}

		var dupCount int64
		err := tx.Model(&models.Customer{}).Where("hp = ? AND id_login = ?", telp, userId).Count(&dupCount).Error
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengecek duplikasi HP"})
			return
		}
		if dupCount > 0 {
			var dupCust models.Customer
			tx.Where("hp = ? AND id_login = ?", telp, userId).First(&dupCust)
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor HP sudah terdaftar di data Customer Lama (Atas nama: " + dupCust.Nama + "). Silakan pilih menu Pelanggan Lama."})
			return
		}

		kotaCode := strings.TrimSpace(req.KdKota)
		if kotaCode == "" {
			kotaCode = strings.TrimSpace(req.Kota)
		}
		if kotaCode != "" && !regexp.MustCompile(`^\d+$`).MatchString(kotaCode) && config.DBPostgres != nil {
			var cityID int
			err := config.DBPostgres.Table("master.city").
				Select("city_id").
				Where("UPPER(city_name) LIKE ?", "%"+strings.ToUpper(kotaCode)+"%").
				Limit(1).
				Scan(&cityID).Error
			if err == nil && cityID > 0 {
				kotaCode = strconv.Itoa(cityID)
			}
		}

		soaValue := normalizeMasterScalar(req.SOA)
		if soaValue == "" {
			soaValue = normalizeMasterScalar(req.SumberCust)
		}
		aktifitasValue := normalizeMasterScalar(req.Aktifitas)
		jenisValue := normalizeMasterScalar(req.JenisAplikasi)
		tujuanValue := strings.TrimSpace(req.Tujuan)
		statusCustValue := normalizeSecurityStatusCustomer(tujuanValue, req.StatusCustomer)

		newCust := models.Customer{
			Nama:           strings.TrimSpace(req.Nama),
			Hp:             telp,
			Alamat:         strings.TrimSpace(req.Alamat),
			Rt:             strings.TrimSpace(req.Rt),
			Rw:             strings.TrimSpace(req.Rw),
			Kelurahan:      strings.TrimSpace(req.Kelurahan),
			Kecamatan:      strings.TrimSpace(req.Kecamatan),
			Kota:           kotaCode,
			IDLogin:        userId.(string),
			Aktivitas:      aktifitasValue,
			Jenis:          jenisValue,
			Tujuan:         tujuanValue,
			StatusCustomer: statusCustValue,
		}
		_ = soaValue
		if err := tx.Create(&newCust).Error; err != nil {
			log.Printf("Gagal membuat customer baru: %v", err)
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat customer baru"})
			return
		}
		idCustomer = newCust.IDCustomer
	}

	// When an inquiry is already at Hot Prospect (id_hslaktiv == 3) and not transitioning to SBG (7),
	// lock all fields except customer name so sales can align the name with SBG without altering other data.
	if targetIDRencana > 0 && hslAktiv != 7 {
		var currentDet models.RencanaDet
		if err := tx.Table("inquiry.tb_rencana_det").
			Where("id_rencana = ? AND COALESCE(status, 1) <> 0", targetIDRencana).
			Order("id_rencana_det DESC").
			First(&currentDet).Error; err == nil && currentDet.IDHslaktiv == 3 {
			if cleanNama := strings.TrimSpace(req.Nama); cleanNama != "" && idCustomer > 0 {
				if err := tx.Model(&models.Customer{}).Where("id_customer = ?", idCustomer).Update("nama", cleanNama).Error; err != nil {
					log.Printf("Gagal memperbarui nama customer %d: %v", idCustomer, err)
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui nama customer"})
					return
				}
			}
			if err := tx.Commit().Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi"})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message":      "Nama customer berhasil diperbarui",
				"id_rencana":   targetIDRencana,
				"id_customer":  idCustomer,
				"ro_status":    ro,
				"final_status": currentDet.IDHslaktiv,
				"skipped_det":  true,
			})
			return
		}
	}

	cleanAlamat := strings.TrimSpace(req.Alamat)
	if idCustomer > 0 {
		kotaCode := strings.TrimSpace(req.KdKota)
		if kotaCode == "" {
			kotaCode = strings.TrimSpace(req.Kota)
		}
		if kotaCode != "" && !regexp.MustCompile(`^\d+$`).MatchString(kotaCode) && config.DBPostgres != nil {
			var cityID int
			err := config.DBPostgres.Table("master.city").
				Select("city_id").
				Where("UPPER(city_name) LIKE ?", "%"+strings.ToUpper(kotaCode)+"%").
				Limit(1).
				Scan(&cityID).Error
			if err == nil && cityID > 0 {
				kotaCode = strconv.Itoa(cityID)
			}
		}

		updateMap := make(map[string]interface{})
		if cleanNama := strings.TrimSpace(req.Nama); cleanNama != "" {
			updateMap["nama"] = cleanNama
		}
		if cleanAlamat != "" {
			updateMap["alamat"] = cleanAlamat
		}
		if req.Rt != "" {
			updateMap["rt"] = strings.TrimSpace(req.Rt)
		}
		if req.Rw != "" {
			updateMap["rw"] = strings.TrimSpace(req.Rw)
		}
		if req.Kelurahan != "" {
			updateMap["kelurahan"] = strings.TrimSpace(req.Kelurahan)
		}
		if req.Kecamatan != "" {
			updateMap["kecamatan"] = strings.TrimSpace(req.Kecamatan)
		}
		if kotaCode != "" {
			updateMap["kota"] = kotaCode
		}
		aktifitasValue := normalizeMasterScalar(req.Aktifitas)
		jenisValue := normalizeMasterScalar(req.JenisAplikasi)
		if aktifitasValue != "" {
			updateMap["aktivitas"] = aktifitasValue
		}
		if jenisValue != "" {
			updateMap["jenis"] = jenisValue
		}
		tujuanValue := strings.TrimSpace(req.Tujuan)
		statusCustValue := normalizeSecurityStatusCustomer(tujuanValue, req.StatusCustomer)
		if tujuanValue != "" {
			updateMap["tujuan"] = tujuanValue
		}
		if statusCustValue != "" {
			updateMap["status_customer"] = statusCustValue
		}
		if len(updateMap) > 0 {
			if err := tx.Model(&models.Customer{}).Where("id_customer = ?", idCustomer).Updates(updateMap).Error; err != nil {
				log.Printf("Gagal memperbarui data customer %d: %v", idCustomer, err)
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data customer"})
				return
			}
		}
	}

	if req.Cust == "Lama" && hslAktiv == 1 && idCustomer > 0 && !isSecurityUser(c) {
		var hpCount int64
		err := tx.Table("inquiry.tb_rencana r").
			Joins("JOIN inquiry.tb_rencana_det rd ON r.id_rencana = rd.id_rencana").
			Where("r.id_customer = ? AND rd.id_hslaktiv = 3", idCustomer).
			Count(&hpCount).Error

		if err == nil && hpCount > 0 {
			hslAktiv = 2
		}
	}

	soaValue := normalizeMasterScalar(req.SOA)
	if soaValue == "" {
		soaValue = normalizeMasterScalar(req.SumberCust)
	}
	aktifitasValue := normalizeMasterScalar(req.Aktifitas)
	jenisValue := normalizeMasterScalar(req.JenisAplikasi)
	tujuanValue := strings.TrimSpace(req.Tujuan)
	statusCustValue := normalizeSecurityStatusCustomer(tujuanValue, req.StatusCustomer)
	assignedSalesValue := strings.TrimSpace(req.AssignedSales)

	if targetIDRencana == 0 {
		newRencana := models.Rencana{
			IDCustomer:     idCustomer,
			IDSumbercust:   soaValue,
			IDAktivitas:    aktifitasValue,
			IDJenis:        jenisValue,
			Tujuan:         tujuanValue,
			StatusCustomer: statusCustValue,
			AssignedSales:  assignedSalesValue,
			IsLocked:       req.IsLocked,
			IDLogin:        userId.(string),
		}
		if err := tx.Create(&newRencana).Error; err != nil {
			log.Printf("Gagal membuat rencana: %v", err)
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat rencana"})
			return
		}
		targetIDRencana = newRencana.IDRencana
	} else {
		rencanaUpdates := map[string]interface{}{}
		if soaValue != "" {
			rencanaUpdates["id_sumbercust"] = soaValue
		}
		if aktifitasValue != "" {
			rencanaUpdates["id_aktivitas"] = aktifitasValue
		}
		if jenisValue != "" {
			rencanaUpdates["id_jenis"] = jenisValue
		}
		if tujuanValue != "" {
			rencanaUpdates["tujuan"] = tujuanValue
		}
		if statusCustValue != "" {
			rencanaUpdates["status_customer"] = statusCustValue
		}
		if assignedSalesValue != "" {
			rencanaUpdates["assigned_sales"] = assignedSalesValue
		}
		if req.IsLocked {
			rencanaUpdates["is_locked"] = true
		}
		if len(rencanaUpdates) > 0 {
			_ = tx.Model(&models.Rencana{}).Where("id_rencana = ?", targetIDRencana).Updates(rencanaUpdates).Error
		}
	}

	// Item descriptions are stored separately from activity notes and SOA.
	barangDescription := ""
	if req.KeteranganBarang != nil {
		barangDescription = strings.TrimSpace(*req.KeteranganBarang)
	} else if targetIDRencana > 0 {
		var prevKet string
		err := tx.Table("inquiry.tb_rencana_det").
			Select("ket_rencana").
			Where("id_rencana = ?", targetIDRencana).
			Order("id_rencana_det DESC").
			Limit(1).
			Scan(&prevKet).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Gagal membaca keterangan barang: %v", err)
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca keterangan barang"})
			return
		}
		barangDescription = prevKet
	}

	var latestDet models.RencanaDet
	hasLatestDet := false
	if targetIDRencana > 0 {
		err := tx.Table("inquiry.tb_rencana_det").
			Where("id_rencana = ?", targetIDRencana).
			Order("id_rencana_det DESC").
			First(&latestDet).Error
		if err == nil {
			hasLatestDet = true
		}
	}

	trimmedKet := strings.TrimSpace(req.Ket)
	followUpRaw := strings.TrimSpace(req.TglFollowUp)
	if followUpRaw == "" {
		followUpRaw = strings.TrimSpace(req.TglRencana)
	}
	tglFollowUp := parseFollowUpDateTime(followUpRaw, req.JamRencana)

	sameFollowUp := tglFollowUp == nil || (hasLatestDet && latestDet.TglFollowUp != nil && tglFollowUp.Equal(*latestDet.TglFollowUp))

	hasNewImageUpload := strings.HasPrefix(strings.TrimSpace(req.UrlImg), "data:image/")

	// Skip inserting a duplicate tb_rencana_det row when status and all activity fields are unchanged.
	isUnchangedActivity := hasLatestDet &&
		latestDet.IDHslaktiv == hslAktiv &&
		(trimmedKet == "" || trimmedKet == latestDet.KetAktivitas) &&
		(barangDescription == "" || barangDescription == latestDet.KetRencana) &&
		!hasNewImageUpload &&
		strings.TrimSpace(req.NoSbg) == "" &&
		sameFollowUp

	if isUnchangedActivity {
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message":      "Data rencana berhasil diperbarui",
			"id_rencana":   targetIDRencana,
			"id_customer":  idCustomer,
			"ro_status":    ro,
			"final_status": hslAktiv,
			"skipped_det":  true,
		})
		return
	}

	// Keep ket_aktivitas strictly as what the user entered (allow empty)
	activityNote := trimmedKet

	if req.Cust == "Lama" {
		ro = "1"
	}

	if req.Cust == "Lama" {
		ro = "1"
	}

	newRencanaDet := models.RencanaDet{
		IDRencana:    targetIDRencana,
		TglRencana:   nowWIBWallClock(),
		TglFollowUp:  tglFollowUp,
		IDHslaktiv:   hslAktiv,
		Status:       1,
		KetRencana:   barangDescription,
		KetAktivitas: activityNote,
		RO:           ro,
		NoDO:         strings.TrimSpace(req.NoSbg),
	}

	if err := tx.Create(&newRencanaDet).Error; err != nil {
		log.Printf("Gagal membuat rencana detil: %v", err)
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat rencana detil"})
		return
	}

	if hasNewImageUpload {
		savedURL, savedName := uploadInquiryBase64ToS3(c.Request.Context(), req.UrlImg, req.NameImg, newRencanaDet.IDRencanaDet)
		imgRecord := map[string]interface{}{
			"detren_img": newRencanaDet.IDRencanaDet,
			"name_img":   savedName,
			"url_img":    savedURL,
		}
		_ = tx.SavePoint("sp_img").Error
		if err := tx.Table("inquiry.tb_img").Create(&imgRecord).Error; err != nil {
			_ = tx.RollbackTo("sp_img").Error
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Rencana berhasil disimpan",
		"id_rencana":     targetIDRencana,
		"id_customer":    idCustomer,
		"ro_status":      ro,
		"final_status":   hslAktiv,
		"is_locked":      req.IsLocked,
		"assigned_sales": assignedSalesValue,
	})
}

// DeleteRencanaHandler handles DELETE /api/rencana/:id
func DeleteRencanaHandler(c *gin.Context) {
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada tidak terhubung"})
		return
	}

	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	var renc models.Rencana
	deleteQuery := config.DBSelada.Where("id_rencana = ?", id)
	if !isITSpv(c) {
		deleteQuery = deleteQuery.Where("LOWER(id_login) = LOWER(?)", userId)
	}
	err = deleteQuery.First(&renc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Rencana tidak ditemukan atau Anda tidak berwenang"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}
	if renc.IsLocked && isSecurityUser(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Data Leads yang sudah dikunci tidak dapat dihapus."})
		return
	}

	tx := config.DBSelada.Begin()
	if err := tx.Model(&models.RencanaDet{}).Where("id_rencana = ?", id).Update("status", 0).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus rencana detil"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses penghapusan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Rencana berhasil dihapus"})
}

func resolveSalesNumericIDs(userStr string) []int {
	var validIDs []int
	if config.DBPostgres == nil || userStr == "" {
		return validIDs
	}

	if numID, err := strconv.Atoi(userStr); err == nil && numID > 0 {
		validIDs = append(validIDs, numID)
	}

	type EmpResult struct {
		EmployeeID int `gorm:"column:employee_id"`
	}
	var empResults []EmpResult

	query := config.DBPostgres.Table("master.employee e").
		Select("e.employee_id").
		Joins("LEFT JOIN auth.users u ON u.employee_id = e.employee_id")

	if numID, err := strconv.Atoi(userStr); err == nil && numID > 0 {
		query = query.Where("e.employee_id = ?", numID)
	} else {
		query = query.Where("LOWER(e.employee_code) = LOWER(?) OR LOWER(u.username) = LOWER(?)", userStr, userStr)
	}

	_ = query.Scan(&empResults).Error

	for _, r := range empResults {
		if r.EmployeeID > 0 {
			validIDs = append(validIDs, r.EmployeeID)
		}
	}

	if len(validIDs) == 0 {
		var uRow struct {
			EmployeeID int `gorm:"column:employee_id"`
		}
		err := config.DBPostgres.Table("auth.users").
			Select("employee_id").
			Where("LOWER(username) = LOWER(?)", userStr).
			First(&uRow).Error
		if err == nil && uRow.EmployeeID > 0 {
			validIDs = append(validIDs, uRow.EmployeeID)
		}
	}

	seen := make(map[int]bool)
	var result []int
	for _, id := range validIDs {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func getLeaderboardPosition(validIDs []int, tgl1Str, tgl2Str string) gin.H {
	defaultRes := gin.H{
		"rank":               1,
		"total_participants": 1,
		"total_omzet":        0.0,
		"total_emas":         0.0,
		"total_non_emas":     0.0,
		"gap_to_next":        0.0,
		"top_performers":     []gin.H{},
	}

	if config.DBPostgres == nil {
		return defaultRes
	}

	type LeaderboardRow struct {
		SalesEmployeeID int     `gorm:"column:sales_employee_id"`
		TotalEmas       float64 `gorm:"column:total_emas"`
		TotalNonEmas    float64 `gorm:"column:total_non_emas"`
		TotalOmzet      float64 `gorm:"column:total_omzet"`
	}

	var rows []LeaderboardRow
	err := config.DBPostgres.Table("gadai.transactions t").
		Select(`
			t.sales_employee_id,
			SUM(CASE WHEN o.product_id = 1 THEN t.requested_loan ELSE 0 END) AS total_emas,
			SUM(CASE WHEN o.product_id IN (2, 3) THEN t.requested_loan ELSE 0 END) AS total_non_emas,
			SUM(t.requested_loan) AS total_omzet
		`).
		Joins("LEFT JOIN product.product_offerings o ON t.offering_id = o.offering_id").
		Where("t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ? AND t.sales_employee_id IS NOT NULL AND t.sales_employee_id > 0", tgl1Str, tgl2Str).
		Group("t.sales_employee_id").
		Order("total_omzet DESC").
		Scan(&rows).Error

	if err != nil || len(rows) == 0 {
		return defaultRes
	}

	// Resolve employee names & usernames map safely from auth.users (PostgreSQL) and tbl_user (MySQL POS)
	empNameMap := make(map[int]string)
	empUsernameMap := make(map[int]string)
	if config.DBPostgres != nil {
		type PgUser struct {
			EmployeeID int    `gorm:"column:employee_id"`
			Username   string `gorm:"column:username"`
		}
		var pgUsers []PgUser
		_ = config.DBPostgres.Table("auth.users").
			Select("employee_id, username").
			Where("employee_id IS NOT NULL").
			Scan(&pgUsers).Error

		posNameMap := make(map[string]string)
		if config.DBMysqlPos != nil {
			type PosUser struct {
				Username string `gorm:"column:username"`
				Nama     string `gorm:"column:nama"`
			}
			var posUsers []PosUser
			_ = config.DBMysqlPos.Table("tbl_user").
				Select("username, nama").
				Scan(&posUsers).Error
			for _, pu := range posUsers {
				posNameMap[strings.ToLower(strings.TrimSpace(pu.Username))] = pu.Nama
			}
		}

		for _, e := range pgUsers {
			if e.EmployeeID > 0 {
				uLower := strings.ToLower(strings.TrimSpace(e.Username))
				if uLower != "" {
					empUsernameMap[e.EmployeeID] = uLower
				}
				if nama, ok := posNameMap[uLower]; ok && nama != "" {
					empNameMap[e.EmployeeID] = nama
				} else if e.Username != "" {
					empNameMap[e.EmployeeID] = e.Username
				}
			}
		}

		// Fallback to master.employee.full_name for employee_id not mapped via auth.users
		type EmpNameRow struct {
			EmployeeID int    `gorm:"column:employee_id"`
			FullName   string `gorm:"column:full_name"`
		}
		var empRows []EmpNameRow
		_ = config.DBPostgres.Table("master.employee").
			Select("employee_id, full_name").
			Where("employee_id > 0 AND COALESCE(full_name, '') <> ''").
			Scan(&empRows).Error
		for _, er := range empRows {
			if empNameMap[er.EmployeeID] == "" {
				empNameMap[er.EmployeeID] = er.FullName
			}
		}
	}

	// Lookup uploaded user avatars from Selada PostgreSQL (master.tb_user_profile)
	avatarByUsername := make(map[string]string)
	avatarByEmpID := make(map[int]string)
	if config.DBSelada != nil {
		type ProfileAvatarRow struct {
			Username   string `gorm:"column:username"`
			EmployeeID *int   `gorm:"column:employee_id"`
			AvatarURL  string `gorm:"column:avatar_url"`
		}
		var profileRows []ProfileAvatarRow
		_ = config.DBSelada.Table("master.tb_user_profile").
			Select("username, employee_id, avatar_url").
			Where("avatar_url <> ''").
			Scan(&profileRows).Error
		for _, pr := range profileRows {
			uLower := strings.ToLower(strings.TrimSpace(pr.Username))
			if uLower != "" && pr.AvatarURL != "" {
				avatarByUsername[uLower] = pr.AvatarURL
			}
			if pr.EmployeeID != nil && *pr.EmployeeID > 0 && pr.AvatarURL != "" {
				avatarByEmpID[*pr.EmployeeID] = pr.AvatarURL
			}
		}
	}

	var topPerformers []gin.H
	for idx, r := range rows {
		name := empNameMap[r.SalesEmployeeID]
		if name == "" {
			name = fmt.Sprintf("Sales #%d", r.SalesEmployeeID)
		}
		username := empUsernameMap[r.SalesEmployeeID]
		avatarURL := avatarByEmpID[r.SalesEmployeeID]
		if avatarURL == "" && username != "" {
			avatarURL = avatarByUsername[username]
		}
		pts := (r.TotalEmas / 15000000.0) + (r.TotalNonEmas / 2000000.0)
		topPerformers = append(topPerformers, gin.H{
			"rank":           idx + 1,
			"employee_id":    r.SalesEmployeeID,
			"username":       username,
			"name":           name,
			"avatar_url":     avatarURL,
			"total_omzet":    r.TotalOmzet,
			"total_emas":     r.TotalEmas,
			"total_non_emas": r.TotalNonEmas,
			"points":         math.Round(pts*10) / 10,
		})
	}

	targetMap := make(map[int]bool)
	for _, id := range validIDs {
		targetMap[id] = true
	}

	rank := 0
	var userStats *LeaderboardRow
	var nextRankStats *LeaderboardRow
	totalParticipants := len(rows)

	for index, r := range rows {
		if targetMap[r.SalesEmployeeID] {
			rank = index + 1
			userStats = &rows[index]
			if index > 0 {
				nextRankStats = &rows[index-1]
			}
			break
		}
	}

	if rank == 0 {
		totalParticipants += 1
		rank = totalParticipants
		userStats = &LeaderboardRow{
			SalesEmployeeID: 0,
			TotalEmas:       0,
			TotalNonEmas:    0,
			TotalOmzet:      0,
		}
		if len(rows) > 0 {
			nextRankStats = &rows[len(rows)-1]
		}
	}

	gapToNext := 0.0
	if nextRankStats != nil {
		gapToNext = math.Max(0, nextRankStats.TotalOmzet-userStats.TotalOmzet)
	}

	return gin.H{
		"rank":               rank,
		"total_participants": math.Max(1, float64(totalParticipants)),
		"total_omzet":        userStats.TotalOmzet,
		"total_emas":         userStats.TotalEmas,
		"total_non_emas":     userStats.TotalNonEmas,
		"gap_to_next":        gapToNext,
		"top_performers":     topPerformers,
	}
}

func getDailyPacingBooking(userStr string, validIDs []int, tgl1Str, tgl2Str string, daysInMonth int) gin.H {
	pacingSopiga := make(map[string]float64, daysInMonth)
	pacingSelada := make(map[string]float64, daysInMonth)
	for i := 1; i <= daysInMonth; i++ {
		dayKey := strconv.Itoa(i)
		pacingSopiga[dayKey] = 0
		pacingSelada[dayKey] = 0
	}

	if config.DBPostgres != nil && len(validIDs) > 0 {
		type PacingRow struct {
			TglHari      int     `gorm:"column:tgl_hari"`
			TotalBooking float64 `gorm:"column:total_booking"`
		}
		var rows []PacingRow
		err := config.DBPostgres.Table("gadai.transactions t").
			Select("EXTRACT(DAY FROM COALESCE(t.submission_date, t.created_at)) AS tgl_hari, SUM(t.requested_loan) AS total_booking").
			Where("t.sales_employee_id IN ? AND t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ?", validIDs, tgl1Str, tgl2Str).
			Group("EXTRACT(DAY FROM COALESCE(t.submission_date, t.created_at))").
			Scan(&rows).Error
		if err == nil {
			for _, r := range rows {
				if r.TglHari >= 1 && r.TglHari <= daysInMonth {
					pacingSopiga[strconv.Itoa(r.TglHari)] = r.TotalBooking
				}
			}
		}
	}

	fillSeladaPacing(pacingSelada, userStr, tgl1Str, tgl2Str, daysInMonth)

	return gin.H{
		"selada":    pacingSelada,
		"sopigapro": pacingSopiga,
		"sopiga":    pacingSopiga,
	}
}

func fillSeladaPacing(pacingSelada map[string]float64, userStr, tgl1Str, tgl2Str string, daysInMonth int) {
	if config.DBSelada == nil || userStr == "" {
		return
	}

	// 1. Primary source for Selada chart: insentive.log_daily_incentive
	type logDailyRow struct {
		Day        int     `gorm:"column:tgl_hari"`
		TotalOmzet float64 `gorm:"column:total_omzet"`
	}
	var logRows []logDailyRow
	_ = config.DBSelada.Table("insentive.log_daily_incentive").
		Select("EXTRACT(DAY FROM COALESCE(tglselada, tglsopigapro, created_at))::int AS tgl_hari, SUM(COALESCE(nominal_pinjaman, 0)) AS total_omzet").
		Where("(LOWER(COALESCE(user_login, '')) = LOWER(?) OR LOWER(COALESCE(sales_id, '')) = LOWER(?))", userStr, userStr).
		Where("COALESCE(is_bonus, 0) = 0").
		Where("COALESCE(tglselada, tglsopigapro, created_at) BETWEEN ? AND ?", tgl1Str, tgl2Str).
		Group("EXTRACT(DAY FROM COALESCE(tglselada, tglsopigapro, created_at))::int").
		Scan(&logRows).Error

	hasLogDay := make(map[int]bool, len(logRows))
	for _, lr := range logRows {
		if lr.Day >= 1 && lr.Day <= daysInMonth && lr.TotalOmzet > 0 {
			pacingSelada[strconv.Itoa(lr.Day)] = lr.TotalOmzet
			hasLogDay[lr.Day] = true
		}
	}

	// 2. Real-time fallback for days not yet in log_daily_incentive: tb_rencana_det (no_do)
	if config.DBPostgres == nil {
		return
	}

	type seladaBookingRow struct {
		Day  int    `gorm:"column:tgl_hari"`
		NoDO string `gorm:"column:no_do"`
	}
	var seladaRows []seladaBookingRow
	err := config.DBSelada.Table("inquiry.tb_rencana_det rd").
		Select("EXTRACT(DAY FROM rd.tgl_rencana)::int AS tgl_hari, TRIM(rd.no_do) AS no_do").
		Joins("JOIN inquiry.tb_rencana r ON rd.id_rencana = r.id_rencana").
		Where("(LOWER(r.id_login) = LOWER(?) OR LOWER(r.assigned_sales) = LOWER(?)) AND rd.id_hslaktiv = 7 AND COALESCE(TRIM(rd.no_do), '') <> '' AND COALESCE(rd.status, 1) <> 0 AND rd.tgl_rencana BETWEEN ? AND ?", userStr, userStr, tgl1Str, tgl2Str).
		Scan(&seladaRows).Error
	if err != nil || len(seladaRows) == 0 {
		return
	}

	docNos := uniqueDocNos(seladaRows, func(r seladaBookingRow) string { return r.NoDO })
	loanByDoc := fetchLoansByDocNo(docNos)

	for _, sr := range seladaRows {
		if sr.Day >= 1 && sr.Day <= daysInMonth && !hasLogDay[sr.Day] {
			pacingSelada[strconv.Itoa(sr.Day)] += loanByDoc[sr.NoDO]
		}
	}
}

func uniqueDocNos[T any](rows []T, getDoc func(T) string) []string {
	seen := make(map[string]struct{}, len(rows))
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		doc := getDoc(r)
		if doc == "" {
			continue
		}
		if _, ok := seen[doc]; !ok {
			seen[doc] = struct{}{}
			out = append(out, doc)
		}
	}
	return out
}

func fetchLoansByDocNo(docNos []string) map[string]float64 {
	loanByDoc := make(map[string]float64, len(docNos))
	if config.DBPostgres == nil || len(docNos) == 0 {
		return loanByDoc
	}

	type docLoan struct {
		DocNo         string  `gorm:"column:doc_no"`
		RequestedLoan float64 `gorm:"column:requested_loan"`
	}
	var loans []docLoan
	_ = config.DBPostgres.Table("gadai.transactions t").
		Select("t.doc_no, COALESCE(t.requested_loan, 0) AS requested_loan").
		Where("t.doc_no IN ? AND COALESCE(t.application_status, 'NEW') NOT IN ('CANCELLED', 'REJECTED') AND COALESCE(t.loan_status, 'ACTIVE') NOT IN ('CANCELLED', 'REJECTED')", docNos).
		Scan(&loans).Error

	for _, l := range loans {
		loanByDoc[l.DocNo] = l.RequestedLoan
	}
	return loanByDoc
}

type SalesInfo struct {
	Username   string  `json:"username" gorm:"column:username"`
	Nama       string  `json:"nama" gorm:"column:nama"`
	IDJabatan  int     `json:"id_jabatan" gorm:"column:id_jabatan"`
	NmJabatan  string  `json:"nm_jabatan" gorm:"column:nm_jabatan"`
	FkUser     string  `json:"fkuser" gorm:"column:username"`
	TotalOmzet float64 `json:"total_omzet"`
}

func fetchSalesMonthlyOmzetMap() map[string]float64 {
	userOmzetMap := make(map[string]float64)
	if config.DBPostgres == nil {
		return userOmzetMap
	}

	now := time.Now()
	tgl1 := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	tgl2 := time.Date(now.Year(), now.Month()+1, 0, 23, 59, 59, 0, now.Location())
	tgl1Str := tgl1.Format("2006-01-02 15:04:05")
	tgl2Str := tgl2.Format("2006-01-02 15:04:05")

	type TrxOmzetRow struct {
		SalesEmployeeID int     `gorm:"column:sales_employee_id"`
		TotalOmzet      float64 `gorm:"column:total_omzet"`
	}
	var rows []TrxOmzetRow
	err := config.DBPostgres.Table("gadai.transactions t").
		Select("t.sales_employee_id, SUM(COALESCE(t.requested_loan, 0)) AS total_omzet").
		Where("t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ? AND t.sales_employee_id IS NOT NULL", tgl1Str, tgl2Str).
		Group("t.sales_employee_id").
		Scan(&rows).Error

	if err != nil || len(rows) == 0 {
		return userOmzetMap
	}

	empToUsers := make(map[int][]string)

	type EmpMap struct {
		EmployeeID   int    `gorm:"column:employee_id"`
		Username     string `gorm:"column:username"`
		EmployeeCode string `gorm:"column:employee_code"`
	}
	var empMaps []EmpMap
	_ = config.DBPostgres.Table("master.employee e").
		Select("e.employee_id, COALESCE(u.username, '') AS username, COALESCE(e.employee_code, '') AS employee_code").
		Joins("LEFT JOIN auth.users u ON u.employee_id = e.employee_id").
		Scan(&empMaps).Error

	for _, em := range empMaps {
		if em.EmployeeID > 0 {
			if em.Username != "" {
				empToUsers[em.EmployeeID] = append(empToUsers[em.EmployeeID], strings.ToLower(strings.TrimSpace(em.Username)))
			}
			if em.EmployeeCode != "" {
				empToUsers[em.EmployeeID] = append(empToUsers[em.EmployeeID], strings.ToLower(strings.TrimSpace(em.EmployeeCode)))
			}
		}
	}

	var authUsers []struct {
		EmployeeID int    `gorm:"column:employee_id"`
		Username   string `gorm:"column:username"`
	}
	_ = config.DBPostgres.Table("auth.users").
		Select("employee_id, username").
		Where("employee_id IS NOT NULL").
		Scan(&authUsers).Error

	for _, au := range authUsers {
		if au.EmployeeID > 0 && au.Username != "" {
			empToUsers[au.EmployeeID] = append(empToUsers[au.EmployeeID], strings.ToLower(strings.TrimSpace(au.Username)))
		}
	}

	if config.DBMysqlPos != nil {
		type PosUser struct {
			Username string `gorm:"column:username"`
			Nama     string `gorm:"column:nama"`
		}
		var posUsers []PosUser
		_ = config.DBMysqlPos.Table("tbl_user").
			Select("username, nama").
			Scan(&posUsers).Error

		for _, pu := range posUsers {
			uLower := strings.ToLower(strings.TrimSpace(pu.Username))
			nLower := strings.ToLower(strings.TrimSpace(pu.Nama))
			if nLower != "" {
				for empID, users := range empToUsers {
					for _, u := range users {
						if u == uLower {
							empToUsers[empID] = append(empToUsers[empID], nLower)
						}
					}
				}
			}
		}
	}

	for _, r := range rows {
		if r.SalesEmployeeID <= 0 || r.TotalOmzet <= 0 {
			continue
		}
		idents := empToUsers[r.SalesEmployeeID]
		seen := make(map[string]bool)
		for _, ident := range idents {
			if ident != "" && !seen[ident] {
				seen[ident] = true
				userOmzetMap[ident] += r.TotalOmzet
			}
		}
	}

	return userOmzetMap
}

func fetchActiveSalesList() []SalesInfo {
	var salesList []SalesInfo
	if config.DBMysqlPos == nil {
		return salesList
	}

	// 1. Fetch active usernames in Sopiga Pro (PostgreSQL master.employee joined with auth.users)
	activeSopigaUserMap := make(map[string]bool)
	if config.DBPostgres != nil {
		type PgUser struct {
			Username string `gorm:"column:username"`
		}
		var pgUsers []PgUser
		_ = config.DBPostgres.Table("auth.users u").
			Select("u.username").
			Joins("JOIN master.employee e ON e.employee_id = u.employee_id").
			Where("COALESCE(e.is_active, true) = ?", true).
			Scan(&pgUsers).Error

		for _, p := range pgUsers {
			if p.Username != "" {
				activeSopigaUserMap[strings.ToLower(strings.TrimSpace(p.Username))] = true
			}
		}
	}

	// 2. Fetch omzet map for the current month
	omzetMap := fetchSalesMonthlyOmzetMap()

	// 3. Fetch sales users in POS (sam_pos.tbl_user) strictly for trainee (6), junior (17), senior (29)
	var posRows []SalesInfo
	if config.DBMysqlPos != nil {
		query := config.DBMysqlPos.Table("tbl_user u").
			Select("u.username, u.nama, u.id_jabatan, COALESCE(j.nm_jabatan, 'Sales') AS nm_jabatan").
			Joins("LEFT JOIN mst_jabatan j ON j.id_jabatan = u.id_jabatan").
			Where("u.id_jabatan IN (6, 17, 29) AND u.void = 1")

		_ = query.Scan(&posRows).Error
	}

	seenUsers := make(map[string]bool)
	for _, r := range posRows {
		uLower := strings.ToLower(strings.TrimSpace(r.Username))
		nLower := strings.ToLower(strings.TrimSpace(r.Nama))
		if uLower == "" || seenUsers[uLower] {
			continue
		}
		seenUsers[uLower] = true

		r.FkUser = r.Username

		// Attach omzet
		if val, exists := omzetMap[uLower]; exists {
			r.TotalOmzet = val
		} else if val, exists := omzetMap[nLower]; exists {
			r.TotalOmzet = val
		}

		salesList = append(salesList, r)
	}

	// 4. Sort sales list strictly by highest omzet first (descending), then alphabetically by nama
	sort.SliceStable(salesList, func(i, j int) bool {
		if salesList[i].TotalOmzet != salesList[j].TotalOmzet {
			return salesList[i].TotalOmzet > salesList[j].TotalOmzet
		}
		return strings.ToLower(salesList[i].Nama) < strings.ToLower(salesList[j].Nama)
	})

	return salesList
}

// DashboardMetricsHandler returns real-time metrics matching legacy C_sistem and IncentiveCalculator
func resolveUserJabatan(username string) (int, string) {
	username = strings.TrimSpace(username)
	if username == "" {
		return 0, ""
	}
	if config.DBMysqlPos == nil {
		config.ConnectMySQLPos()
	}
	if config.DBMysqlPos != nil {
		var posRow struct {
			IDJabatan int    `gorm:"column:id_jabatan"`
			NmJabatan string `gorm:"column:nm_jabatan"`
		}
		err := config.DBMysqlPos.Table("tbl_user u").
			Select("u.id_jabatan, COALESCE(j.nm_jabatan, '') AS nm_jabatan").
			Joins("LEFT JOIN mst_jabatan j ON j.id_jabatan = u.id_jabatan").
			Where("LOWER(u.username) = LOWER(?)", username).
			Limit(1).
			Scan(&posRow).Error
		if err == nil && (posRow.IDJabatan > 0 || strings.TrimSpace(posRow.NmJabatan) != "") {
			return posRow.IDJabatan, strings.TrimSpace(posRow.NmJabatan)
		}
	}
	return 0, ""
}

func DashboardMetricsHandler(c *gin.Context) {
	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	loggedInUser := fmt.Sprintf("%v", userId)
	userStr := loggedInUser

	// Check review mode & sales user selection
	paramSales := c.Query("sales_user")
	isReview := false
	var salesList []gin.H

	// 1. Fetch user grade & info from POS / PostgreSQL position
	idJabatan, nmJabatan := resolveUserJabatan(loggedInUser)
	if idJabatan == 0 {
		idJabatan = c.GetInt("id_jabatan")
	}
	if nmJabatan == "" {
		nmJabatan = strings.TrimSpace(c.GetString("nm_jabatan"))
	}

	if idJabatan == 4 || idJabatan == 21 || idJabatan == 74 {
		isReview = true
	}

	if isReview {
		activeSales := fetchActiveSalesList()
		for _, s := range activeSales {
			salesList = append(salesList, gin.H{
				"username":    s.Username,
				"nama":        s.Nama,
				"id_jabatan":  s.IDJabatan,
				"nm_jabatan":  s.NmJabatan,
				"fkuser":      s.Username,
				"total_omzet": s.TotalOmzet,
			})
		}

		if paramSales != "" {
			userStr = paramSales
		} else if len(salesList) > 0 {
			userStr = salesList[0]["username"].(string)
		}
	}

	// Fetch selected target sales info from POS / PostgreSQL position
	if !strings.EqualFold(userStr, loggedInUser) {
		targetID, targetNm := resolveUserJabatan(userStr)
		if targetID > 0 {
			idJabatan = targetID
		}
		if targetNm != "" {
			nmJabatan = targetNm
		}
	}

	// Date calculations (Current Month & Last Month - matching PHP get_dashboard_date_range)
	now := time.Now()
	tgl1 := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	tgl2 := time.Date(now.Year(), now.Month()+1, 0, 23, 59, 59, 0, now.Location())
	daysInMonth := tgl2.Day()

	lastMonth := tgl1.AddDate(0, -1, 0)
	lastTgl1 := time.Date(lastMonth.Year(), lastMonth.Month(), 1, 0, 0, 0, 0, now.Location())
	lastTgl2 := time.Date(lastMonth.Year(), lastMonth.Month()+1, 0, 23, 59, 59, 0, now.Location())

	tgl1Str := tgl1.Format("2006-01-02 15:04:05")
	tgl2Str := tgl2.Format("2006-01-02 15:04:05")
	lastTgl1Str := lastTgl1.Format("2006-01-02 15:04:05")
	lastTgl2Str := lastTgl2.Format("2006-01-02 15:04:05")

	// 2. Query Inquiry Badge Counts & Sales Funnel from MySQL (tb_rencana & tb_rencana_det)
	overallLeads, overallProspect, overallHotProspect, overallSBG, overallBatal := 0, 0, 0, 0, 0
	leadsMonthly, prospectMonthly, hotprospectMonthly, sbgMonthly := 0, 0, 0, 0
	lastMonthLeads := 0

	if config.DBSelada != nil {
		// --- Overall Accumulation (All-Time History) ---
		type ActiveResult struct {
			IdHslaktiv int
			Total      int
		}
		var activeResults []ActiveResult
		_ = config.DBSelada.Table("inquiry.tb_rencana_det rd_sub").
			Select("rd_sub.id_hslaktiv, COUNT(*) as total").
			Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) as max_id FROM inquiry.tb_rencana_det WHERE COALESCE(status, 1) <> 0 GROUP BY id_rencana) latest ON rd_sub.id_rencana_det = latest.max_id").
			Joins("JOIN inquiry.tb_rencana a ON rd_sub.id_rencana = a.id_rencana").
			Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?)) AND COALESCE(rd_sub.status, 1) <> 0", userStr, userStr).
			Group("rd_sub.id_hslaktiv").
			Scan(&activeResults).Error

		cLeads, cProspect, cHotProspect, cSBG, cBatal := 0, 0, 0, 0, 0
		for _, r := range activeResults {
			switch r.IdHslaktiv {
			case 1:
				cLeads = r.Total
			case 2:
				cProspect = r.Total
			case 3:
				cHotProspect = r.Total
			case 7:
				cSBG = r.Total
			case 6:
				cBatal = r.Total
			}
		}

		// Overall Funnel (Cumulative all-time)
		overallSBG = cSBG
		overallHotProspect = cHotProspect + cSBG
		overallProspect = cProspect + cHotProspect + cSBG
		overallLeads = cLeads + cProspect + cHotProspect + cSBG
		overallBatal = cBatal

		// --- Current Month Data (Cumulative Sales Funnel for current month) ---
		type MonthlyResult struct {
			IdHslaktiv int
			Total      int
		}
		var monthlyResults []MonthlyResult
		_ = config.DBSelada.Table("inquiry.tb_rencana_det rd_sub").
			Select("rd_sub.id_hslaktiv, COUNT(DISTINCT rd_sub.id_rencana) as total").
			Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) as max_id FROM inquiry.tb_rencana_det WHERE COALESCE(status, 1) <> 0 AND tgl_rencana BETWEEN ? AND ? GROUP BY id_rencana) latest ON rd_sub.id_rencana_det = latest.max_id", tgl1Str, tgl2Str).
			Joins("JOIN inquiry.tb_rencana a ON rd_sub.id_rencana = a.id_rencana").
			Where("(LOWER(a.id_login) = LOWER(?) OR LOWER(a.assigned_sales) = LOWER(?)) AND COALESCE(rd_sub.status, 1) <> 0", userStr, userStr).
			Group("rd_sub.id_hslaktiv").
			Scan(&monthlyResults).Error

		mcLeads, mcProspect, mcHotProspect, mcSBG := 0, 0, 0, 0
		for _, r := range monthlyResults {
			switch r.IdHslaktiv {
			case 1:
				mcLeads = r.Total
			case 2:
				mcProspect = r.Total
			case 3:
				mcHotProspect = r.Total
			case 7:
				mcSBG = r.Total
			}
		}

		sbgMonthly = mcSBG
		hotprospectMonthly = mcHotProspect + mcSBG
		prospectMonthly = mcProspect + mcHotProspect + mcSBG
		leadsMonthly = mcLeads + mcProspect + mcHotProspect + mcSBG

		// Monthly leads created for last month
		var lastLeadsRes struct{ Total int }
		_ = config.DBSelada.Table("inquiry.tb_rencana_det a").
			Select("COUNT(DISTINCT a.id_rencana) as total").
			Joins("JOIN inquiry.tb_rencana b ON a.id_rencana = b.id_rencana").
			Where("(LOWER(b.id_login) = LOWER(?) OR LOWER(b.assigned_sales) = LOWER(?)) AND a.tgl_rencana BETWEEN ? AND ? AND a.id_hslaktiv = 1 AND COALESCE(a.status, 1) <> 0", userStr, userStr, lastTgl1Str, lastTgl2Str).
			Scan(&lastLeadsRes).Error
		lastMonthLeads = lastLeadsRes.Total
	}

	// 3. Resolve all numeric employee_ids from DB2 (PostgreSQL sam_live) matching M_incentive.php
	validNumericIDs := resolveSalesNumericIDs(userStr)

	// 4. Query Transactions & Omzet from PostgreSQL sam_live
	emas := 0.0
	nonemas := 0.0
	biayaAdminEmas := 0.0
	biayaAdminNonEmas := 0.0
	totalTrxCount := 0
	gramasiEmas := 0.0
	newcif := 0
	lastMonthCif := 0

	if config.DBPostgres != nil && len(validNumericIDs) > 0 {
		var txSummary struct {
			NewCIF            int     `gorm:"column:newcif"`
			Emas              float64 `gorm:"column:emas"`
			BiayaAdminEmas    float64 `gorm:"column:biaya_admin_emas"`
			NonEmas           float64 `gorm:"column:nonemas"`
			BiayaAdminNonEmas float64 `gorm:"column:biaya_admin_nonemas"`
			TotalTrx          int     `gorm:"column:total_trx"`
		}

		_ = config.DBPostgres.Table("gadai.transactions t").
			Select(`
				COUNT(CASE WHEN t.loan_status IN ('ACTIVE', 'REDEEM', 'EXTEND') AND t.application_status IN ('NEW') THEN t.doc_no END) AS newcif,
				SUM(CASE WHEN (o.product_id = 1 OR o.product_id IS NULL OR o.product_id NOT IN (2, 3)) AND t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') THEN COALESCE(t.requested_loan, 0) ELSE 0 END) AS emas,
				SUM(CASE WHEN (o.product_id = 1 OR o.product_id IS NULL OR o.product_id NOT IN (2, 3)) AND t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') THEN COALESCE(t.admin_cost_amount, 0) ELSE 0 END) AS biaya_admin_emas,
				SUM(CASE WHEN o.product_id IN (2, 3) AND t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') THEN COALESCE(t.requested_loan, 0) ELSE 0 END) AS nonemas,
				SUM(CASE WHEN o.product_id IN (2, 3) AND t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') THEN COALESCE(t.admin_cost_amount, 0) ELSE 0 END) AS biaya_admin_nonemas,
				COUNT(CASE WHEN t.application_status IN ('NEW', 'ADO', 'REO') AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') THEN t.doc_no END) AS total_trx
			`).
			Joins("LEFT JOIN product.product_offerings o ON t.offering_id = o.offering_id").
			Where("t.sales_employee_id IN ? AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ?", validNumericIDs, tgl1Str, tgl2Str).
			Scan(&txSummary).Error

		newcif = txSummary.NewCIF
		emas = txSummary.Emas
		biayaAdminEmas = txSummary.BiayaAdminEmas
		nonemas = txSummary.NonEmas
		biayaAdminNonEmas = txSummary.BiayaAdminNonEmas
		totalTrxCount = txSummary.TotalTrx

		var gramRes struct{ TotalGramasi float64 }
		_ = config.DBPostgres.Table("gadai.transactions t").
			Select("SUM(rg.net_weight) AS total_gramasi").
			Joins("LEFT JOIN product.product_offerings o ON t.offering_id = o.offering_id").
			Joins("JOIN gadai.transaction_items rg ON rg.transaction_id = t.transaction_id").
			Where("(o.product_id = 1 OR o.product_id IS NULL OR o.product_id NOT IN (2, 3)) AND t.loan_status IN ('ACTIVE', 'REDEEM', 'LUNAS', 'EXTEND') AND t.sales_employee_id IN ? AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ?", validNumericIDs, tgl1Str, tgl2Str).
			Scan(&gramRes).Error
		gramasiEmas = gramRes.TotalGramasi

		var lmCifRes struct{ TotalBaris int }
		_ = config.DBPostgres.Table("gadai.transactions t").
			Select("COUNT(t.doc_no) AS total_baris").
			Where("t.loan_status IN ('ACTIVE', 'REDEEM', 'EXTEND') AND t.application_status IN ('NEW') AND t.sales_employee_id IN ? AND COALESCE(t.submission_date, t.created_at) BETWEEN ? AND ?", validNumericIDs, lastTgl1Str, lastTgl2Str).
			Scan(&lmCifRes).Error
		lastMonthCif = lmCifRes.TotalBaris
	}

	counts := gin.H{
		"all":                 overallLeads,
		"leads":               overallLeads,
		"prospect":            overallProspect,
		"hotprospect":         overallHotProspect,
		"sbg":                 overallSBG,
		"batal":               overallBatal,
		"leads_monthly":       leadsMonthly,
		"prospect_monthly":    prospectMonthly,
		"hotprospect_monthly": hotprospectMonthly,
		"sbg_monthly":         sbgMonthly,
	}

	// 5. Incentive Engine & Target Progress Engine Calculations (100% matching POS Jabatan rates)
	totalEmasPoints := emas / 15000000.0
	totalNonEmasPoints := nonemas / 2000000.0
	poinTotal := totalEmasPoints + totalNonEmasPoints
	poinTotalFormatted := math.Round(poinTotal*10) / 10

	totalAdminAlokasi := (biayaAdminEmas + biayaAdminNonEmas) * 0.45

	rawNmJabatan := strings.TrimSpace(nmJabatan)
	if rawNmJabatan == "" {
		rawNmJabatan = "-"
	}

	nmUpper := strings.ToUpper(rawNmJabatan)
	isTrainee := false
	isSenior := false
	if strings.Contains(nmUpper, "TRAINEE") || strings.Contains(nmUpper, " TRN") || strings.HasSuffix(nmUpper, "TRN") {
		isTrainee = true
	} else if strings.Contains(nmUpper, "SENIOR") || strings.Contains(nmUpper, " SEN") || strings.HasSuffix(nmUpper, "SEN") || idJabatan == 29 {
		isSenior = true
	}

	appliedRate := 0.0
	isQualified := false
	projectedRate := 0.25

	if isTrainee { // Trainee (ID 6 / TRAINEE)
		projectedRate = 0.20
		if poinTotal >= 20.0 {
			appliedRate = 0.20
			isQualified = true
		}
	} else if isSenior { // Senior (ID 29 / SENIOR)
		projectedRate = 0.35
		if poinTotal >= 46.0 {
			appliedRate = 0.45
			isQualified = true
		} else if poinTotal >= 35.0 {
			appliedRate = 0.30
			isQualified = true
		}
	} else { // Junior (ID 17 / JUNIOR / default)
		projectedRate = 0.25
		if poinTotal >= 41.0 {
			appliedRate = 0.40
			isQualified = true
		} else if poinTotal >= 25.0 {
			appliedRate = 0.25
			isQualified = true
		}
	}

	bonusGramasi := 0.0
	if gramasiEmas >= 1000.1 {
		bonusGramasi = 3500000.0
	} else if gramasiEmas >= 500.1 {
		bonusGramasi = 2000000.0
	} else if gramasiEmas >= 300.1 {
		bonusGramasi = 1000000.0
	}

	bonusElektronik := 0.0
	if nonemas >= 50000000.0 {
		bonusElektronik = 500000.0
	}

	rateForIncentive := projectedRate
	if isQualified {
		rateForIncentive = appliedRate
	}
	mainIncentiveAmount := (projectedRate * totalAdminAlokasi) + bonusGramasi + bonusElektronik
	totalTakeHome := 0.0
	if isQualified {
		totalTakeHome = (appliedRate * totalAdminAlokasi) + bonusGramasi + bonusElektronik
	}
	estIncentive := mainIncentiveAmount
	if isQualified {
		estIncentive = totalTakeHome
	}

	targetGoalPoints := 25.0
	dailyTargetProgress := 0.0
	targetDescription := ""
	motivationText := ""

	if isTrainee { // Trainee
		targetGoalPoints = 20.0
		dailyTargetProgress = (poinTotal / 20.0) * 100.0
		if poinTotal >= 20.0 {
			targetDescription = "Target Qualified Tercapai"
			motivationText = "Target Qualified telah dicapai."
		} else {
			targetDescription = "Mengejar Qualified (Target: 20 Poin)"
			motivationText = fmt.Sprintf("Kurang %.1f Poin lagi untuk mencapai Qualified.", 20.0-poinTotal)
		}
	} else if isSenior { // Senior
		if poinTotal < 35.0 {
			targetGoalPoints = 35.0
			dailyTargetProgress = (poinTotal / 35.0) * 100.0
			targetDescription = "Mengejar Qualified 1 (Target: 35 Poin)"
			motivationText = fmt.Sprintf("Kurang %.1f Poin lagi untuk Qualified 1.", 35.0-poinTotal)
		} else {
			targetGoalPoints = 46.0
			dailyTargetProgress = ((poinTotal - 35.0) / 11.0) * 100.0
			if poinTotal >= 46.0 {
				targetDescription = "Target Qualified 2 Tercapai"
				motivationText = "Target Qualified 2 telah dicapai."
			} else {
				targetDescription = "Q1 Selesai - Mengejar Qualified 2 (Target: 46 Poin)"
				motivationText = fmt.Sprintf("Kurang %.1f Poin lagi untuk Bonus 45%%.", 46.0-poinTotal)
			}
		}
	} else { // Junior
		if poinTotal < 25.0 {
			targetGoalPoints = 25.0
			dailyTargetProgress = (poinTotal / 25.0) * 100.0
			targetDescription = "Mengejar Qualified 1 (Target: 25 Poin)"
			motivationText = fmt.Sprintf("Kurang %.1f Poin lagi untuk Qualified 1.", 25.0-poinTotal)
		} else {
			targetGoalPoints = 41.0
			dailyTargetProgress = ((poinTotal - 25.0) / 16.0) * 100.0
			if poinTotal >= 41.0 {
				targetDescription = "Target Qualified 2 Tercapai"
				motivationText = "Target Qualified 2 telah dicapai."
			} else {
				targetDescription = "Q1 Selesai - Mengejar Qualified 2 (Target: 41 Poin)"
				motivationText = fmt.Sprintf("Kurang %.1f Poin lagi untuk Bonus 40%%.", 41.0-poinTotal)
			}
		}
	}

	dailyTargetProgress = math.Min(100.0, math.Max(0.0, dailyTargetProgress))

	targetEmasG := 300.1
	pctEmas := 0.0
	bonusEmasTitle := "Bonus Rp 1.000.000 (Target 300.1g)"
	subEmasText := fmt.Sprintf("Butuh %.1fg lagi untuk klaim bonus Rp 1 Jt", math.Max(0, 300.1-gramasiEmas))
	isEmasBonusDone := false

	if gramasiEmas >= 1000.1 {
		targetEmasG = 1000.1
		pctEmas = 100.0
		bonusEmasTitle = "Bonus Rp 3.500.000 Tercapai"
		subEmasText = "Bonus Gramasi Emas Maksimal (1000g+) telah dicapai"
		isEmasBonusDone = true
	} else if gramasiEmas >= 500.1 {
		targetEmasG = 1000.1
		pctEmas = math.Min(100.0, (gramasiEmas/1000.1)*100.0)
		bonusEmasTitle = "Bonus Rp 2.000.000 Tercapai"
		subEmasText = fmt.Sprintf("Lanjut kejar 1000.1g untuk Bonus Rp 3.5 Jt (Kurang %.1fg)", 1000.1-gramasiEmas)
		isEmasBonusDone = true
	} else if gramasiEmas >= 300.1 {
		targetEmasG = 500.1
		pctEmas = math.Min(100.0, (gramasiEmas/500.1)*100.0)
		bonusEmasTitle = "Bonus Rp 1.000.000 Tercapai"
		subEmasText = fmt.Sprintf("Lanjut kejar 500.1g untuk Bonus Rp 2 Jt (Kurang %.1fg)", 500.1-gramasiEmas)
		isEmasBonusDone = true
	} else {
		targetEmasG = 300.1
		pctEmas = math.Min(100.0, (gramasiEmas/300.1)*100.0)
	}
	pctEmas = math.Round(pctEmas*10) / 10

	pctNonEmas := math.Min(100.0, (nonemas/50000000.0)*100.0)
	pctNonEmas = math.Round(pctNonEmas*10) / 10
	isNonEmasBonusDone := nonemas >= 50000000.0
	gapNonEmas := math.Max(0, 50000000.0-nonemas)
	nonEmasBonusTitle := "Bonus Rp 500.000 (Target 50 Jt)"
	nonEmasSubText := fmt.Sprintf("Butuh Rp %s lagi untuk klaim bonus", formatDotNumber(int64(gapNonEmas)))
	if isNonEmasBonusDone {
		nonEmasBonusTitle = "Bonus Rp 500.000 Tercapai"
		nonEmasSubText = "Bonus UP Elektronik 50 Jt telah dicapai"
	}

	if gapNonEmas > 0 {
		motivationText = fmt.Sprintf("Kurang Rp %s lagi untuk klaim Bonus UP Elektronik (500 Ribu)!", formatDotNumber(int64(gapNonEmas)))
	} else if gramasiEmas < 300.1 {
		gapG := 300.1 - gramasiEmas
		if gapG < 0 {
			gapG = 0
		}
		motivationText = fmt.Sprintf("Kurang %.1fg lagi untuk klaim Bonus Gramasi Emas (1 Juta)!", gapG)
	}

	leaderboardRes := getLeaderboardPosition(validNumericIDs, tgl1Str, tgl2Str)
	pacingDailyRes := getDailyPacingBooking(userStr, validNumericIDs, tgl1Str, tgl2Str, daysInMonth)
	liveFeeds := fetchLiveFeeds(userStr, validNumericIDs, tgl1Str, tgl2Str, rateForIncentive, gramasiEmas, nonemas)

	// Motivational Carousel Labels
	ptsNeeded := math.Max(0, targetGoalPoints-poinTotal)
	ptsNeededFmt := fmt.Sprintf("%.1f", ptsNeeded)
	labelPoint := gin.H{
		"icon": "🎯",
		"text": fmt.Sprintf("Kejar %s Poin lagi sebelum akhir periode agar insentif cair!", ptsNeededFmt),
	}
	if isQualified {
		labelPoint = gin.H{
			"icon": "🎉",
			"text": "Target Qualified Tercapai! Tambah transaksi untuk bonus maksimal.",
		}
	}

	userRank := 1
	if rVal, ok := leaderboardRes["rank"].(int); ok {
		userRank = rVal
	}
	labelLeaderboardText := "Peringkat #1 Leaderboard! Pertahankan posisimu di puncak."
	if userRank > 1 {
		labelLeaderboardText = fmt.Sprintf("Peringkat #%d! Tambah transaksi untuk naik posisi di Leaderboard.", userRank)
	}
	labelLeaderboard := gin.H{
		"icon": "🏆",
		"text": labelLeaderboardText,
	}

	c.JSON(http.StatusOK, gin.H{
		"counts":                counts,
		"newcif":                newcif,
		"last_month_cif":        lastMonthCif,
		"leads":                 counts["leads"],
		"leads_monthly":         leadsMonthly,
		"prospect_monthly":      prospectMonthly,
		"hotprospect_monthly":   hotprospectMonthly,
		"sbg_monthly":           sbgMonthly,
		"last_month_leads":      lastMonthLeads,
		"emas":                  emas,
		"nonemas":               nonemas,
		"gramasi_emas":          gramasiEmas,
		"total_trx_count":       totalTrxCount,
		"est_incentive":         estIncentive,
		"main_incentive_amount": mainIncentiveAmount,
		"total_take_home":       totalTakeHome,
		"is_qualified":          isQualified,
		"user_grade":            rawNmJabatan,
		"applied_rate":          int(math.Round(rateForIncentive * 100)),
		"poin_total":            poinTotalFormatted,
		"target_goal_points":    int(targetGoalPoints),
		"daily_target_progress": math.Round(dailyTargetProgress),
		"target_description":    targetDescription,
		"motivation_text":       motivationText,
		"is_review":             isReview,
		"sales_list":            salesList,
		"selected_sales_user":   userStr,
		"label_point":           labelPoint,
		"label_leaderboard":     labelLeaderboard,
		"emas_card": gin.H{
			"target_emas_g":      targetEmasG,
			"pct_emas":           pctEmas,
			"bonus_emas_title":   bonusEmasTitle,
			"sub_emas_text":      subEmasText,
			"is_emas_bonus_done": isEmasBonusDone,
		},
		"nonemas_card": gin.H{
			"pct_nonemas":           pctNonEmas,
			"gap_nonemas":           gapNonEmas,
			"bonus_title":           nonEmasBonusTitle,
			"sub_text":              nonEmasSubText,
			"is_nonemas_bonus_done": isNonEmasBonusDone,
		},
		"leaderboard":  leaderboardRes,
		"pacing_daily": pacingDailyRes,
		"live_feeds":   liveFeeds,
		"username":     userStr,
		"branch_name":  ResolveBranchName(c.GetString("cabang"), c.GetString("username")),
	})
}

// GetCustomerSelectHandler returns list of customers for select dropdown matching M_rencana getSelectCustomer
func GetCustomerSelectHandler(c *gin.Context) {
	userId, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	search := c.Query("q")
	type CustomerSelect struct {
		ID   int    `json:"id"`
		Text string `json:"text"`
	}

	if config.DBSelada == nil {
		c.JSON(http.StatusOK, []CustomerSelect{})
		return
	}

	var customers []models.Customer
	query := config.DBSelada.Where("id_login = ?", userId)
	if search != "" {
		likeTerm := "%" + search + "%"
		query = query.Where("(nama ILIKE ? OR hp ILIKE ? OR identitas ILIKE ?)", likeTerm, likeTerm, likeTerm)
	}

	err := query.Order("nama ASC").Limit(10).Find(&customers).Error
	if err != nil {
		c.JSON(http.StatusOK, []CustomerSelect{})
		return
	}

	var results []CustomerSelect
	for _, cust := range customers {
		results = append(results, CustomerSelect{
			ID:   cust.IDCustomer,
			Text: fmt.Sprintf("%s | %s", cust.Nama, cust.Hp),
		})
	}

	c.JSON(http.StatusOK, results)
}

func fetchLiveFeeds(userStr string, validNumericIDs []int, tgl1Str, tgl2Str string, rateForIncentive, gramasiEmas, nonemas float64) []gin.H {
	feeds := make([]gin.H, 0)
	if config.DBSelada == nil || strings.TrimSpace(userStr) == "" {
		return feeds
	}

	type sopigaRow struct {
		DocNo           string     `gorm:"column:doc_no"`
		SubmissionDate  *time.Time `gorm:"column:submission_date"`
		CreatedAt       *time.Time `gorm:"column:created_at"`
		RequestedLoan   float64    `gorm:"column:requested_loan"`
		AdminCostAmount float64    `gorm:"column:admin_cost_amount"`
		OfferingName    string     `gorm:"column:offering_name"`
		ProductID       int        `gorm:"column:product_id"`
		CustomerName    string     `gorm:"column:full_name"`
	}
	type seladaSbgRow struct {
		NoDO         string     `gorm:"column:no_do"`
		TglRencana   *time.Time `gorm:"column:tgl_rencana"`
		NamaCustomer string     `gorm:"column:nama_customer"`
		IDProduk     string     `gorm:"column:id_produk"`
	}

	var seladaRows []seladaSbgRow
	_ = config.DBSelada.Table("inquiry.tb_rencana_det rd").
		Select("TRIM(rd.no_do) AS no_do, rd.tgl_rencana, COALESCE(c.nama, 'Nasabah') AS nama_customer, COALESCE(CAST(rd.id_produk AS TEXT), '') AS id_produk").
		Joins("JOIN inquiry.tb_rencana r ON rd.id_rencana = r.id_rencana").
		Joins("LEFT JOIN master.tb_customer c ON r.id_customer = c.id_customer").
		Where("(LOWER(r.id_login) = LOWER(?) OR LOWER(r.assigned_sales) = LOWER(?))", userStr, userStr).
		Where("rd.id_hslaktiv = 7 AND COALESCE(TRIM(rd.no_do), '') <> '' AND COALESCE(rd.status, 1) <> 0").
		Where("rd.tgl_rencana BETWEEN ? AND ?", tgl1Str, tgl2Str).
		Order("rd.tgl_rencana DESC, rd.id_rencana_det DESC").
		Limit(20).
		Scan(&seladaRows).Error

	pickDisplayTime := func(primary, fallback *time.Time) time.Time {
		hasTime := func(t *time.Time) bool {
			return t != nil && !t.IsZero() && (t.Hour() != 0 || t.Minute() != 0 || t.Second() != 0)
		}
		if hasTime(primary) {
			return *primary
		}
		if hasTime(fallback) {
			if primary != nil && !primary.IsZero() {
				return time.Date(primary.Year(), primary.Month(), primary.Day(), fallback.Hour(), fallback.Minute(), fallback.Second(), 0, primary.Location())
			}
			return *fallback
		}
		if primary != nil && !primary.IsZero() {
			return *primary
		}
		if fallback != nil && !fallback.IsZero() {
			return *fallback
		}
		return time.Now()
	}
	formatFeedDate := func(dt time.Time) string {
		if dt.Hour() == 0 && dt.Minute() == 0 && dt.Second() == 0 {
			return dt.Format("02 Jan 2006")
		}
		return dt.Format("02 Jan 2006, 15:04") + " WIB"
	}

	if len(seladaRows) == 0 {
		// Fallback to insentive.log_daily_incentive when tb_rencana_det has no SBG rows
		type dailyLogRow struct {
			NoSBG           string     `gorm:"column:no_sbg"`
			TglSopigaPro    *time.Time `gorm:"column:tglsopigapro"`
			TglSelada       *time.Time `gorm:"column:tglselada"`
			CreatedAt       *time.Time `gorm:"column:created_at"`
			JenisTrx        string     `gorm:"column:jenis_trx"`
			NamaCustomer    string     `gorm:"column:nama_customer"`
			NominalPinjaman float64    `gorm:"column:nominal_pinjaman"`
			Poin            float64    `gorm:"column:poin"`
			PotensiInsentif float64    `gorm:"column:potensi_insentif"`
			ProductID       int        `gorm:"column:product_id"`
			IsBonus         int        `gorm:"column:is_bonus"`
		}
		var logRows []dailyLogRow
		_ = config.DBSelada.Table("insentive.log_daily_incentive").
			Select("COALESCE(no_sbg, '') AS no_sbg, tglsopigapro, tglselada, created_at, COALESCE(jenis_trx, 'Gadai SBG') AS jenis_trx, COALESCE(nama_customer, 'Nasabah') AS nama_customer, COALESCE(nominal_pinjaman, 0) AS nominal_pinjaman, COALESCE(poin, 0) AS poin, COALESCE(potensi_insentif, 0) AS potensi_insentif, COALESCE(product_id, 1) AS product_id, COALESCE(is_bonus, 0) AS is_bonus").
			Where("(LOWER(COALESCE(user_login, '')) = LOWER(?) OR LOWER(COALESCE(sales_id, '')) = LOWER(?))", userStr, userStr).
			Where("COALESCE(tglselada, tglsopigapro, created_at) BETWEEN ? AND ?", tgl1Str, tgl2Str).
			Order("COALESCE(tglselada, tglsopigapro, created_at) DESC, id DESC").
			Limit(20).
			Scan(&logRows).Error

		hasBonusInLog := false
		for _, r := range logRows {
			dt := pickDisplayTime(r.TglSelada, pickTimePtr(r.TglSopigaPro, r.CreatedAt))
			isNonEmas := r.ProductID == 2 || r.ProductID == 3 || strings.Contains(strings.ToLower(r.JenisTrx), "elektronik") || strings.Contains(strings.ToLower(r.JenisTrx), "non")
			iconText := "AU"
			if isNonEmas {
				iconText = "EL"
			}
			isBonus := r.IsBonus != 0
			if isBonus {
				hasBonusInLog = true
			}
			subText := fmt.Sprintf("%.1f Poin • Pinjaman Rp %s", r.Poin, formatDotNumber(int64(r.NominalPinjaman)))
			if isBonus {
				subText = "Bonus Pencapaian"
			}
			feeds = append(feeds, gin.H{
				"id":          r.NoSBG,
				"code":        r.NoSBG,
				"date":        formatFeedDate(dt),
				"type":        r.JenisTrx,
				"customer":    r.NamaCustomer,
				"amount":      math.Round(r.PotensiInsentif),
				"poin":        math.Round(r.Poin*100) / 100,
				"sub":         subText,
				"loan_amount": r.NominalPinjaman,
				"iconText":    iconText,
				"is_bonus":    isBonus,
			})
		}
		if hasBonusInLog {
			return feeds
		}
		return prependAchievementBonuses(feeds, gramasiEmas, nonemas)
	}

	docByKey := make(map[string]sopigaRow)
	if config.DBPostgres != nil {
		docNos := make([]string, 0, len(seladaRows))
		for _, sr := range seladaRows {
			docNos = append(docNos, sr.NoDO)
		}
		var matchedRows []sopigaRow
		_ = config.DBPostgres.Table("gadai.transactions t").
			Select("TRIM(t.doc_no) AS doc_no, t.submission_date, t.created_at, COALESCE(t.requested_loan, 0) AS requested_loan, COALESCE(t.admin_cost_amount, 0) AS admin_cost_amount, COALESCE(o.offering_name, '') AS offering_name, COALESCE(o.product_id, 1) AS product_id, COALESCE(c.full_name, 'Nasabah') AS full_name").
			Joins("LEFT JOIN product.product_offerings o ON t.offering_id = o.offering_id").
			Joins("LEFT JOIN customer.customers c ON t.customer_id = c.customer_id").
			Where("TRIM(t.doc_no) IN ?", docNos).
			Scan(&matchedRows).Error
		for _, mr := range matchedRows {
			docByKey[strings.ToUpper(strings.TrimSpace(mr.DocNo))] = mr
		}
	}

	seenDocNos := make(map[string]bool)
	for _, sr := range seladaRows {
		key := strings.ToUpper(strings.TrimSpace(sr.NoDO))
		if key == "" || seenDocNos[key] {
			continue
		}
		seenDocNos[key] = true

		dt := time.Now()
		if sr.TglRencana != nil && !sr.TglRencana.IsZero() {
			dt = *sr.TglRencana
		}

		offeringType := ""
		customerName := sr.NamaCustomer
		productID := 1
		if sr.IDProduk == "2" || sr.IDProduk == "3" {
			productID = 2
		}
		requestedLoan := 0.0
		adminCost := 0.0

		if mr, ok := docByKey[key]; ok {
			dt = pickDisplayTime(sr.TglRencana, mr.CreatedAt)
			if sr.TglRencana == nil || sr.TglRencana.IsZero() {
				dt = pickDisplayTime(mr.SubmissionDate, mr.CreatedAt)
			} else if dt.Hour() == 0 && dt.Minute() == 0 && dt.Second() == 0 {
				dt = pickDisplayTime(sr.TglRencana, mr.CreatedAt)
			}
			offeringType = mr.OfferingName
			if strings.TrimSpace(mr.CustomerName) != "" && mr.CustomerName != "Nasabah" {
				customerName = mr.CustomerName
			}
			productID = mr.ProductID
			requestedLoan = mr.RequestedLoan
			adminCost = mr.AdminCostAmount
		} else {
			dt = pickDisplayTime(sr.TglRencana, nil)
		}

		isNonEmas := productID == 2 || productID == 3 ||
			strings.Contains(strings.ToLower(offeringType), "elektronik") ||
			strings.Contains(strings.ToLower(offeringType), "non")
		divisor := 15000000.0
		iconText := "AU"
		if isNonEmas {
			divisor = 2000000.0
			iconText = "EL"
			if offeringType == "" {
				offeringType = "Elektronik"
			}
		} else if offeringType == "" {
			offeringType = "Emas"
		}
		if strings.TrimSpace(customerName) == "" {
			customerName = "Nasabah"
		}

		poin := requestedLoan / divisor
		potensi := (adminCost * 0.45) * rateForIncentive

		feeds = append(feeds, gin.H{
			"id":          sr.NoDO,
			"code":        sr.NoDO,
			"date":        formatFeedDate(dt),
			"type":        offeringType,
			"customer":    customerName,
			"amount":      math.Round(potensi),
			"poin":        math.Round(poin*100) / 100,
			"sub":         fmt.Sprintf("%.1f Poin • Pinjaman Rp %s", poin, formatDotNumber(int64(requestedLoan))),
			"loan_amount": requestedLoan,
			"iconText":    iconText,
			"is_bonus":    false,
		})
	}

	return prependAchievementBonuses(feeds, gramasiEmas, nonemas)
}

func pickTimePtr(a, b *time.Time) *time.Time {
	if a != nil && !a.IsZero() && (a.Hour() != 0 || a.Minute() != 0 || a.Second() != 0) {
		return a
	}
	if b != nil && !b.IsZero() {
		return b
	}
	return a
}

func prependAchievementBonuses(feeds []gin.H, gramasiEmas, nonemas float64) []gin.H {
	todayLabel := time.Now().Format("02 Jan 2006")
	var bonusItems []gin.H
	if nonemas >= 50000000 {
		bonusItems = append(bonusItems, gin.H{
			"id":          "BONUS-NONEMAS-50M",
			"code":        "BONUS-NONEMAS-50M",
			"date":        todayLabel,
			"type":        "Bonus Non-Emas (50Jt+)",
			"customer":    "Bonus Pencapaian",
			"amount":      500000,
			"poin":        0,
			"sub":         "Bonus Pencapaian",
			"loan_amount": 0,
			"iconText":    "EL",
			"is_bonus":    true,
		})
	}
	switch {
	case gramasiEmas >= 1000.1:
		bonusItems = append(bonusItems, gin.H{
			"id":          "BONUS-EMAS-1000.1G",
			"code":        "BONUS-EMAS-1000.1G",
			"date":        todayLabel,
			"type":        "Bonus Gramasi Emas (1000.1g+)",
			"customer":    "Bonus Pencapaian",
			"amount":      3500000,
			"poin":        0,
			"sub":         "Bonus Pencapaian",
			"loan_amount": 0,
			"iconText":    "AU",
			"is_bonus":    true,
		})
	case gramasiEmas >= 500.1:
		bonusItems = append(bonusItems, gin.H{
			"id":          "BONUS-EMAS-500.1G",
			"code":        "BONUS-EMAS-500.1G",
			"date":        todayLabel,
			"type":        "Bonus Gramasi Emas (500.1g+)",
			"customer":    "Bonus Pencapaian",
			"amount":      2000000,
			"poin":        0,
			"sub":         "Bonus Pencapaian",
			"loan_amount": 0,
			"iconText":    "AU",
			"is_bonus":    true,
		})
	case gramasiEmas >= 300.1:
		bonusItems = append(bonusItems, gin.H{
			"id":          "BONUS-EMAS-300.1G",
			"code":        "BONUS-EMAS-300.1G",
			"date":        todayLabel,
			"type":        "Bonus Gramasi Emas (300.1g+)",
			"customer":    "Bonus Pencapaian",
			"amount":      1000000,
			"poin":        0,
			"sub":         "Bonus Pencapaian",
			"loan_amount": 0,
			"iconText":    "AU",
			"is_bonus":    true,
		})
	}
	if len(bonusItems) > 0 {
		return append(bonusItems, feeds...)
	}
	return feeds
}

func formatDotNumber(n int64) string {
	in := strconv.FormatInt(n, 10)
	if len(in) <= 3 {
		return in
	}
	var out []byte
	rest := len(in) % 3
	if rest > 0 {
		out = append(out, in[:rest]...)
		out = append(out, '.')
	}
	for i := rest; i < len(in); i += 3 {
		if i > rest {
			out = append(out, '.')
		}
		out = append(out, in[i:i+3]...)
	}
	return string(out)
}

func extractInquiryRelativePath(raw string) string {
	clean := strings.TrimLeft(strings.TrimSpace(raw), "/")
	if root := config.GetMinIORoot(); root != "" {
		clean = strings.TrimPrefix(clean, root+"/")
	}
	clean = strings.TrimPrefix(clean, "inquiry/")
	return strings.TrimLeft(clean, "/")
}

func normalizeInquiryImageURL(urlImg, nameImg string) string {
	raw := strings.TrimSpace(urlImg)
	if raw == "" {
		raw = strings.TrimSpace(nameImg)
	}
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "data:image/") || strings.HasPrefix(raw, "/api/uploads/inquiry/") {
		return raw
	}

	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		parsed, err := url.Parse(raw)
		if err != nil {
			return raw
		}
		p := strings.TrimLeft(parsed.Path, "/")
		bucket := config.GetMinIOBucket()
		p = strings.TrimPrefix(p, bucket+"/")
		root := config.GetMinIORoot()
		isS3Host := strings.Contains(parsed.Host, bucket) || strings.Contains(parsed.Host, "amazonaws.com")
		if isS3Host || strings.Contains(p, "inquiry/") || (root != "" && strings.HasPrefix(p, root+"/")) {
			if rel := extractInquiryRelativePath(p); rel != "" {
				return "/api/uploads/inquiry/" + rel
			}
		}
		return raw
	}

	if rel := extractInquiryRelativePath(raw); rel != "" {
		return "/api/uploads/inquiry/" + rel
	}
	return ""
}

func inquiryImageContentType(filename, fallback string) string {
	if fallback != "" && fallback != "application/octet-stream" {
		return fallback
	}
	switch strings.ToLower(path.Ext(filename)) {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return "image/jpeg"
	}
}

func uploadInquiryBase64ToS3(ctx context.Context, rawImg, nameImg string, detrenID int) (string, string) {
	trimmed := strings.TrimSpace(rawImg)
	if !strings.HasPrefix(trimmed, "data:image/") {
		return trimmed, strings.TrimSpace(nameImg)
	}
	parts := strings.SplitN(trimmed, ",", 2)
	if len(parts) != 2 {
		return trimmed, strings.TrimSpace(nameImg)
	}

	header := strings.ToLower(parts[0])
	ext := ".jpg"
	contentType := "image/jpeg"
	switch {
	case strings.Contains(header, "image/png"):
		ext = ".png"
		contentType = "image/png"
	case strings.Contains(header, "image/webp"):
		ext = ".webp"
		contentType = "image/webp"
	case strings.Contains(header, "image/gif"):
		ext = ".gif"
		contentType = "image/gif"
	}

	imgBytes, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || len(imgBytes) == 0 {
		return trimmed, strings.TrimSpace(nameImg)
	}

	filename := strings.TrimSpace(nameImg)
	if filename == "" {
		filename = fmt.Sprintf("inquiry_%d_%d%s", detrenID, time.Now().UnixNano(), ext)
	} else {
		filename = path.Base(strings.ReplaceAll(filename, "\\", "/"))
		if path.Ext(filename) == "" {
			filename += ext
		}
	}

	objectKey := config.BuildMinIOObjectKey("inquiry/" + filename)
	if err := config.UploadObjectToMinIO(ctx, objectKey, bytes.NewReader(imgBytes), int64(len(imgBytes)), contentType); err != nil {
		return trimmed, filename
	}
	return "/api/uploads/inquiry/" + filename, filename
}

// ServeInquiryImageHandler handles GET /api/uploads/inquiry/*filepath from S3/MinIO (selada/inquiry/...) or local disk.
func ServeInquiryImageHandler(c *gin.Context) {
	rawPath := strings.TrimPrefix(c.Param("filepath"), "/")
	cleanPath := path.Clean("/" + strings.ReplaceAll(rawPath, "\\", "/"))
	cleanPath = strings.TrimPrefix(cleanPath, "/")
	if cleanPath == "" || cleanPath == "." || strings.Contains(cleanPath, "..") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file path"})
		return
	}

	candidates := make([]string, 0, 4)
	addCandidate := func(k string) {
		k = strings.TrimLeft(k, "/")
		if k == "" {
			return
		}
		for _, existing := range candidates {
			if existing == k {
				return
			}
		}
		candidates = append(candidates, k)
	}

	addCandidate(config.BuildMinIOObjectKey("inquiry/" + cleanPath))
	if strings.HasPrefix(cleanPath, "inquiry/") {
		addCandidate(config.BuildMinIOObjectKey(cleanPath))
	}
	if root := config.GetMinIORoot(); root != "" && strings.HasPrefix(cleanPath, root+"/") {
		addCandidate(cleanPath)
	}
	addCandidate("inquiry/" + cleanPath)
	addCandidate(cleanPath)

	for _, objectKey := range candidates {
		if obj, info, err := config.GetObjectFromMinIO(c.Request.Context(), objectKey); err == nil {
			defer obj.Close()
			c.Header("Cache-Control", "public, max-age=86400")
			c.DataFromReader(http.StatusOK, info.Size, inquiryImageContentType(cleanPath, info.ContentType), obj, nil)
			return
		}
	}

	localPath := filepath.Join("./uploads/inquiry", filepath.FromSlash(cleanPath))
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gambar inquiry tidak ditemukan"})
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.File(localPath)
}
