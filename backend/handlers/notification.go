package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-api/config"
	"go-api/models"

	"github.com/gin-gonic/gin"
)

func insertNotificationIfNotExists(n models.Notification) {
	if config.DBSelada == nil || n.RecipientUsername == "" {
		return
	}
	if n.RefKey != "" {
		var count int64
		_ = config.DBSelada.Model(&models.Notification{}).
			Where("recipient_username = ? AND ref_key = ?", n.RecipientUsername, n.RefKey).
			Count(&count).Error
		if count > 0 {
			return
		}
	}
	n.CreatedAt = time.Now()
	_ = config.DBSelada.Create(&n).Error
}

func canUserBroadcast(c *gin.Context) bool {
	idJabatan := c.GetInt("id_jabatan")

	// Fallback for existing tokens issued before id_jabatan was added to TokenClaims
	if idJabatan == 0 && config.DBMysqlPos != nil {
		if u := normalizeUsername(c.GetString("username")); u != "" {
			_ = config.DBMysqlPos.Table("tbl_user").
				Select("id_jabatan").
				Where("LOWER(username) = ?", u).
				Limit(1).
				Scan(&idJabatan).Error
		}
	}

	return idJabatan == 74
}

<<<<<<< Updated upstream
=======
func buildFollowUpAlert(namaCustomer string, statusID int, statusName string, remDate time.Time, todayStr string) (nType, title, msg string) {
	remDateStr := remDate.Format("2006-01-02")
	formattedDate := remDate.Format("02 Jan 2006")
	statusLower := strings.ToLower(statusName)

	nType = "info"
	title = fmt.Sprintf("Reminder Follow-up (%s)", formattedDate)
	msg = fmt.Sprintf("Jadwal follow-up customer %s pada %s.", namaCustomer, formattedDate)

	if remDateStr < todayStr {
		nType = "urgent"
		title = fmt.Sprintf("Follow-up Terlewat (%s)", formattedDate)
		msg = fmt.Sprintf("Prospek %s melewati jadwal follow-up (%s). Segera hubungi kembali!", namaCustomer, formattedDate)
	} else if remDateStr == todayStr {
		if statusID == 3 || strings.Contains(statusLower, "hot") {
			nType = "urgent"
			title = fmt.Sprintf("Hot Prospect • Jadwal Follow-up Hari Ini (%s)", formattedDate)
			msg = fmt.Sprintf("Prospek panas %s siap closing. Jadwal follow-up hari ini (%s).", namaCustomer, formattedDate)
		} else {
			nType = "warning"
			title = fmt.Sprintf("Jadwal Follow-up Hari Ini (%s)", formattedDate)
			msg = fmt.Sprintf("Hari ini (%s) ada jadwal follow-up dengan %s.", formattedDate, namaCustomer)
		}
	}
	return nType, title, msg
}

>>>>>>> Stashed changes
func syncDomainNotifications(username, fkUser string) {
	if config.DBSelada == nil || username == "" {
		return
	}

<<<<<<< Updated upstream
	now := time.Now()
=======
	now := nowWIBWallClock()
>>>>>>> Stashed changes
	todayStr := now.Format("2006-01-02")
	periodeKode := now.Format("2006-01")

	// 1. Follow-up & Reminder Date Alerts from inquiry.tb_rencana + tb_rencana_det
<<<<<<< Updated upstream
	type followUpRow struct {
		IDRencana    int       `gorm:"column:id_rencana"`
		IDRencanaDet int       `gorm:"column:id_rencana_det"`
		TglRencana   time.Time `gorm:"column:tgl_rencana"`
=======
	// Uses explicit tgl_followup when set; otherwise falls back to SLA offset from tgl_rencana:
	// Hot Prospect (3): +1 day, Prospect (2): +2 days, Leads (1): +3 days.
	effectiveFollowUpExpr := `COALESCE(
		rd.tgl_followup,
		CASE
			WHEN rd.id_hslaktiv = 3 THEN rd.tgl_rencana + INTERVAL '1 day'
			WHEN rd.id_hslaktiv = 2 THEN rd.tgl_rencana + INTERVAL '2 days'
			ELSE rd.tgl_rencana + INTERVAL '3 days'
		END
	)`

	type followUpRow struct {
		IDRencana    int       `gorm:"column:id_rencana"`
		IDRencanaDet int       `gorm:"column:id_rencana_det"`
		FollowUpDate time.Time `gorm:"column:effective_followup_at"`
>>>>>>> Stashed changes
		IDHslAktiv   int       `gorm:"column:id_hslaktiv"`
		NamaCustomer string    `gorm:"column:nama_customer"`
		NamaStatus   string    `gorm:"column:nama_hslaktiv"`
	}
	var followUps []followUpRow
	_ = config.DBSelada.Table("inquiry.tb_rencana a").
<<<<<<< Updated upstream
		Select("a.id_rencana, rd.id_rencana_det, rd.tgl_rencana, rd.id_hslaktiv, COALESCE(b.nama, 'Customer') AS nama_customer, COALESCE(ha.nama_hslaktiv, '') AS nama_hslaktiv").
=======
		Select(fmt.Sprintf("a.id_rencana, rd.id_rencana_det, %s AS effective_followup_at, rd.id_hslaktiv, COALESCE(b.nama, 'Customer') AS nama_customer, COALESCE(ha.nama_hslaktiv, '') AS nama_hslaktiv", effectiveFollowUpExpr)).
>>>>>>> Stashed changes
		Joins("JOIN master.tb_customer b ON b.id_customer = a.id_customer").
		Joins("JOIN inquiry.tb_rencana_det rd ON rd.id_rencana = a.id_rencana").
		Joins("JOIN (SELECT id_rencana, MAX(id_rencana_det) AS max_id FROM inquiry.tb_rencana_det GROUP BY id_rencana) latest ON rd.id_rencana_det = latest.max_id").
		Joins("LEFT JOIN master.tb_hslaktiv ha ON ha.id_hslaktiv = rd.id_hslaktiv").
		Where("LOWER(COALESCE(a.id_login, '')) = ?", username).
		Where("rd.id_hslaktiv NOT IN (6, 7)").
<<<<<<< Updated upstream
		Where("DATE(rd.tgl_rencana) <= CURRENT_DATE OR rd.id_hslaktiv = 3").
		Order("rd.tgl_rencana ASC").
=======
		Where(fmt.Sprintf("DATE(%s) <= ?", effectiveFollowUpExpr), todayStr).
		Order("effective_followup_at ASC").
>>>>>>> Stashed changes
		Limit(15).
		Scan(&followUps).Error

	for _, fu := range followUps {
<<<<<<< Updated upstream
		remDate := fu.TglRencana
		remDateStr := remDate.Format("2006-01-02")
		formattedDate := remDate.Format("02 Jan 2006")
		statusLower := strings.ToLower(fu.NamaStatus)

		nType := "info"
		title := fmt.Sprintf("Reminder Follow-up (%s)", formattedDate)
		msg := fmt.Sprintf("Jadwal follow-up customer %s pada %s.", fu.NamaCustomer, formattedDate)

		if remDateStr < todayStr {
			nType = "urgent"
			title = fmt.Sprintf("Follow-up Terlewat (%s)", formattedDate)
			msg = fmt.Sprintf("Prospek %s melewati jadwal follow-up (%s). Segera hubungi kembali!", fu.NamaCustomer, formattedDate)
		} else if remDateStr == todayStr {
			nType = "warning"
			title = fmt.Sprintf("Jadwal Follow-up Hari Ini (%s)", formattedDate)
			msg = fmt.Sprintf("Hari ini (%s) ada jadwal follow-up dengan %s.", formattedDate, fu.NamaCustomer)
		} else if fu.IDHslAktiv == 3 || strings.Contains(statusLower, "hot") {
			nType = "urgent"
			title = fmt.Sprintf("Hot Prospect • Reminder %s", formattedDate)
			msg = fmt.Sprintf("Prospek panas %s siap closing. Jadwal follow-up: %s.", fu.NamaCustomer, formattedDate)
		}
=======
		remDate := fu.FollowUpDate
		nType, title, msg := buildFollowUpAlert(fu.NamaCustomer, fu.IDHslAktiv, fu.NamaStatus, remDate, todayStr)
>>>>>>> Stashed changes

		insertNotificationIfNotExists(models.Notification{
			RecipientUsername: username,
			Category:          "followup",
			Type:              nType,
			Title:             title,
			Message:           msg,
			CustomerName:      fu.NamaCustomer,
			ReminderDate:      &remDate,
<<<<<<< Updated upstream
			TargetLink:        "/inquiry",
=======
			TargetLink:        fmt.Sprintf("/input-rencana?id=%d", fu.IDRencana),
>>>>>>> Stashed changes
			RefKey:            fmt.Sprintf("followup-%d-%s", fu.IDRencanaDet, todayStr),
		})
	}

	// 2. Leaderboard Rank & Near-Overtake Alerts
	if empID, err := strconv.Atoi(strings.TrimSpace(fkUser)); err == nil && empID > 0 {
		firstDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
		lb := getLeaderboardPosition([]int{empID}, firstDay, todayStr)
		rank, _ := lb["rank"].(int)
		totalOmzet, _ := lb["total_omzet"].(float64)
		gapToNext, _ := lb["gap_to_next"].(float64)

		if rank > 0 && rank <= 3 && totalOmzet > 0 {
			insertNotificationIfNotExists(models.Notification{
				RecipientUsername: username,
				Category:          "leaderboard",
				Type:              "success",
				Title:             fmt.Sprintf("Top %d Leaderboard Bulan Ini!", rank),
				Message:           fmt.Sprintf("Mantap! Anda berada di peringkat #%d Leaderboard periode %s.", rank, periodeKode),
				TargetLink:        "/dashboard",
				RefKey:            fmt.Sprintf("lb-top3-%s-r%d", periodeKode, rank),
			})
		}
		if rank > 1 && gapToNext > 0 && gapToNext <= 5000000 {
			insertNotificationIfNotExists(models.Notification{
				RecipientUsername: username,
				Category:          "leaderboard",
				Type:              "warning",
				Title:             fmt.Sprintf("Selisih Tipis ke Peringkat #%d!", rank-1),
				Message:           fmt.Sprintf("Butuh Rp %.0f omzet lagi untuk menyalip ke peringkat #%d.", gapToNext, rank-1),
				TargetLink:        "/dashboard",
				RefKey:            fmt.Sprintf("lb-gap-%s-r%d-%s", periodeKode, rank, todayStr),
			})
		}
	}

	// 3. Incentive Qualification Milestone
	var qualifiedCount int64
	_ = config.DBSelada.Table("insentive.log_daily_incentive").
		Where("LOWER(id_login) = ? AND TO_CHAR(tanggal, 'YYYY-MM') = ? AND is_qualified = 1", username, periodeKode).
		Count(&qualifiedCount).Error
	if qualifiedCount > 0 {
		insertNotificationIfNotExists(models.Notification{
			RecipientUsername: username,
			Category:          "incentive",
			Type:              "success",
			Title:             "Target Poin Qualified Tercapai!",
			Message:           fmt.Sprintf("Selamat! Anda sudah berstatus Qualified untuk insentif periode %s.", periodeKode),
			TargetLink:        "/dashboard",
			RefKey:            fmt.Sprintf("incentive-qualified-%s", periodeKode),
		})
	}
}

// GetNotificationsHandler handles GET /api/notifications
func GetNotificationsHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusOK, gin.H{
			"notifications": []models.Notification{},
			"unread_count":  0,
			"can_broadcast": canUserBroadcast(c),
		})
		return
	}

	syncDomainNotifications(username, c.GetString("fk_user"))

	var items []models.Notification
	if err := config.DBSelada.
		Where("recipient_username = ?", username).
		Order("is_read ASC, created_at DESC").
		Limit(40).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat notifikasi"})
		return
	}

	var unreadCount int64
	_ = config.DBSelada.Model(&models.Notification{}).
		Where("recipient_username = ? AND is_read = FALSE", username).
		Count(&unreadCount).Error

	c.JSON(http.StatusOK, gin.H{
		"notifications": items,
		"unread_count":  unreadCount,
		"can_broadcast": canUserBroadcast(c),
	})
}

// MarkNotificationReadHandler handles PATCH /api/notifications/:id/read
func MarkNotificationReadHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID notifikasi tidak valid"})
		return
	}

	now := time.Now()
	_ = config.DBSelada.Model(&models.Notification{}).
		Where("id = ? AND recipient_username = ?", id, username).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error

	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi ditandai sudah dibaca"})
}

// MarkAllNotificationsReadHandler handles POST /api/notifications/read-all
func MarkAllNotificationsReadHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	now := time.Now()
	_ = config.DBSelada.Model(&models.Notification{}).
		Where("recipient_username = ? AND is_read = FALSE", username).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error

	c.JSON(http.StatusOK, gin.H{"message": "Semua notifikasi ditandai sudah dibaca"})
}

// BroadcastNotificationHandler handles POST /api/notifications/broadcast
func BroadcastNotificationHandler(c *gin.Context) {
	sender := normalizeUsername(c.GetString("username"))
	if sender == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if !canUserBroadcast(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya Admin / Supervisor yang dapat mengirim pengumuman broadcast"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	var req struct {
		Title        string `json:"title" binding:"required"`
		Message      string `json:"message" binding:"required"`
		Type         string `json:"type"`
		TargetLink   string `json:"target_link"`
		ReminderDate string `json:"reminder_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Judul dan isi pengumuman wajib diisi"})
		return
	}

	nType := strings.ToLower(strings.TrimSpace(req.Type))
	if nType != "info" && nType != "warning" && nType != "urgent" && nType != "success" {
		nType = "info"
	}

	var remDatePtr *time.Time
	if strings.TrimSpace(req.ReminderDate) != "" {
		if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.ReminderDate)); err == nil {
			remDatePtr = &parsed
		}
	}

	// Collect all unique active usernames across auth.users, tbl_user, and tb_user_profile
	recipientSet := map[string]bool{sender: true}

	if config.DBPostgres != nil {
		var pgUsernames []string
		_ = config.DBPostgres.Table("auth.users").
			Where("username IS NOT NULL AND username <> ''").
			Pluck("LOWER(TRIM(username))", &pgUsernames).Error
		for _, u := range pgUsernames {
			if u != "" {
				recipientSet[u] = true
			}
		}
	}

	if config.DBMysqlPos != nil {
		var posUsernames []string
		_ = config.DBMysqlPos.Table("tbl_user").
			Where("void = 1 AND username IS NOT NULL AND username <> ''").
			Pluck("LOWER(TRIM(username))", &posUsernames).Error
		for _, u := range posUsernames {
			if u != "" {
				recipientSet[u] = true
			}
		}
	}

	var profileUsernames []string
	_ = config.DBSelada.Table("master.tb_user_profile").
		Pluck("LOWER(TRIM(username))", &profileUsernames).Error
	for _, u := range profileUsernames {
		if u != "" {
			recipientSet[u] = true
		}
	}

	now := time.Now()
	batch := make([]models.Notification, 0, len(recipientSet))
	for recipient := range recipientSet {
		batch = append(batch, models.Notification{
			RecipientUsername: recipient,
			SenderUsername:    sender,
			Category:          "broadcast",
			Type:              nType,
			Title:             strings.TrimSpace(req.Title),
			Message:           strings.TrimSpace(req.Message),
			ReminderDate:      remDatePtr,
			TargetLink:        strings.TrimSpace(req.TargetLink),
			IsRead:            false,
			CreatedAt:         now,
		})
	}

	if err := config.DBSelada.CreateInBatches(&batch, 100).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim pengumuman broadcast"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         fmt.Sprintf("Pengumuman berhasil dikirim ke %d pengguna", len(batch)),
		"recipient_count": len(batch),
	})
}
