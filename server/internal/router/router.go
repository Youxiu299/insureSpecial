package router

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"toubao/server/internal/http"
)

func New(handler *httpapi.Handler) *gin.Engine {
	r := gin.Default()
	if handler.UploadDir != "" {
		r.Static("/uploads", handler.UploadDir)
	}
	allowedOrigins := configuredOrigins()
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" || allowedOrigins["*"] {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "null")
		}
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Idempotency-Key")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PATCH,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	api := r.Group("/api")
	api.GET("/health", handler.Health)
	api.POST("/auth/login", handler.Login)
	api.POST("/auth/logout", handler.Logout)
	api.GET("/auth/me", handler.Me)
	api.PATCH("/auth/password", handler.ChangePassword)
	api.GET("/config", handler.Config)
	api.PATCH("/config", httpapi.RequireRoles("admin"), handler.UpdateConfig)
	api.GET("/access-control", httpapi.RequireRoles("admin"), handler.AccessControl)
	api.PATCH("/access-control", httpapi.RequireRoles("admin"), handler.UpdateAccessControl)
	api.POST("/insurers", httpapi.RequireRoles("admin"), handler.CreateInsurer)
	api.PATCH("/insurers/:code", httpapi.RequireRoles("admin"), handler.UpdateInsurer)
	api.GET("/accounts", httpapi.RequireRoles("admin"), handler.Accounts)
	api.POST("/accounts", httpapi.RequireRoles("admin"), handler.CreateAccount)
	api.PATCH("/accounts/:username", httpapi.RequireRoles("admin"), handler.UpdateAccount)
	api.POST("/accounts/:username/password", httpapi.RequireRoles("admin"), handler.ResetAccountPassword)
	api.GET("/insurers", handler.Insurers)
	api.GET("/stats", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.Stats)
	api.GET("/notifications", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.Notifications)
	api.GET("/notices", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.Notifications)
	api.GET("/audit-logs", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.AuditLogs)
	api.GET("/reports/overview", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.Reports)
	api.GET("/system/backup", httpapi.RequireRoles("admin"), handler.Backup)
	api.POST("/system/restore", httpapi.RequireRoles("admin"), handler.Restore)
	api.POST("/reservations/:id/remind", httpapi.RequireRoles("admin", "dispatcher"), handler.Remind)
	api.GET("/integrations/insurers", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.IntegrationConfig)
	api.GET("/integrations/logs", httpapi.RequireRoles("admin", "reviewer", "dispatcher", "insurer"), handler.IntegrationLogs)
	api.POST("/integrations/:insurer/callback", handler.InsurerCallback)
	api.PATCH("/notices/read-all", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.MarkAllNoticesRead)
	api.PATCH("/notices/:id/read", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.MarkNoticeRead)
	api.GET("/renewals", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.Renewals)
	api.PATCH("/renewals/:id/follow-up", httpapi.RequireRoles("admin", "reviewer", "dispatcher"), handler.UpdateRenewalFollowUp)
	api.GET("/reservations", httpapi.RequireRoles("admin", "reviewer", "dispatcher", "insurer"), handler.List)
	api.GET("/reservations/query", handler.Query)
	api.POST("/reservations", handler.Create)
	api.POST("/uploads", handler.Upload)
	api.POST("/reservations/:id/documents", handler.AddDocuments)
	if handler.UploadDir != "" {
		api.Static("/uploads", handler.UploadDir)
	}
	api.GET("/reservations/:id", handler.Detail)
	api.PATCH("/reservations/:id", httpapi.RequireRoles("admin", "reviewer", "dispatcher", "insurer"), handler.Update)
	api.PATCH("/reservations/:id/policy", httpapi.RequireRoles("admin", "insurer"), handler.UpdatePolicy)
	return r
}

func configuredOrigins() map[string]bool {
	value := strings.TrimSpace(os.Getenv("TOUBAO_CORS_ORIGINS"))
	if value == "" {
		return map[string]bool{"*": true}
	}
	result := make(map[string]bool)
	for _, origin := range strings.Split(value, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			result[origin] = true
		}
	}
	if len(result) == 0 {
		result["*"] = true
	}
	return result
}
