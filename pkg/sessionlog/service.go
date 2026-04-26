package sessionlog

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

const defaultMaxBodyBytes = 60000

var (
	dbMu sync.RWMutex
	db   *gorm.DB
)

func SetDB(database *gorm.DB) error {
	dbMu.Lock()
	defer dbMu.Unlock()
	db = database
	return nil
}

func getDB() (*gorm.DB, error) {
	dbMu.RLock()
	defer dbMu.RUnlock()
	if db == nil {
		return nil, errors.New("sessionlog database is not initialized")
	}
	return db, nil
}

func AutoMigrate() error {
	database, err := getDB()
	if err != nil {
		return err
	}
	return database.AutoMigrate(&CaptureTarget{}, &RequestLog{})
}

type SetTargetParams struct {
	UserID       int   `json:"user_id"`
	Enabled      bool  `json:"enabled"`
	MaxBodyBytes int   `json:"max_body_bytes"`
	ExpiresAt    int64 `json:"expires_at"`
	CreatedBy    int   `json:"created_by"`
}

func SetTarget(params SetTargetParams) error {
	if params.UserID <= 0 {
		return errors.New("user_id is required")
	}
	database, err := getDB()
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	target := CaptureTarget{
		UserID:       params.UserID,
		Enabled:      params.Enabled,
		MaxBodyBytes: normalizeMaxBodyBytes(params.MaxBodyBytes),
		ExpiresAt:    params.ExpiresAt,
		CreatedBy:    params.CreatedBy,
		UpdatedAt:    now,
	}
	return database.Where("user_id = ?", params.UserID).Assign(target).FirstOrCreate(&target, CaptureTarget{
		UserID:    params.UserID,
		CreatedAt: now,
	}).Error
}

func DeleteTarget(userID int) error {
	if userID <= 0 {
		return errors.New("user_id is required")
	}
	database, err := getDB()
	if err != nil {
		return err
	}
	return database.Where("user_id = ?", userID).Delete(&CaptureTarget{}).Error
}

func IsEnabled(userID int) (bool, error) {
	target, err := GetTarget(userID)
	if err != nil {
		return false, err
	}
	return target != nil && target.Enabled && !targetExpired(target), nil
}

func GetTarget(userID int) (*CaptureTarget, error) {
	if userID <= 0 {
		return nil, nil
	}
	database, err := getDB()
	if err != nil {
		return nil, err
	}
	var target CaptureTarget
	err = database.Where("user_id = ?", userID).First(&target).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &target, nil
}

func ListTargets() ([]CaptureTarget, error) {
	database, err := getDB()
	if err != nil {
		return nil, err
	}
	var targets []CaptureTarget
	err = database.Order("updated_at desc").Find(&targets).Error
	return targets, err
}

type CaptureRequestParams struct {
	RequestID   string
	UserID      int
	Username    string
	TokenID     int
	TokenName   string
	Method      string
	Path        string
	RelayFormat string
	ModelName   string
	ChannelID   int
	Group       string
	IsStream    bool
	ContentType string
	Body        []byte
	CapturedAt  time.Time
}

func CaptureRequest(params CaptureRequestParams) error {
	target, err := GetTarget(params.UserID)
	if err != nil {
		return err
	}
	if target == nil || !target.Enabled || targetExpired(target) {
		return nil
	}
	database, err := getDB()
	if err != nil {
		return err
	}
	capturedAt := params.CapturedAt
	if capturedAt.IsZero() {
		capturedAt = time.Now()
	}
	body, truncated := truncateBody(params.Body, target.MaxBodyBytes)
	bodyHash := sha256.Sum256(params.Body)
	log := RequestLog{
		RequestID:         strings.TrimSpace(params.RequestID),
		UserID:            params.UserID,
		Username:          params.Username,
		TokenID:           params.TokenID,
		TokenName:         params.TokenName,
		Method:            params.Method,
		Path:              params.Path,
		RelayFormat:       params.RelayFormat,
		ModelName:         params.ModelName,
		ChannelID:         params.ChannelID,
		Group:             params.Group,
		IsStream:          params.IsStream,
		ContentType:       params.ContentType,
		RequestBody:       string(body),
		RequestBodySize:   int64(len(params.Body)),
		RequestBodySha256: hex.EncodeToString(bodyHash[:]),
		Truncated:         truncated,
		CapturedAt:        capturedAt.Unix(),
	}
	return database.Create(&log).Error
}

type ListRequestLogsParams struct {
	UserID         int
	Username       string
	RequestID      string
	ModelName      string
	Path           string
	StartTimestamp int64
	EndTimestamp   int64
	Page           int
	PageSize       int
}

func ListRequestLogs(params ListRequestLogsParams) ([]RequestLog, int64, error) {
	database, err := getDB()
	if err != nil {
		return nil, 0, err
	}
	tx := database.Model(&RequestLog{})
	if params.UserID > 0 {
		tx = tx.Where("user_id = ?", params.UserID)
	}
	if params.Username != "" {
		tx = tx.Where("username = ?", params.Username)
	}
	if params.RequestID != "" {
		tx = tx.Where("request_id = ?", params.RequestID)
	}
	if params.ModelName != "" {
		tx = tx.Where("model_name LIKE ?", "%"+params.ModelName+"%")
	}
	if params.Path != "" {
		tx = tx.Where("path LIKE ?", "%"+params.Path+"%")
	}
	if params.StartTimestamp > 0 {
		tx = tx.Where("captured_at >= ?", params.StartTimestamp)
	}
	if params.EndTimestamp > 0 {
		tx = tx.Where("captured_at <= ?", params.EndTimestamp)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(params.Page, params.PageSize)
	var logs []RequestLog
	err = tx.Order("id desc").Limit(pageSize).Offset((page - 1) * pageSize).Find(&logs).Error
	return logs, total, err
}

func GetRequestLog(id int) (*RequestLog, error) {
	if id <= 0 {
		return nil, errors.New("id is required")
	}
	database, err := getDB()
	if err != nil {
		return nil, err
	}
	var log RequestLog
	err = database.First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func DeleteRequestLogs(olderThan int64) (int64, error) {
	database, err := getDB()
	if err != nil {
		return 0, err
	}
	tx := database.Model(&RequestLog{})
	if olderThan > 0 {
		tx = tx.Where("captured_at < ?", olderThan)
	}
	res := tx.Delete(&RequestLog{})
	return res.RowsAffected, res.Error
}

func targetExpired(target *CaptureTarget) bool {
	return target.ExpiresAt > 0 && target.ExpiresAt < time.Now().Unix()
}

func normalizeMaxBodyBytes(maxBodyBytes int) int {
	if maxBodyBytes <= 0 || maxBodyBytes > defaultMaxBodyBytes {
		return defaultMaxBodyBytes
	}
	return maxBodyBytes
}

func truncateBody(body []byte, maxBodyBytes int) ([]byte, bool) {
	limit := normalizeMaxBodyBytes(maxBodyBytes)
	if len(body) <= limit {
		return body, false
	}
	return body[:limit], true
}

func normalizePage(page int, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
