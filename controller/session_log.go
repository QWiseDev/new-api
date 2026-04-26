package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/sessionlog"

	"github.com/gin-gonic/gin"
)

type updateSessionLogTargetRequest struct {
	Enabled      bool  `json:"enabled"`
	MaxBodyBytes int   `json:"max_body_bytes"`
	ExpiresAt    int64 `json:"expires_at"`
}

func GetSessionLogTargets(c *gin.Context) {
	targets, err := sessionlog.ListTargets()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if c.GetInt("role") != common.RoleRootUser {
		visible := make([]sessionlog.CaptureTarget, 0, len(targets))
		for _, target := range targets {
			if canManageSessionLogTarget(c, target.UserID) {
				visible = append(visible, target)
			}
		}
		targets = visible
	}
	common.ApiSuccess(c, targets)
}

func UpdateSessionLogTarget(c *gin.Context) {
	userId, err := strconv.Atoi(c.Param("id"))
	if err != nil || userId <= 0 {
		common.ApiError(c, fmt.Errorf("invalid user id"))
		return
	}
	if !canManageSessionLogTarget(c, userId) {
		common.ApiError(c, fmt.Errorf("无权操作该用户"))
		return
	}
	var req updateSessionLogTargetRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	adminId := c.GetInt("id")
	if err := sessionlog.SetTarget(sessionlog.SetTargetParams{
		UserID:       userId,
		Enabled:      req.Enabled,
		MaxBodyBytes: req.MaxBodyBytes,
		ExpiresAt:    req.ExpiresAt,
		CreatedBy:    adminId,
	}); err != nil {
		common.ApiError(c, err)
		return
	}
	action := "关闭"
	if req.Enabled {
		action = "开启"
	}
	model.RecordLogWithAdminInfo(adminId, model.LogTypeManage, fmt.Sprintf("%s用户入参采集：user_id=%d", action, userId), map[string]interface{}{
		"target_user_id": userId,
		"enabled":        req.Enabled,
		"max_body_bytes": req.MaxBodyBytes,
		"expires_at":     req.ExpiresAt,
	})
	common.ApiSuccess(c, nil)
}

func DeleteSessionLogTarget(c *gin.Context) {
	userId, err := strconv.Atoi(c.Param("id"))
	if err != nil || userId <= 0 {
		common.ApiError(c, fmt.Errorf("invalid user id"))
		return
	}
	if !canManageSessionLogTarget(c, userId) {
		common.ApiError(c, fmt.Errorf("无权操作该用户"))
		return
	}
	if err := sessionlog.DeleteTarget(userId); err != nil {
		common.ApiError(c, err)
		return
	}
	adminId := c.GetInt("id")
	model.RecordLogWithAdminInfo(adminId, model.LogTypeManage, fmt.Sprintf("删除用户入参采集配置：user_id=%d", userId), map[string]interface{}{
		"target_user_id": userId,
	})
	common.ApiSuccess(c, nil)
}

func GetSessionRequestLogs(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	userId, _ := strconv.Atoi(c.Query("user_id"))
	if userId > 0 && !canManageSessionLogTarget(c, userId) {
		common.ApiError(c, fmt.Errorf("无权查看该用户日志"))
		return
	}
	if userId == 0 && c.GetInt("role") != common.RoleRootUser {
		common.ApiError(c, fmt.Errorf("请指定可管理的用户 ID"))
		return
	}
	startTimestamp, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	endTimestamp, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	logs, total, err := sessionlog.ListRequestLogs(sessionlog.ListRequestLogsParams{
		UserID:         userId,
		Username:       c.Query("username"),
		RequestID:      c.Query("request_id"),
		ModelName:      c.Query("model_name"),
		Path:           c.Query("path"),
		StartTimestamp: startTimestamp,
		EndTimestamp:   endTimestamp,
		Page:           pageInfo.GetPage(),
		PageSize:       pageInfo.GetPageSize(),
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(logs)
	common.ApiSuccess(c, pageInfo)
}

func GetSessionRequestLog(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiError(c, fmt.Errorf("invalid log id"))
		return
	}
	log, err := sessionlog.GetRequestLog(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !canManageSessionLogTarget(c, log.UserID) {
		common.ApiError(c, fmt.Errorf("无权查看该用户日志"))
		return
	}
	adminId := c.GetInt("id")
	model.RecordLogWithAdminInfo(adminId, model.LogTypeManage, fmt.Sprintf("查看用户入参采集日志：log_id=%d user_id=%d", id, log.UserID), map[string]interface{}{
		"target_user_id": log.UserID,
		"request_id":     log.RequestID,
		"session_log_id": id,
	})
	common.ApiSuccess(c, log)
}

func DeleteSessionRequestLogs(c *gin.Context) {
	if c.GetInt("role") != common.RoleRootUser {
		common.ApiError(c, fmt.Errorf("只有超级管理员可以清理入参采集日志"))
		return
	}
	olderThan, _ := strconv.ParseInt(c.Query("older_than"), 10, 64)
	count, err := sessionlog.DeleteRequestLogs(olderThan)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	adminId := c.GetInt("id")
	model.RecordLogWithAdminInfo(adminId, model.LogTypeManage, "清理用户入参采集日志", map[string]interface{}{
		"older_than": olderThan,
		"count":      count,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    count,
	})
}

func canManageSessionLogTarget(c *gin.Context, userId int) bool {
	user, err := model.GetUserById(userId, false)
	if err != nil {
		return false
	}
	myRole := c.GetInt("role")
	return myRole > user.Role || myRole == common.RoleRootUser
}
