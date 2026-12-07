package handlers

import (
<<<<<<< Updated upstream
=======
	"bytes"
>>>>>>> Stashed changes
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go-api/config"
	"go-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

const avatarUploadDir = "./uploads/avatars"
const maxAvatarSizeBytes = 2 << 20 // 2MB

var safeFilenameRegex = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

func normalizeUsername(u string) string {
	return strings.ToLower(strings.TrimSpace(u))
}

func parseEmployeeIDPtr(fkUser string) *int {
	trimmed := strings.TrimSpace(fkUser)
	if trimmed == "" {
		return nil
	}
	if id, err := strconv.Atoi(trimmed); err == nil && id > 0 {
		return &id
	}
	return nil
}

func removeOldAvatarFile(avatarURL string) {
	const prefix = "/api/uploads/avatars/"
	if !strings.HasPrefix(avatarURL, prefix) {
		return
	}
	filename := filepath.Base(strings.TrimPrefix(avatarURL, prefix))
	if filename == "." || filename == "/" || filename == "" {
		return
	}
	_ = os.Remove(filepath.Join(avatarUploadDir, filename))
}

// GetMyProfileHandler handles GET /api/profile/me
func GetMyProfileHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	nama := c.GetString("nama")
	cabang := c.GetString("cabang")
	branchName := c.GetString("branch_name")
	fkUser := c.GetString("fk_user")
<<<<<<< Updated upstream
=======
	idJabatan := c.GetInt("id_jabatan")
	nmJabatan := c.GetString("nm_jabatan")
>>>>>>> Stashed changes

	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

<<<<<<< Updated upstream
=======
	if config.DBMysqlPos == nil {
		config.ConnectMySQLPos()
	}
	if config.DBMysqlPos != nil {
		var posMeta struct {
			IDCabang  string `gorm:"column:id_cabang"`
			IDJabatan int    `gorm:"column:id_jabatan"`
			NmJabatan string `gorm:"column:nm_jabatan"`
		}
		if err := config.DBMysqlPos.Table("tbl_user u").
			Select("u.id_cabang, u.id_jabatan, COALESCE(j.nm_jabatan, '') AS nm_jabatan").
			Joins("LEFT JOIN mst_jabatan j ON j.id_jabatan = u.id_jabatan").
			Where("LOWER(u.username) = LOWER(?)", username).
			Limit(1).
			Scan(&posMeta).Error; err == nil {
			if posMeta.IDCabang != "" {
				cabang = posMeta.IDCabang
			}
			if posMeta.IDJabatan > 0 {
				idJabatan = posMeta.IDJabatan
			}
			if posMeta.NmJabatan != "" {
				nmJabatan = posMeta.NmJabatan
			}
		}
	}

	if resolved := ResolveBranchName(cabang, username); resolved != "" {
		branchName = resolved
	}

>>>>>>> Stashed changes
	profile := models.UserProfile{
		Username:    username,
		EmployeeID:  parseEmployeeIDPtr(fkUser),
		DisplayName: nama,
	}

	if config.DBSelada != nil {
		var existing models.UserProfile
		if err := config.DBSelada.Where("username = ?", username).First(&existing).Error; err == nil {
			profile = existing
			if profile.DisplayName == "" {
				profile.DisplayName = nama
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"username":     username,
		"nama":         nama,
		"display_name": profile.DisplayName,
		"cabang":       cabang,
		"branch_name":  branchName,
<<<<<<< Updated upstream
=======
		"id_jabatan":   idJabatan,
		"nm_jabatan":   nmJabatan,
>>>>>>> Stashed changes
		"fk_user":      fkUser,
		"employee_id":  profile.EmployeeID,
		"phone":        profile.Phone,
		"bio":          profile.Bio,
		"avatar_url":   profile.AvatarURL,
		"updated_at":   profile.UpdatedAt,
	})
}

// UpdateMyProfileHandler handles PUT /api/profile/me
func UpdateMyProfileHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
		Phone       string `json:"phone"`
		Bio         string `json:"bio"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
		return
	}

	displayName := strings.TrimSpace(c.GetString("nama"))
	phone := strings.TrimSpace(req.Phone)
	bio := strings.TrimSpace(req.Bio)
	if len(bio) > 255 {
		bio = bio[:255]
	}

	now := time.Now()
	profile := models.UserProfile{
		Username:    username,
		EmployeeID:  parseEmployeeIDPtr(c.GetString("fk_user")),
		DisplayName: displayName,
		Phone:       phone,
		Bio:         bio,
		UpdatedAt:   now,
	}

	err := config.DBSelada.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "username"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"employee_id", "display_name", "phone", "bio", "updated_at",
		}),
	}).Create(&profile).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan profil"})
		return
	}

	var updated models.UserProfile
	_ = config.DBSelada.Where("username = ?", username).First(&updated).Error

	c.JSON(http.StatusOK, gin.H{
		"message":      "Profil berhasil diperbarui",
		"username":     updated.Username,
		"display_name": updated.DisplayName,
		"phone":        updated.Phone,
		"bio":          updated.Bio,
		"avatar_url":   updated.AvatarURL,
		"updated_at":   updated.UpdatedAt,
	})
}

// UploadAvatarHandler handles POST /api/profile/avatar
func UploadAvatarHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File avatar wajib diunggah"})
		return
	}
	if fileHeader.Size > maxAvatarSizeBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran foto maksimal 2MB"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca file"})
		return
	}
	defer file.Close()

	// Read header bytes to validate real content type
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memvalidasi tipe file"})
		return
	}
	contentType := http.DetectContentType(buf[:n])
	var ext string
	switch contentType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format gambar harus JPG, PNG, atau WebP"})
		return
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses file"})
		return
	}

	// Read image bytes into memory (bounded <= 2MB) for MinIO upload or local fallback
	imgBytes, err := io.ReadAll(io.LimitReader(file, maxAvatarSizeBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca isi file"})
		return
	}
	if int64(len(imgBytes)) > maxAvatarSizeBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran foto maksimal 2MB"})
		return
	}

	// Remove previous avatar file from MinIO and local disk if any
	var existing models.UserProfile
	if err := config.DBSelada.Where("username = ?", username).First(&existing).Error; err == nil {
		if existing.AvatarURL != "" {
			oldName := filepath.Base(strings.TrimPrefix(existing.AvatarURL, "/api/uploads/avatars/"))
			if oldName != "" && oldName != "." && oldName != "/" {
<<<<<<< Updated upstream
				_ = config.DeleteObjectFromMinIO(c.Request.Context(), "avatars/"+oldName)
=======
				_ = config.DeleteObjectFromMinIO(c.Request.Context(), config.BuildMinIOObjectKey("avatars/"+oldName))
				if config.GetMinIORoot() != "" {
					_ = config.DeleteObjectFromMinIO(c.Request.Context(), "avatars/"+oldName)
				}
>>>>>>> Stashed changes
			}
			removeOldAvatarFile(existing.AvatarURL)
		}
	}

	safeUser := safeFilenameRegex.ReplaceAllString(username, "_")
	if safeUser == "" {
		safeUser = "user"
	}
	filename := fmt.Sprintf("%s_%d%s", safeUser, time.Now().UnixNano(), ext)
<<<<<<< Updated upstream
	objectKey := "avatars/" + filename

	// Upload to MinIO under path avatars/<filename>; fallback to local disk if MinIO is unavailable
	if minioErr := config.UploadObjectToMinIO(c.Request.Context(), objectKey, strings.NewReader(string(imgBytes)), int64(len(imgBytes)), contentType); minioErr != nil {
=======
	objectKey := config.BuildMinIOObjectKey("avatars/" + filename)

	// Upload to MinIO under <S3_ROOT>/avatars/<filename>; fallback to local disk if MinIO is unavailable
	if minioErr := config.UploadObjectToMinIO(c.Request.Context(), objectKey, bytes.NewReader(imgBytes), int64(len(imgBytes)), contentType); minioErr != nil {
>>>>>>> Stashed changes
		if err := os.MkdirAll(avatarUploadDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyiapkan direktori upload"})
			return
		}
		dstPath := filepath.Join(avatarUploadDir, filename)
		if writeErr := os.WriteFile(dstPath, imgBytes, 0644); writeErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file avatar"})
			return
		}
	}

	avatarURL := "/api/uploads/avatars/" + filename
	now := time.Now()
	profile := models.UserProfile{
		Username:    username,
		EmployeeID:  parseEmployeeIDPtr(c.GetString("fk_user")),
		DisplayName: c.GetString("nama"),
		AvatarURL:   avatarURL,
		UpdatedAt:   now,
	}

	err = config.DBSelada.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "username"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"employee_id", "avatar_url", "updated_at",
		}),
	}).Create(&profile).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan URL avatar ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Foto profil berhasil diperbarui",
		"avatar_url": avatarURL,
	})
}

// DeleteAvatarHandler handles DELETE /api/profile/avatar
func DeleteAvatarHandler(c *gin.Context) {
	username := normalizeUsername(c.GetString("username"))
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if config.DBSelada == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Selada belum terhubung"})
		return
	}

	var existing models.UserProfile
	if err := config.DBSelada.Where("username = ?", username).First(&existing).Error; err == nil {
		if existing.AvatarURL != "" {
			oldName := filepath.Base(strings.TrimPrefix(existing.AvatarURL, "/api/uploads/avatars/"))
			if oldName != "" && oldName != "." && oldName != "/" {
<<<<<<< Updated upstream
				_ = config.DeleteObjectFromMinIO(c.Request.Context(), "avatars/"+oldName)
=======
				_ = config.DeleteObjectFromMinIO(c.Request.Context(), config.BuildMinIOObjectKey("avatars/"+oldName))
				if config.GetMinIORoot() != "" {
					_ = config.DeleteObjectFromMinIO(c.Request.Context(), "avatars/"+oldName)
				}
>>>>>>> Stashed changes
			}
			removeOldAvatarFile(existing.AvatarURL)
		}
		_ = config.DBSelada.Model(&models.UserProfile{}).
			Where("username = ?", username).
			Updates(map[string]interface{}{
				"avatar_url": "",
				"updated_at": time.Now(),
			}).Error
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Foto profil berhasil dihapus",
		"avatar_url": "",
	})
}

// ServeAvatarHandler handles GET /api/uploads/avatars/:filename
func ServeAvatarHandler(c *gin.Context) {
	filename := filepath.Base(c.Param("filename"))
	if filename == "." || filename == "/" || filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid filename"})
		return
	}

<<<<<<< Updated upstream
	objectKey := "avatars/" + filename
	if obj, info, err := config.GetObjectFromMinIO(c.Request.Context(), objectKey); err == nil {
		defer obj.Close()
		contentType := info.ContentType
		if contentType == "" {
			contentType = "image/jpeg"
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.DataFromReader(http.StatusOK, info.Size, contentType, obj, nil)
		return
=======
	keysToTry := []string{config.BuildMinIOObjectKey("avatars/" + filename)}
	if config.GetMinIORoot() != "" {
		keysToTry = append(keysToTry, "avatars/"+filename)
	}
	for _, objectKey := range keysToTry {
		if obj, info, err := config.GetObjectFromMinIO(c.Request.Context(), objectKey); err == nil {
			defer obj.Close()
			contentType := info.ContentType
			if contentType == "" {
				contentType = "image/jpeg"
			}
			c.Header("Cache-Control", "public, max-age=86400")
			c.DataFromReader(http.StatusOK, info.Size, contentType, obj, nil)
			return
		}
>>>>>>> Stashed changes
	}

	fullPath := filepath.Join(avatarUploadDir, filename)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Avatar tidak ditemukan"})
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.File(fullPath)
}
