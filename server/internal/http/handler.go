package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"toubao/server/internal/model"
	"toubao/server/internal/notify"
	"toubao/server/internal/store"
)

type Handler struct {
	Store     *store.Store
	UploadDir string
	Notifier  *notify.Service
}

type authUser struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Insurer     string `json:"insurer,omitempty"`
}

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordChangeInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type accountCreateInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Insurer     string `json:"insurer"`
	Password    string `json:"password"`
}

type accountUpdateInput struct {
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Insurer     string `json:"insurer"`
	Active      bool   `json:"active"`
}

type accountPasswordInput struct {
	Password string `json:"password"`
}

type insurerCreateInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type insurerUpdateInput struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type policyUpdateInput struct {
	PolicyNo    string  `json:"policyNo"`
	Premium     float64 `json:"premium"`
	PolicyStart string  `json:"policyStart"`
	PolicyEnd   string  `json:"policyEnd"`
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "toubao-server"})
}

type insurerCallbackInput struct {
	ReservationID string  `json:"reservationId"`
	Status        string  `json:"status"`
	Insurer       string  `json:"insurer"`
	Assignee      string  `json:"assignee"`
	Reason        string  `json:"reason"`
	PolicyNo      string  `json:"policyNo"`
	Premium       float64 `json:"premium"`
	PolicyStart   string  `json:"policyStart"`
	PolicyEnd     string  `json:"policyEnd"`
	Event         string  `json:"event"`
}

type authSession struct {
	User      authUser
	ExpiresAt time.Time
}

var (
	sessionMu sync.Mutex
	sessions  = map[string]authSession{}
	authStore *store.Store
)

func SetAuthStore(value *store.Store) {
	authStore = value
}

func (h *Handler) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求数据格式不正确"})
		return
	}
	account, ok := h.Store.FindAccount(strings.TrimSpace(input.Username))
	if !ok || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(input.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}
	token, err := newAuthToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录会话创建失败"})
		return
	}
	user := authUser{Username: strings.TrimSpace(input.Username), DisplayName: account.DisplayName, Role: account.Role, Insurer: account.Insurer}
	sessionMu.Lock()
	sessions[token] = authSession{User: user, ExpiresAt: time.Now().Add(8 * time.Hour)}
	sessionMu.Unlock()
	_ = h.Store.SaveSession(model.Session{Token: token, Username: user.Username, DisplayName: user.DisplayName, Role: user.Role, Insurer: user.Insurer, ExpiresAt: time.Now().Add(8 * time.Hour).Format(time.RFC3339)})
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *Handler) dispatchNotification(event notify.Event) {
	if h.Notifier == nil || event.Channel == "" {
		return
	}
	delivery := h.Notifier.Send(context.Background(), event)
	_, _, _ = h.Store.RecordIntegrationLog(model.IntegrationLog{ReservationID: event.ReservationID, Direction: "notification", Event: event.Title, Status: delivery.Status, Detail: delivery.Channel + " · " + delivery.Detail})
}

func (h *Handler) Logout(c *gin.Context) {
	if token := bearerToken(c); token != "" {
		sessionMu.Lock()
		delete(sessions, token)
		sessionMu.Unlock()
		_ = h.Store.DeleteSession(token)
	}
	c.JSON(http.StatusOK, gin.H{"message": "已退出登录"})
}

func (h *Handler) Me(c *gin.Context) {
	user, ok := currentAuthUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) Accounts(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.ListAccounts())
}

func (h *Handler) CreateAccount(c *gin.Context) {
	var input accountCreateInput
	if err := c.ShouldBindJSON(&input); err != nil || len(strings.TrimSpace(input.Password)) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "账号数据格式不正确，密码至少需要8位"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码处理失败"})
		return
	}
	account := model.Account{Username: input.Username, DisplayName: input.DisplayName, Role: input.Role, Insurer: input.Insurer, PasswordHash: string(hash)}
	if err := h.Store.CreateAccount(account); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.RecordAudit("账号创建", "账号", strings.TrimSpace(input.Username), "创建"+strings.TrimSpace(input.DisplayName)+"（"+input.Role+"）", "协会管理员")
	created, _ := h.Store.FindAccount(strings.TrimSpace(input.Username))
	created.PasswordHash = ""
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) UpdateAccount(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	var input accountUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "账号数据格式不正确"})
		return
	}
	current, _ := currentAuthUser(c)
	if current.Username == username && (!input.Active || input.Role != "admin") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能停用或降级当前登录的管理员账号"})
		return
	}
	updated, err := h.Store.UpdateAccount(username, input.DisplayName, input.Role, input.Insurer, input.Active)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.RecordAudit("账号更新", "账号", username, "账号资料、角色或启用状态已更新", "协会管理员")
	c.JSON(http.StatusOK, updated)
}

func (h *Handler) ResetAccountPassword(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	var input accountPasswordInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码至少需要8位"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码处理失败"})
		return
	}
	if err := h.Store.UpdateAccountPassword(username, string(hash)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.RecordAudit("账号密码重置", "账号", username, "管理员重置账号密码", "协会管理员")
	c.JSON(http.StatusOK, gin.H{"message": "密码已重置"})
}

func (h *Handler) AccessControl(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.Config().Access)
}

func (h *Handler) Insurers(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.ListInsurers())
}

func (h *Handler) CreateInsurer(c *gin.Context) {
	var input insurerCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "保险公司数据格式不正确"})
		return
	}
	item, err := h.Store.CreateInsurer(input.Name, input.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.RecordAudit("保险公司创建", "保险公司", item.Code, "新增"+item.Name, "协会管理员")
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateInsurer(c *gin.Context) {
	var input insurerUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "保险公司数据格式不正确"})
		return
	}
	item, err := h.Store.UpdateInsurer(c.Param("code"), input.Name, input.Enabled)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.RecordAudit("保险公司更新", "保险公司", item.Code, "更新保险公司名称或启用状态", "协会管理员")
	c.JSON(http.StatusOK, item)
}

func (h *Handler) UpdateAccessControl(c *gin.Context) {
	var input model.AccessControlConfig
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "访问控制配置格式不正确"})
		return
	}
	access, err := h.Store.UpdateAccessControl(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, access)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	user, ok := currentAuthUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	var input passwordChangeInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.NewPassword) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码至少需要8位"})
		return
	}
	account, exists := h.Store.FindAccount(user.Username)
	if !exists || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(input.CurrentPassword)) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前密码不正确"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码保存失败"})
		return
	}
	if err := h.Store.UpdateAccountPassword(user.Username, string(hash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码保存失败"})
		return
	}
	if token := bearerToken(c); token != "" {
		sessionMu.Lock()
		delete(sessions, token)
		sessionMu.Unlock()
		_ = h.Store.DeleteSession(token)
	}
	c.JSON(http.StatusOK, gin.H{"message": "密码已更新，请重新登录"})
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		user, ok := currentAuthUser(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			c.Abort()
			return
		}
		if !allowed[user.Role] {
			c.JSON(http.StatusForbidden, gin.H{"error": "当前账号没有权限执行此操作"})
			c.Abort()
			return
		}
		c.Set("authUser", user)
		c.Next()
	}
}

func currentAuthUser(c *gin.Context) (authUser, bool) {
	token := bearerToken(c)
	if token == "" {
		return authUser{}, false
	}
	sessionMu.Lock()
	session, ok := sessions[token]
	if ok && time.Now().After(session.ExpiresAt) {
		delete(sessions, token)
		ok = false
	}
	sessionMu.Unlock()
	if !ok {
		if authStore == nil {
			return authUser{}, false
		}
		persistent, found := authStore.FindSession(token)
		if !found {
			return authUser{}, false
		}
		return authUser{Username: persistent.Username, DisplayName: persistent.DisplayName, Role: persistent.Role, Insurer: persistent.Insurer}, true
	}
	return session.User, true
}

func bearerToken(c *gin.Context) string {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

func newAuthToken() (string, error) {
	var token [24]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(token[:]), nil
}

func (h *Handler) Config(c *gin.Context) {
	config := h.Store.Config()
	names := make([]string, 0, len(config.InsurerCatalog))
	for _, item := range config.InsurerCatalog {
		if item.Enabled {
			names = append(names, item.Name)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"cutoffTime":         config.CutoffTime,
		"annualLimit":        config.AnnualLimit,
		"queryAfterWorkdays": config.QueryAfterWorkdays,
		"insurers":           names,
		"insurerCatalog":     config.InsurerCatalog,
		"vehicleTypes":       config.VehicleTypes,
		"vehicleUses":        config.VehicleUses,
		"holderTypes":        config.HolderTypes,
		"plateTypes":         config.PlateTypes,
		"sources":            config.Sources,
		"access":             config.Access,
	})
}

func (h *Handler) UpdateConfig(c *gin.Context) {
	var config model.SystemConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求数据格式不正确"})
		return
	}
	updated, err := h.Store.UpdateConfig(config)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *Handler) Stats(c *gin.Context) { c.JSON(http.StatusOK, h.Store.Stats()) }
func (h *Handler) Notifications(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.Notices(c.Query("read"), strings.TrimSpace(c.Query("type"))))
}

func (h *Handler) AuditLogs(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.AuditLogs(strings.TrimSpace(c.Query("action")), strings.TrimSpace(c.Query("targetType")), strings.TrimSpace(c.Query("keyword"))))
}

func (h *Handler) Reports(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.Reports())
}

func (h *Handler) IntegrationLogs(c *gin.Context) {
	insurer := strings.TrimSpace(c.Query("insurer"))
	if user, ok := currentAuthUser(c); ok && user.Role == "insurer" {
		insurer = user.Insurer
	}
	c.JSON(http.StatusOK, h.Store.IntegrationLogs(insurer, strings.TrimSpace(c.Query("reservationId"))))
}

func (h *Handler) IntegrationConfig(c *gin.Context) {
	items := h.Store.ListInsurers()
	result := make([]gin.H, 0, len(items))
	for _, item := range items {
		result = append(result, gin.H{"insurer": item.Name, "code": item.Code, "mode": "manual", "endpoint": "", "enabled": false, "catalogEnabled": item.Enabled})
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) InsurerCallback(c *gin.Context) {
	var input insurerCallbackInput
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.ReservationID) == "" || strings.TrimSpace(input.Status) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "回传数据不完整"})
		return
	}
	item, ok := h.Store.Get(input.ReservationID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	if input.Insurer != "" && item.Insurer != input.Insurer {
		c.JSON(http.StatusBadRequest, gin.H{"error": "回传保险公司与工单不一致"})
		return
	}
	event := strings.TrimSpace(input.Event)
	if event == "" {
		event = "承保结果回传"
	}
	key := strings.TrimSpace(c.GetHeader("X-Idempotency-Key"))
	log, duplicate, err := h.Store.RecordIntegrationLog(model.IntegrationLog{ReservationID: input.ReservationID, Insurer: item.Insurer, Direction: "inbound", Event: event, Status: "received", IdempotencyKey: key, Detail: "收到保险公司回传"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "接口日志保存失败"})
		return
	}
	if duplicate {
		c.JSON(http.StatusOK, gin.H{"duplicate": true, "log": log})
		return
	}
	_, err = h.Store.UpdateAs(input.ReservationID, model.StatusUpdate{Status: input.Status, Insurer: item.Insurer, Assignee: input.Assignee, Reason: input.Reason, PolicyNo: input.PolicyNo, Premium: input.Premium, PolicyStart: input.PolicyStart, PolicyEnd: input.PolicyEnd}, "保险公司接口")
	if err != nil {
		_, _, _ = h.Store.RecordIntegrationLog(model.IntegrationLog{ReservationID: input.ReservationID, Insurer: item.Insurer, Direction: "inbound", Event: event, Status: "failed", IdempotencyKey: key + ":failed", Detail: err.Error()})
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, _, _ = h.Store.RecordIntegrationLog(model.IntegrationLog{ReservationID: input.ReservationID, Insurer: item.Insurer, Direction: "inbound", Event: event, Status: "applied", IdempotencyKey: key + ":applied", Detail: "承保结果已写入工单"})
	c.JSON(http.StatusOK, gin.H{"message": "回传已接收", "reservationId": input.ReservationID})
}

func (h *Handler) UpdateRenewalFollowUp(c *gin.Context) {
	var input model.RenewalFollowUpInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求数据格式不正确"})
		return
	}
	item, err := h.Store.UpdateRenewalFollowUp(c.Param("id"), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
	h.dispatchNotification(notify.Event{Channel: "wecom", Title: "续保跟进更新", Detail: "预约 " + item.ID + " 续保跟进状态已更新", ReservationID: item.ID, Phone: item.Phone})
}

func (h *Handler) MarkNoticeRead(c *gin.Context) {
	notice, ok, err := h.Store.MarkNoticeRead(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "通知状态保存失败"})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "通知不存在"})
		return
	}
	c.JSON(http.StatusOK, notice)
}

func (h *Handler) MarkAllNoticesRead(c *gin.Context) {
	if err := h.Store.MarkAllNoticesRead(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "通知状态保存失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "全部通知已标记为已读"})
}

func (h *Handler) Renewals(c *gin.Context) {
	c.JSON(http.StatusOK, h.Store.Renewals(c.Query("insurer"), strings.TrimSpace(c.Query("keyword")), c.Query("level")))
}

func (h *Handler) List(c *gin.Context) {
	insurer := c.Query("insurer")
	if user, ok := currentAuthUser(c); ok && user.Role == "insurer" {
		insurer = user.Insurer
	}
	c.JSON(http.StatusOK, h.Store.List(c.Query("status"), insurer, strings.TrimSpace(c.Query("keyword"))))
}

func (h *Handler) Create(c *gin.Context) {
	var input model.ReservationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求数据格式不正确"})
		return
	}
	item, err := h.Store.Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
	h.dispatchNotification(notify.Event{Channel: "sms", Title: "预约提交", Detail: "预约 " + item.ID + " 已提交", ReservationID: item.ID, Phone: item.Phone})
}

func (h *Handler) Detail(c *gin.Context) {
	item, ok := h.Store.Get(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	if user, loggedIn := currentAuthUser(c); loggedIn && user.Role == "insurer" && item.Insurer != user.Insurer {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Query(c *gin.Context) {
	id := strings.TrimSpace(c.Query("reservationId"))
	phone := strings.TrimSpace(c.Query("phone"))
	if id == "" || phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入预约编号和投保人手机号"})
		return
	}
	item, ok := h.Store.Query(id, phone)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约编号或手机号不匹配"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Update(c *gin.Context) {
	var update model.StatusUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求数据格式不正确"})
		return
	}
	user, loggedIn := currentAuthUser(c)
	if loggedIn && !canUpdateStatus(user.Role, update.Status) {
		c.JSON(http.StatusForbidden, gin.H{"error": "当前角色不能执行该工单动作"})
		return
	}
	if loggedIn && user.Role == "insurer" {
		item, ok := h.Store.Get(c.Param("id"))
		if !ok || item.Insurer != user.Insurer {
			c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
			return
		}
		update.Insurer = user.Insurer
	}
	actor := "当前操作员"
	if user, ok := currentAuthUser(c); ok {
		actor = user.DisplayName
	}
	item, err := h.Store.UpdateAs(c.Param("id"), update, actor)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
	h.dispatchNotification(notify.Event{Channel: "wecom", Title: "工单状态更新", Detail: "预约 " + item.ID + " 状态更新为" + item.Status, ReservationID: item.ID, Phone: item.Phone})
}

func (h *Handler) UpdatePolicy(c *gin.Context) {
	var input policyUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "承保信息格式不正确"})
		return
	}
	user, _ := currentAuthUser(c)
	item, ok := h.Store.Get(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	if user.Role == "insurer" && item.Insurer != user.Insurer {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	updated, err := h.Store.UpdatePolicy(c.Param("id"), input.PolicyNo, input.Premium, input.PolicyStart, input.PolicyEnd, user.DisplayName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

func canUpdateStatus(role, status string) bool {
	switch role {
	case "admin":
		return true
	case "reviewer":
		return map[string]bool{"待补充资料": true, "审核通过待分派": true, "人工复核": true, "不予承保": true, "已关闭": true}[status]
	case "dispatcher":
		return map[string]bool{"已分派待处理": true, "挂起": true, "人工复核": true, "申诉中": true, "已关闭": true}[status]
	case "insurer":
		return map[string]bool{"保险公司处理中": true, "承保成功": true, "不予承保": true, "待补充资料": true}[status]
	default:
		return false
	}
}

func (h *Handler) Backup(c *gin.Context) {
	b, err := h.Store.ExportSnapshot()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "备份导出失败"})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="toubao-backup.json"`)
	c.Data(http.StatusOK, "application/json; charset=utf-8", b)
}

func (h *Handler) Restore(c *gin.Context) {
	if c.GetHeader("X-Restore-Confirm") != "true" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "恢复操作需要显式确认"})
		return
	}
	payload, err := io.ReadAll(io.LimitReader(c.Request.Body, 50*1024*1024))
	if err != nil || len(payload) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未读取到备份文件"})
		return
	}
	if err := h.Store.RestoreSnapshot(payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "系统备份已恢复，请重新登录并刷新页面"})
}

func (h *Handler) Remind(c *gin.Context) {
	actor := "当前操作员"
	if user, ok := currentAuthUser(c); ok {
		actor = user.DisplayName
	}
	item, err := h.Store.Remind(c.Param("id"), actor)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
	h.dispatchNotification(notify.Event{Channel: "wecom", Title: "人工催办", Detail: "已对预约 " + item.ID + " 执行人工催办", ReservationID: item.ID, Phone: item.Phone})
}

func (h *Handler) Upload(c *gin.Context) {
	documents, err := h.saveUploadedDocuments(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"documents": documents})
}

func (h *Handler) AddDocuments(c *gin.Context) {
	existing, ok := h.Store.Get(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "预约记录不存在"})
		return
	}
	if existing.Status != "待补充资料" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前工单无需补充材料"})
		return
	}
	documents, err := h.saveUploadedDocuments(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Store.AppendDocuments(c.Param("id"), documents)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) saveUploadedDocuments(c *gin.Context) ([]model.Document, error) {
	if h.UploadDir == "" {
		return nil, errors.New("上传目录未配置")
	}
	form, err := c.MultipartForm()
	if err != nil || form == nil || len(form.File["files"]) == 0 {
		return nil, errors.New("请选择要上传的材料")
	}
	const maxSize int64 = 10 * 1024 * 1024
	allowed := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".pdf": "application/pdf"}
	if err := os.MkdirAll(h.UploadDir, 0755); err != nil {
		return nil, errors.New("无法创建上传目录")
	}
	kind := strings.TrimSpace(c.PostForm("kind"))
	result := make([]model.Document, 0, len(form.File["files"]))
	for _, header := range form.File["files"] {
		if header.Size > maxSize {
			return nil, fmt.Errorf("文件 %s 超过10MB限制", header.Filename)
		}
		ext := strings.ToLower(filepath.Ext(header.Filename))
		contentType, ok := allowed[ext]
		if !ok {
			return nil, errors.New("仅支持 JPG、PNG、PDF 文件")
		}
		file, err := header.Open()
		if err != nil {
			return nil, errors.New("无法读取上传文件")
		}
		name := safeUploadName(ext)
		destination := filepath.Join(h.UploadDir, name)
		output, err := os.Create(destination)
		if err == nil {
			_, err = io.Copy(output, file)
		}
		_ = output.Close()
		_ = file.Close()
		if err != nil {
			_ = os.Remove(destination)
			return nil, errors.New("保存上传文件失败")
		}
		result = append(result, model.Document{Name: filepath.Base(header.Filename), Kind: kind, UploadedAt: time.Now().Format("2006-01-02 15:04"), URL: "/api/uploads/" + name, Size: header.Size, ContentType: contentType})
	}
	return result, nil
}

func safeUploadName(ext string) string {
	var token [12]byte
	if _, err := rand.Read(token[:]); err != nil {
		return fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	}
	return hex.EncodeToString(token[:]) + ext
}
