package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
	"toubao/server/internal/model"
)

const (
	dateTimeLayout = "2006-01-02 15:04"
	dateLayout     = "2006-01-02"
)

var allowedStatuses = map[string]bool{
	"待审核": true, "待补充资料": true, "审核通过待分派": true,
	"已分派待处理": true, "保险公司处理中": true, "承保成功": true,
	"不予承保": true, "挂起": true, "人工复核": true, "申诉中": true,
	"已关闭": true, "已作废": true,
}

type Store struct {
	mu                sync.Mutex
	reservations      []model.Reservation
	notices           []model.Notice
	auditLogs         []model.AuditLog
	integrationLogs   []model.IntegrationLog
	accounts          []model.Account
	sessions          []model.Session
	nextID            int
	nextAuditID       int
	nextIntegrationID int
	dataPath          string
	db                *sql.DB
	config            model.SystemConfig
}

func New(path string) *Store {
	store := &Store{dataPath: path, config: defaultConfig()}
	if strings.HasSuffix(strings.ToLower(path), ".db") {
		if db, err := sql.Open("sqlite", path); err == nil {
			store.db = db
			if err := store.initSQLite(); err == nil {
				if err := store.load(); err == nil {
					store.ensureAccounts()
					return store
				}
				legacyPaths := []string{filepath.Join(filepath.Dir(path), "state.json"), strings.TrimSuffix(path, filepath.Ext(path)) + ".json"}
				for _, legacyPath := range legacyPaths {
					if legacy, err := os.ReadFile(legacyPath); err == nil && store.loadBytes(legacy) == nil {
						_ = store.persistLocked()
						store.ensureAccounts()
						return store
					}
				}
				store.reservations = seedReservations()
				store.nextID = 4
				store.nextAuditID = 1
				store.nextIntegrationID = 1
				store.backfillAuditLogsLocked()
				_ = store.persistLocked()
				store.ensureAccounts()
				return store
			}
			_ = db.Close()
			store.db = nil
		}
	}
	if err := store.load(); err != nil {
		store.reservations = seedReservations()
		store.nextID = 4
		store.nextAuditID = 1
		store.nextIntegrationID = 1
		store.backfillAuditLogsLocked()
		_ = store.persistLocked()
	}
	store.ensureAccounts()
	return store
}

func (s *Store) initSQLite() error {
	if s.db == nil {
		return errors.New("sqlite未初始化")
	}
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY); CREATE TABLE IF NOT EXISTS app_state (id INTEGER PRIMARY KEY CHECK (id = 1), payload BLOB NOT NULL, updated_at TEXT NOT NULL); INSERT OR IGNORE INTO schema_migrations(version) VALUES (1);`)
	return err
}

func defaultConfig() model.SystemConfig {
	return model.SystemConfig{
		CutoffTime:         "16:00",
		AnnualLimit:        3,
		QueryAfterWorkdays: 2,
		VehicleTypes:       []string{"客车", "货车", "摩托车", "其他类型"},
		VehicleUses:        []string{"营运车辆", "非营运车辆"},
		HolderTypes:        []string{"个人投保", "单位投保"},
		PlateTypes:         []string{"粤T", "非粤T"},
		Sources:            []string{"保险公司门店工作人员引导", "中山市保险行业协会宣传材料", "中山市保险行业协会公众号", "亲友或同行推荐介绍", "其他"},
		Access:             defaultAccessControl(),
		InsurerCatalog:     defaultInsurerCatalog(),
	}
}

func defaultInsurerCatalog() []model.InsurerConfig {
	now := time.Now().Format(dateTimeLayout)
	return []model.InsurerConfig{
		{Name: "中国人民财产保险", Code: "PIC", Enabled: true, CreatedAt: now, UpdatedAt: now},
		{Name: "中国平安财产保险", Code: "PAIC", Enabled: true, CreatedAt: now, UpdatedAt: now},
		{Name: "中国太平洋财产保险", Code: "CPIC", Enabled: true, CreatedAt: now, UpdatedAt: now},
	}
}

func defaultAccessControl() model.AccessControlConfig {
	menus := []model.MenuConfig{
		{Key: "dashboard", Label: "业务总览", Path: "/dashboard", Enabled: true},
		{Key: "reservations", Label: "预约工单", Path: "/reservations", Enabled: true},
		{Key: "dispatch", Label: "分派管理", Path: "/dispatch", Enabled: true},
		{Key: "insurers", Label: "保险公司", Path: "/insurers", Enabled: true},
		{Key: "renewals", Label: "续保台账", Path: "/renewals", Enabled: true},
		{Key: "notifications", Label: "通知中心", Path: "/notifications", Enabled: true},
		{Key: "audit-logs", Label: "操作审计", Path: "/audit-logs", Enabled: true},
		{Key: "reports", Label: "运营报表", Path: "/reports", Enabled: true},
		{Key: "settings", Label: "系统规则", Path: "/settings", Enabled: true},
		{Key: "access-control", Label: "账号与权限", Path: "/access-control", Enabled: true},
	}
	all := []string{"dashboard", "reservations", "dispatch", "insurers", "renewals", "notifications", "audit-logs", "reports", "settings", "access-control"}
	return model.AccessControlConfig{Menus: menus, Roles: []model.RoleConfig{
		{Key: "admin", Label: "协会管理员", Permissions: all},
		{Key: "reviewer", Label: "协会审核员", Permissions: []string{"dashboard", "reservations", "renewals", "notifications", "audit-logs", "reports", "settings"}},
		{Key: "dispatcher", Label: "协会调度员", Permissions: []string{"dashboard", "reservations", "dispatch", "insurers", "renewals", "notifications", "audit-logs", "reports", "settings"}},
		{Key: "insurer", Label: "保险公司经办人", Permissions: []string{}},
	}}
}

var defaultAccounts = []struct {
	Username, Password, DisplayName, Role, Insurer string
}{
	{"admin", "admin123", "协会管理员", "admin", ""},
	{"reviewer", "reviewer123", "协会审核员", "reviewer", ""},
	{"dispatcher", "dispatcher123", "协会调度员", "dispatcher", ""},
	{"pic", "pic123", "人保经办人", "insurer", "中国人民财产保险"},
	{"pingan", "pingan123", "平安经办人", "insurer", "中国平安财产保险"},
	{"cpic", "cpic123", "太保经办人", "insurer", "中国太平洋财产保险"},
}

func (s *Store) ensureAccounts() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Format(dateTimeLayout)
	changed := false
	for _, seed := range defaultAccounts {
		found := -1
		for index := range s.accounts {
			if s.accounts[index].Username == seed.Username {
				found = index
				break
			}
		}
		if found >= 0 {
			// 兼容早期 JSON 数据中没有 bcrypt 哈希的账号，避免迁移后所有账号都无法登录。
			if _, err := bcrypt.Cost([]byte(s.accounts[found].PasswordHash)); err == nil {
				continue
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(seed.Password), bcrypt.DefaultCost)
			if err != nil {
				continue
			}
			s.accounts[found].PasswordHash = string(hash)
			s.accounts[found].Active = true
			s.accounts[found].UpdatedAt = now
			changed = true
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(seed.Password), bcrypt.DefaultCost)
		if err != nil {
			continue
		}
		s.accounts = append(s.accounts, model.Account{Username: seed.Username, DisplayName: seed.DisplayName, Role: seed.Role, Insurer: seed.Insurer, PasswordHash: string(hash), Active: true, CreatedAt: now, UpdatedAt: now})
		changed = true
	}
	if changed {
		_ = s.persistLocked()
	}
}

func (s *Store) FindAccount(username string) (model.Account, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, account := range s.accounts {
		if account.Active && account.Username == strings.TrimSpace(username) {
			return account, true
		}
	}
	return model.Account{}, false
}

func (s *Store) ListAccounts() []model.Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	accounts := make([]model.Account, len(s.accounts))
	copy(accounts, s.accounts)
	for index := range accounts {
		accounts[index].PasswordHash = ""
	}
	return accounts
}

func (s *Store) CreateAccount(account model.Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	username := strings.TrimSpace(account.Username)
	if username == "" || strings.TrimSpace(account.DisplayName) == "" || account.PasswordHash == "" {
		return errors.New("账号、显示名称和密码不能为空")
	}
	if !validRole(account.Role) {
		return errors.New("账号角色无效")
	}
	for _, item := range s.accounts {
		if item.Username == username {
			return errors.New("账号已存在")
		}
	}
	if account.Role != "insurer" {
		account.Insurer = ""
	}
	if account.Role == "insurer" && strings.TrimSpace(account.Insurer) == "" {
		return errors.New("保险公司经办人必须选择保险公司")
	}
	now := time.Now().Format(dateTimeLayout)
	account.Username = username
	account.DisplayName = strings.TrimSpace(account.DisplayName)
	account.Active = true
	account.CreatedAt = now
	account.UpdatedAt = now
	s.accounts = append(s.accounts, account)
	return s.persistLocked()
}

func (s *Store) UpdateAccount(username string, displayName, role, insurer string, active bool) (model.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validRole(role) {
		return model.Account{}, errors.New("账号角色无效")
	}
	for index := range s.accounts {
		if s.accounts[index].Username != strings.TrimSpace(username) {
			continue
		}
		if strings.TrimSpace(displayName) == "" {
			return model.Account{}, errors.New("显示名称不能为空")
		}
		if role == "insurer" && strings.TrimSpace(insurer) == "" {
			return model.Account{}, errors.New("保险公司经办人必须选择保险公司")
		}
		if role != "insurer" {
			insurer = ""
		}
		s.accounts[index].DisplayName = strings.TrimSpace(displayName)
		s.accounts[index].Role = role
		s.accounts[index].Insurer = strings.TrimSpace(insurer)
		s.accounts[index].Active = active
		s.accounts[index].UpdatedAt = time.Now().Format(dateTimeLayout)
		if err := s.persistLocked(); err != nil {
			return model.Account{}, err
		}
		result := s.accounts[index]
		result.PasswordHash = ""
		return result, nil
	}
	return model.Account{}, errors.New("账号不存在")
}

func validRole(role string) bool {
	return role == "admin" || role == "reviewer" || role == "dispatcher" || role == "insurer"
}

func (s *Store) UpdateAccountPassword(username, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.accounts {
		if s.accounts[index].Username != strings.TrimSpace(username) {
			continue
		}
		s.accounts[index].PasswordHash = passwordHash
		s.accounts[index].UpdatedAt = time.Now().Format(dateTimeLayout)
		return s.persistLocked()
	}
	return errors.New("账号不存在")
}

func (s *Store) SaveSession(session model.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := s.sessions[:0]
	for _, item := range s.sessions {
		if item.Token != session.Token && item.ExpiresAt > time.Now().Format(time.RFC3339) {
			filtered = append(filtered, item)
		}
	}
	s.sessions = append(filtered, session)
	return s.persistLocked()
}

func (s *Store) FindSession(token string) (model.Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, session := range s.sessions {
		expires, err := time.Parse(time.RFC3339, session.ExpiresAt)
		if err == nil && expires.After(now) && session.Token == token {
			return session, true
		}
	}
	return model.Session{}, false
}

func (s *Store) DeleteSession(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := s.sessions[:0]
	for _, session := range s.sessions {
		if session.Token != token {
			result = append(result, session)
		}
	}
	s.sessions = result
	return s.persistLocked()
}

func (s *Store) Config() model.SystemConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

func (s *Store) ListInsurers() []model.InsurerConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.InsurerConfig, len(s.config.InsurerCatalog))
	copy(result, s.config.InsurerCatalog)
	return result
}

func (s *Store) CreateInsurer(name, code string) (model.InsurerConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name = strings.TrimSpace(name)
	code = strings.ToUpper(strings.TrimSpace(code))
	if name == "" || code == "" {
		return model.InsurerConfig{}, errors.New("保险公司名称和编码不能为空")
	}
	for _, item := range s.config.InsurerCatalog {
		if strings.EqualFold(item.Code, code) {
			return model.InsurerConfig{}, errors.New("保险公司编码已存在")
		}
		if item.Name == name {
			return model.InsurerConfig{}, errors.New("保险公司名称已存在")
		}
	}
	now := time.Now().Format(dateTimeLayout)
	item := model.InsurerConfig{Name: name, Code: code, Enabled: true, CreatedAt: now, UpdatedAt: now}
	s.config.InsurerCatalog = append(s.config.InsurerCatalog, item)
	if err := s.persistLocked(); err != nil {
		return model.InsurerConfig{}, err
	}
	return item, nil
}

func (s *Store) UpdateInsurer(code, name string, enabled bool) (model.InsurerConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code = strings.ToUpper(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	for index := range s.config.InsurerCatalog {
		item := &s.config.InsurerCatalog[index]
		if strings.ToUpper(item.Code) != code {
			continue
		}
		if name == "" {
			return model.InsurerConfig{}, errors.New("保险公司名称不能为空")
		}
		for otherIndex, other := range s.config.InsurerCatalog {
			if otherIndex != index && other.Name == name {
				return model.InsurerConfig{}, errors.New("保险公司名称已存在")
			}
		}
		item.Name = name
		item.Enabled = enabled
		item.UpdatedAt = time.Now().Format(dateTimeLayout)
		if err := s.persistLocked(); err != nil {
			return model.InsurerConfig{}, err
		}
		return *item, nil
	}
	return model.InsurerConfig{}, errors.New("保险公司不存在")
}

func (s *Store) UpdateConfig(config model.SystemConfig) (model.SystemConfig, error) {
	if !regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`).MatchString(config.CutoffTime) {
		return model.SystemConfig{}, errors.New("截止时间格式应为HH:MM")
	}
	if config.AnnualLimit < 1 || config.AnnualLimit > 20 {
		return model.SystemConfig{}, errors.New("年度预约上限应在1到20之间")
	}
	if config.QueryAfterWorkdays < 0 || config.QueryAfterWorkdays > 30 {
		return model.SystemConfig{}, errors.New("查询等待工作日应在0到30之间")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(config.Access.Menus) == 0 || len(config.Access.Roles) == 0 {
		config.Access = s.config.Access
	}
	if len(config.InsurerCatalog) == 0 {
		config.InsurerCatalog = s.config.InsurerCatalog
	}
	defaults := defaultConfig()
	optionLists := []struct {
		name     string
		value    *[]string
		previous []string
		fallback []string
	}{
		{name: "车辆类型", value: &config.VehicleTypes, previous: s.config.VehicleTypes, fallback: defaults.VehicleTypes},
		{name: "车辆使用性质", value: &config.VehicleUses, previous: s.config.VehicleUses, fallback: defaults.VehicleUses},
		{name: "投保人类型", value: &config.HolderTypes, previous: s.config.HolderTypes, fallback: defaults.HolderTypes},
		{name: "号牌类型", value: &config.PlateTypes, previous: s.config.PlateTypes, fallback: defaults.PlateTypes},
		{name: "了解渠道", value: &config.Sources, previous: s.config.Sources, fallback: defaults.Sources},
	}
	for _, item := range optionLists {
		if len(*item.value) == 0 {
			if len(item.previous) > 0 {
				*item.value = append([]string(nil), item.previous...)
			} else {
				*item.value = append([]string(nil), item.fallback...)
			}
			continue
		}
		normalized, err := normalizeOptionList(item.name, *item.value)
		if err != nil {
			return model.SystemConfig{}, err
		}
		*item.value = normalized
	}
	s.config = config
	s.recordAuditLocked("系统规则配置更新", "系统配置", "", fmt.Sprintf("截止时间 %s，年度上限 %d，查询等待工作日 %d", config.CutoffTime, config.AnnualLimit, config.QueryAfterWorkdays), "协会管理员")
	if err := s.persistLocked(); err != nil {
		return model.SystemConfig{}, err
	}
	return s.config, nil
}

func normalizeOptionList(name string, values []string) ([]string, error) {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			return nil, fmt.Errorf("%s不能包含空值", name)
		}
		if seen[value] {
			return nil, fmt.Errorf("%s存在重复项：%s", name, value)
		}
		seen[value] = true
		result = append(result, value)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%s至少保留一项", name)
	}
	return result, nil
}

func (s *Store) UpdateAccessControl(access model.AccessControlConfig) (model.AccessControlConfig, error) {
	if len(access.Menus) == 0 || len(access.Roles) == 0 {
		return model.AccessControlConfig{}, errors.New("访问控制配置不能为空")
	}
	validMenus := map[string]bool{}
	for _, menu := range access.Menus {
		if strings.TrimSpace(menu.Key) == "" || strings.TrimSpace(menu.Label) == "" || strings.TrimSpace(menu.Path) == "" {
			return model.AccessControlConfig{}, errors.New("菜单配置缺少必要字段")
		}
		validMenus[menu.Key] = true
	}
	validRoles := map[string]bool{"admin": true, "reviewer": true, "dispatcher": true, "insurer": true}
	for _, role := range access.Roles {
		if !validRoles[role.Key] {
			return model.AccessControlConfig{}, errors.New("角色配置无效")
		}
		for _, permission := range role.Permissions {
			if !validMenus[permission] {
				return model.AccessControlConfig{}, errors.New("角色权限包含不存在的菜单")
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.Access = access
	s.recordAuditLocked("访问控制配置更新", "访问控制", "", "菜单和角色权限已更新", "协会管理员")
	if err := s.persistLocked(); err != nil {
		return model.AccessControlConfig{}, err
	}
	return s.config.Access, nil
}

func afterCutoff(now time.Time, cutoff string) bool {
	parts := strings.Split(cutoff, ":")
	if len(parts) != 2 {
		return now.Hour() >= 16
	}
	hour, hourErr := strconv.Atoi(parts[0])
	minute, minuteErr := strconv.Atoi(parts[1])
	if hourErr != nil || minuteErr != nil {
		return now.Hour() >= 16
	}
	return now.Hour() > hour || (now.Hour() == hour && now.Minute() >= minute)
}

func (s *Store) List(status, insurer, keyword string) []model.Reservation {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.Reservation, 0, len(s.reservations))
	for _, item := range s.reservations {
		if status != "" && status != "全部状态" && item.Status != status {
			continue
		}
		if insurer != "" && insurer != "全部保险公司" && item.Insurer != insurer {
			continue
		}
		if keyword != "" && !strings.Contains(item.ID, keyword) && !strings.Contains(item.Applicant, keyword) && !strings.Contains(item.Phone, keyword) {
			continue
		}
		result = append(result, decorate(item))
	}
	return result
}

func (s *Store) Get(id string) (model.Reservation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.reservations {
		if item.ID == id {
			return decorate(item), true
		}
	}
	return model.Reservation{}, false
}

func (s *Store) Query(id, phone string) (model.Reservation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.reservations {
		if item.ID == strings.TrimSpace(id) && item.Phone == strings.TrimSpace(phone) {
			return decorate(item), true
		}
	}
	return model.Reservation{}, false
}

func (s *Store) Create(input model.ReservationInput) (model.Reservation, error) {
	if err := validate(input); err != nil {
		return model.Reservation{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validateConfiguredOptions(input, s.config); err != nil {
		return model.Reservation{}, err
	}
	if annualCount(s.reservations, input.Applicant, time.Now().Year()) >= s.config.AnnualLimit {
		return model.Reservation{}, fmt.Errorf("同一投保人每年最多预约%d次", s.config.AnnualLimit)
	}
	now := time.Now()
	submitted := now.Format(dateTimeLayout)
	accepted := nextBusinessDay(now, afterCutoff(now, s.config.CutoffTime)).Format(dateLayout)
	item := model.Reservation{
		ID: fmt.Sprintf("ZSTB%s%04d", now.Format("20060102"), s.nextID), Applicant: strings.TrimSpace(input.Applicant), Phone: strings.TrimSpace(input.Phone),
		VehicleUse: input.VehicleUse, VehicleType: input.VehicleType, HolderType: input.HolderType, Source: input.Source, PlateType: input.PlateType,
		PlateNo: strings.ToUpper(strings.TrimSpace(input.PlateNo)), Registered: input.Registered, Status: "待审核", Insurer: "待分派", AcceptedFor: accepted,
		Documents: input.Documents, SubmittedAt: submitted, UpdatedAt: submitted,
		Timeline: []model.TimelineEntry{{Status: "已提交待审核", Title: "预约已提交", Detail: "资料已进入协会审核队列，受理日期为 " + accepted, At: submitted, Actor: "系统"}},
	}
	s.nextID++
	s.reservations = append([]model.Reservation{item}, s.reservations...)
	s.recordAuditLocked("预约创建", "预约", item.ID, "投保人提交预约申请", "投保人")
	if err := s.persistLocked(); err != nil {
		return model.Reservation{}, err
	}
	return decorate(item), nil
}

func validateConfiguredOptions(input model.ReservationInput, config model.SystemConfig) error {
	if input.VehicleType != "" && !containsOption(config.VehicleTypes, input.VehicleType) {
		return errors.New("车辆类型不在当前系统配置中")
	}
	if input.VehicleUse != "" && !containsOption(config.VehicleUses, input.VehicleUse) {
		return errors.New("车辆使用性质不在当前系统配置中")
	}
	if input.HolderType != "" && !containsOption(config.HolderTypes, input.HolderType) {
		return errors.New("投保人类型不在当前系统配置中")
	}
	if input.Registered && input.PlateType != "" && !containsOption(config.PlateTypes, input.PlateType) {
		return errors.New("号牌类型不在当前系统配置中")
	}
	if input.Source != "" && !containsOption(config.Sources, input.Source) {
		return errors.New("了解渠道不在当前系统配置中")
	}
	return nil
}

func containsOption(values []string, target string) bool {
	target = strings.TrimSpace(target)
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func (s *Store) Update(id string, update model.StatusUpdate) (model.Reservation, error) {
	return s.UpdateAs(id, update, "当前操作员")
}

func (s *Store) UpdateAs(id string, update model.StatusUpdate, actor string) (model.Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(actor) == "" {
		actor = "当前操作员"
	}
	for index := range s.reservations {
		if s.reservations[index].ID != id {
			continue
		}
		if err := applyUpdate(&s.reservations[index], update); err != nil {
			return model.Reservation{}, err
		}
		if len(s.reservations[index].Timeline) > 0 {
			s.reservations[index].Timeline[len(s.reservations[index].Timeline)-1].Actor = actor
		}
		s.recordAuditLocked("工单状态更新", "预约", id, "工单状态更新为"+update.Status, actor)
		if err := s.persistLocked(); err != nil {
			return model.Reservation{}, err
		}
		return decorate(s.reservations[index]), nil
	}
	return model.Reservation{}, errors.New("预约记录不存在")
}

func (s *Store) UpdatePolicy(id, policyNo string, premium float64, policyStart, policyEnd, actor string) (model.Reservation, error) {
	if err := validatePolicyFields(policyNo, premium, policyStart, policyEnd); err != nil {
		return model.Reservation{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(actor) == "" {
		actor = "当前操作员"
	}
	for index := range s.reservations {
		if s.reservations[index].ID != id {
			continue
		}
		item := &s.reservations[index]
		if item.Status != "承保成功" {
			return model.Reservation{}, errors.New("只有承保成功工单可以补录保单信息")
		}
		item.PolicyNo = strings.TrimSpace(policyNo)
		item.Premium = premium
		item.PolicyStart = strings.TrimSpace(policyStart)
		item.PolicyEnd = strings.TrimSpace(policyEnd)
		item.UpdatedAt = time.Now().Format(dateTimeLayout)
		item.Timeline = append(item.Timeline, model.TimelineEntry{Status: item.Status, Title: "承保信息补录", Detail: "保单号、保费和保险期限已补录或修正", At: item.UpdatedAt, Actor: actor})
		s.recordAuditLocked("承保信息补录", "预约", id, "承保成功工单的保单信息已补录或修正", actor)
		if err := s.persistLocked(); err != nil {
			return model.Reservation{}, err
		}
		return decorate(*item), nil
	}
	return model.Reservation{}, errors.New("预约记录不存在")
}

func (s *Store) Remind(id, actor string) (model.Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(actor) == "" {
		actor = "当前操作员"
	}
	for index := range s.reservations {
		item := &s.reservations[index]
		if item.ID != id {
			continue
		}
		if item.Status != "已分派待处理" && item.Status != "保险公司处理中" {
			return model.Reservation{}, errors.New("当前工单不支持催办")
		}
		now := time.Now().Format(dateTimeLayout)
		item.UpdatedAt = now
		item.Timeline = append(item.Timeline, model.TimelineEntry{Status: item.Status, Title: "已发送催办", Detail: "已向 " + item.Insurer + " 发送人工催办提醒", At: now, Actor: actor})
		s.recordAuditLocked("工单催办", "预约", id, "已向 "+item.Insurer+" 发送人工催办提醒", actor)
		if err := s.persistLocked(); err != nil {
			return model.Reservation{}, err
		}
		return decorate(*item), nil
	}
	return model.Reservation{}, errors.New("预约记录不存在")
}

func (s *Store) AppendDocuments(id string, documents []model.Document) (model.Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.reservations {
		if s.reservations[index].ID != id {
			continue
		}
		if len(documents) == 0 {
			return model.Reservation{}, errors.New("请至少上传一份材料")
		}
		if s.reservations[index].Status != "待补充资料" {
			return model.Reservation{}, errors.New("当前工单无需补充材料")
		}
		s.reservations[index].Documents = append(s.reservations[index].Documents, documents...)
		s.reservations[index].Status = "待审核"
		now := time.Now().Format(dateTimeLayout)
		s.reservations[index].UpdatedAt = now
		s.reservations[index].ReviewReason = ""
		s.reservations[index].Timeline = append(s.reservations[index].Timeline, model.TimelineEntry{Status: "待审核", Title: "补充材料已提交", Detail: fmt.Sprintf("投保人补充提交 %d 份材料，等待协会重新审核", len(documents)), At: now, Actor: "投保人"})
		s.recordAuditLocked("补充材料提交", "预约", id, fmt.Sprintf("投保人补充提交 %d 份材料", len(documents)), "投保人")
		if err := s.persistLocked(); err != nil {
			return model.Reservation{}, err
		}
		return decorate(s.reservations[index]), nil
	}
	return model.Reservation{}, errors.New("预约记录不存在")
}

func (s *Store) Renewals(insurer, keyword, level string) []model.RenewalRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	today := time.Now().Truncate(24 * time.Hour)
	result := make([]model.RenewalRecord, 0)
	for _, item := range s.reservations {
		if item.PolicyEnd == "" || item.Status != "承保成功" {
			continue
		}
		if insurer != "" && insurer != "全部保险公司" && item.Insurer != insurer {
			continue
		}
		if keyword != "" && !strings.Contains(item.ID, keyword) && !strings.Contains(item.Applicant, keyword) && !strings.Contains(item.PolicyNo, keyword) {
			continue
		}
		end, err := time.ParseInLocation(dateLayout, item.PolicyEnd, time.Local)
		if err != nil {
			continue
		}
		days := int(end.Sub(today).Hours() / 24)
		reminderLevel := "正常"
		if days < 0 {
			reminderLevel = "已过期"
		} else if days <= 30 {
			reminderLevel = "30天内到期"
		} else if days <= 90 {
			reminderLevel = "90天内到期"
		}
		if level != "" && level != "全部状态" && reminderLevel != level {
			continue
		}
		result = append(result, model.RenewalRecord{ReservationID: item.ID, Applicant: item.Applicant, Phone: item.Phone, VehicleType: item.VehicleType, PlateNo: item.PlateNo, Insurer: item.Insurer, PolicyNo: item.PolicyNo, PolicyStart: item.PolicyStart, PolicyEnd: item.PolicyEnd, Premium: item.Premium, DaysRemaining: days, ReminderLevel: reminderLevel, UpdatedAt: item.UpdatedAt, RenewalStatus: item.RenewalStatus, RenewalNote: item.RenewalNote, RenewalNextContactAt: item.RenewalNextContactAt})
	}
	return result
}

func (s *Store) UpdateRenewalFollowUp(id string, input model.RenewalFollowUpInput) (model.Reservation, error) {
	allowed := map[string]bool{"未联系": true, "跟进中": true, "已续保": true, "暂不续保": true}
	if !allowed[input.Status] {
		return model.Reservation{}, errors.New("无效的续保跟进状态")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.reservations {
		if s.reservations[index].ID != id {
			continue
		}
		if s.reservations[index].Status != "承保成功" {
			return model.Reservation{}, errors.New("只有承保成功保单可以进行续保跟进")
		}
		s.reservations[index].RenewalStatus = input.Status
		s.reservations[index].RenewalNote = strings.TrimSpace(input.Note)
		s.reservations[index].RenewalNextContactAt = strings.TrimSpace(input.NextContactAt)
		s.reservations[index].UpdatedAt = time.Now().Format(dateTimeLayout)
		s.recordAuditLocked("续保跟进更新", "预约", id, "续保跟进状态更新为"+input.Status, "协会管理员")
		if err := s.persistLocked(); err != nil {
			return model.Reservation{}, err
		}
		return decorate(s.reservations[index]), nil
	}
	return model.Reservation{}, errors.New("预约记录不存在")
}

func (s *Store) Reports() model.ReportOverview {
	s.mu.Lock()
	defer s.mu.Unlock()
	today := time.Now().Format(dateLayout)
	result := model.ReportOverview{GeneratedAt: time.Now().Format(dateTimeLayout)}
	statusCounts := map[string]int{}
	insurerCounts := map[string]int{}
	vehicleCounts := map[string]int{}
	for _, item := range s.reservations {
		result.Total++
		if strings.HasPrefix(item.SubmittedAt, today) {
			result.Today++
		}
		statusCounts[item.Status]++
		if item.Insurer != "" && item.Insurer != "待分派" {
			insurerCounts[item.Insurer]++
		}
		if item.VehicleType != "" {
			vehicleCounts[item.VehicleType]++
		}
		switch item.Status {
		case "待审核", "待补充资料", "审核通过待分派":
			result.Pending++
		case "已分派待处理", "保险公司处理中":
			result.Processing++
		case "承保成功":
			result.Success++
		}
		if decorate(item).Overdue {
			result.Overdue++
		}
	}
	if result.Total > 0 {
		result.CompletionRate = float64(result.Success) / float64(result.Total) * 100
	}
	result.ByStatus = reportBuckets(statusCounts)
	result.ByInsurer = reportBuckets(insurerCounts)
	result.ByVehicleType = reportBuckets(vehicleCounts)
	return result
}

func reportBuckets(counts map[string]int) []model.ReportBucket {
	result := make([]model.ReportBucket, 0, len(counts))
	for name, count := range counts {
		result = append(result, model.ReportBucket{Name: name, Count: count})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Count == result[j].Count {
			return result[i].Name < result[j].Name
		}
		return result[i].Count > result[j].Count
	})
	return result
}

func (s *Store) Stats() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := map[string]int{"today": 0, "pendingReview": 0, "processing": 0, "success": 0, "supplement": 0}
	today := time.Now().Format(dateLayout)
	for _, item := range s.reservations {
		if strings.HasPrefix(item.SubmittedAt, today) {
			result["today"]++
		}
		switch item.Status {
		case "待审核", "审核通过待分派":
			result["pendingReview"]++
		case "待补充资料":
			result["supplement"]++
		case "已分派待处理", "保险公司处理中":
			result["processing"]++
		case "承保成功":
			result["success"]++
		}
	}
	return result
}

func (s *Store) Notices(readFilter, noticeType string) []model.Notice {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.noticeSnapshotLocked()
	result := make([]model.Notice, 0, len(all))
	for _, item := range all {
		if readFilter == "unread" && item.Read {
			continue
		}
		if readFilter == "read" && !item.Read {
			continue
		}
		if noticeType != "" && noticeType != "全部类型" && item.Type != noticeType {
			continue
		}
		result = append(result, item)
	}
	return result
}

func (s *Store) Notifications() []model.Notice {
	return s.Notices("", "")
}

func (s *Store) AuditLogs(action, targetType, keyword string) []model.AuditLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.AuditLog, 0, len(s.auditLogs))
	for _, item := range s.auditLogs {
		if action != "" && action != "全部动作" && item.Action != action {
			continue
		}
		if targetType != "" && targetType != "全部对象" && item.TargetType != targetType {
			continue
		}
		if keyword != "" && !strings.Contains(item.Detail, keyword) && !strings.Contains(item.TargetID, keyword) && !strings.Contains(item.Actor, keyword) {
			continue
		}
		result = append(result, item)
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].CreatedAt > result[j].CreatedAt
	})
	return result
}

func (s *Store) IntegrationLogs(insurer, reservationID string) []model.IntegrationLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.IntegrationLog, 0, len(s.integrationLogs))
	for _, item := range s.integrationLogs {
		if insurer != "" && item.Insurer != insurer {
			continue
		}
		if reservationID != "" && item.ReservationID != reservationID {
			continue
		}
		result = append(result, item)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].CreatedAt > result[j].CreatedAt })
	return result
}

func (s *Store) RecordIntegrationLog(log model.IntegrationLog) (model.IntegrationLog, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if log.IdempotencyKey != "" {
		for _, item := range s.integrationLogs {
			if item.IdempotencyKey == log.IdempotencyKey && item.Event == log.Event {
				return item, true, nil
			}
		}
	}
	if s.nextIntegrationID < 1 {
		s.nextIntegrationID = 1
	}
	log.ID = fmt.Sprintf("INT%06d", s.nextIntegrationID)
	s.nextIntegrationID++
	if log.CreatedAt == "" {
		log.CreatedAt = time.Now().Format(dateTimeLayout)
	}
	s.integrationLogs = append([]model.IntegrationLog{log}, s.integrationLogs...)
	if err := s.persistLocked(); err != nil {
		return model.IntegrationLog{}, false, err
	}
	return log, false, nil
}

func (s *Store) recordAuditLocked(action, targetType, targetID, detail, actor string) {
	if s.nextAuditID < 1 {
		s.nextAuditID = 1
	}
	now := time.Now().Format(dateTimeLayout)
	s.auditLogs = append(s.auditLogs, model.AuditLog{ID: fmt.Sprintf("AUDIT%06d", s.nextAuditID), Action: action, TargetType: targetType, TargetID: targetID, Detail: detail, Actor: actor, CreatedAt: now})
	s.nextAuditID++
}

func (s *Store) RecordAudit(action, targetType, targetID, detail, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recordAuditLocked(action, targetType, targetID, detail, actor)
	return s.persistLocked()
}

func (s *Store) MarkNoticeRead(id string) (model.Notice, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	notices := s.noticeSnapshotLocked()
	for index := range notices {
		if notices[index].ID != id {
			continue
		}
		notices[index].Read = true
		s.notices = notices
		s.recordAuditLocked("通知标记已读", "通知", id, "通知已标记为已读", "协会管理员")
		if err := s.persistLocked(); err != nil {
			return model.Notice{}, false, err
		}
		return notices[index], true, nil
	}
	return model.Notice{}, false, nil
}

func (s *Store) MarkAllNoticesRead() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	notices := s.noticeSnapshotLocked()
	for index := range notices {
		notices[index].Read = true
	}
	s.notices = notices
	s.recordAuditLocked("全部通知标记已读", "通知", "", "当前通知已全部标记为已读", "协会管理员")
	return s.persistLocked()
}

func (s *Store) noticeSnapshotLocked() []model.Notice {
	readState := make(map[string]bool, len(s.notices))
	for _, item := range s.notices {
		readState[item.ID] = item.Read
	}
	result := make([]model.Notice, 0, len(s.reservations)*2)
	add := func(notice model.Notice) {
		notice.Read = readState[notice.ID]
		result = append(result, notice)
	}
	for _, item := range s.reservations {
		base := model.Notice{Recipient: "association", Channel: "站内", Status: "active", ReservationID: item.ID, CreatedAt: item.UpdatedAt}
		switch item.Status {
		case "待审核":
			base.ID = item.ID + ":review"
			base.Type = "工单"
			base.Title = "待审核工单"
			base.Detail = item.Applicant + " · " + item.ID + " 等待协会审核"
			add(base)
		case "待补充资料":
			base.ID = item.ID + ":supplement"
			base.Type = "工单"
			base.Title = "待补充材料"
			base.Detail = item.Applicant + " · " + item.ID + " 需要补充材料"
			add(base)
		case "审核通过待分派":
			base.ID = item.ID + ":dispatch"
			base.Type = "工单"
			base.Title = "待分派保险公司"
			base.Detail = item.Applicant + " · " + item.ID + " 等待分派保险公司"
			add(base)
		case "已分派待处理":
			base.ID = item.ID + ":assigned"
			base.Type = "工单"
			base.Title = "已分派待处理"
			base.Detail = item.Applicant + " · " + item.ID + " 等待保险公司处理"
			add(base)
		case "保险公司处理中":
			base.ID = item.ID + ":processing"
			base.Type = "工单"
			base.Title = "保险公司处理中"
			base.Detail = item.Applicant + " · " + item.ID + " 正在处理"
			add(base)
		}
		decorated := decorate(item)
		if decorated.Overdue {
			overdue := base
			overdue.ID = item.ID + ":overdue"
			overdue.Type = "超时"
			overdue.Title = "工单已超时"
			overdue.Detail = item.Applicant + " · " + item.ID + " 已超过受理处理时限"
			add(overdue)
		}
		if item.Status == "承保成功" && item.PolicyEnd != "" {
			end, err := time.ParseInLocation(dateLayout, item.PolicyEnd, time.Local)
			if err == nil {
				today := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local)
				days := int(end.Sub(today).Hours() / 24)
				level := ""
				if days < 0 {
					level = "已过期"
				} else if days <= 30 {
					level = "30天内到期"
				} else if days <= 90 {
					level = "90天内到期"
				}
				if level != "" {
					renewal := base
					renewal.ID = item.ID + ":renewal:" + level
					renewal.Type = "续保"
					renewal.Title = "续保提醒 · " + level
					renewal.Detail = item.Applicant + " · 保单 " + item.PolicyNo + " · 到期日 " + item.PolicyEnd
					add(renewal)
				}
			}
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].CreatedAt > result[j].CreatedAt
	})
	s.notices = result
	return result
}

func validate(input model.ReservationInput) error {
	if strings.TrimSpace(input.Applicant) == "" {
		return errors.New("请填写投保人姓名或单位名称")
	}
	if !regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(strings.TrimSpace(input.Phone)) {
		return errors.New("请输入有效的大陆地区手机号码")
	}
	if !input.Consent {
		return errors.New("请先确认个人信息收集告知书")
	}
	if input.Registered && input.PlateType == "非粤T" && len(input.Documents) == 0 {
		return errors.New("非粤T号牌已注册车辆需上传中山属地证明")
	}
	return nil
}

func applyUpdate(item *model.Reservation, update model.StatusUpdate) error {
	if !allowedStatuses[update.Status] {
		return errors.New("无效的工单状态")
	}
	if item.Status == "承保成功" {
		return errors.New("承保成功工单已锁定，只能补录或修正承保信息")
	}
	if item.Status == update.Status {
		return fmt.Errorf("工单当前已经是%s，不能重复操作", update.Status)
	}
	if !canTransition(item.Status, update.Status) {
		return fmt.Errorf("工单不能从%s流转到%s", item.Status, update.Status)
	}
	if (update.Status == "待补充资料" || update.Status == "不予承保" || update.Status == "挂起" || update.Status == "人工复核" || update.Status == "申诉中") && strings.TrimSpace(update.Reason) == "" {
		return errors.New("该异常处理动作必须填写原因")
	}
	if update.Status == "已分派待处理" && (strings.TrimSpace(update.Insurer) == "" || update.Insurer == "待分派") && (item.Insurer == "" || item.Insurer == "待分派") {
		return errors.New("分派任务时必须选择保险公司")
	}
	if update.Status == "承保成功" {
		insurer := strings.TrimSpace(update.Insurer)
		if insurer == "" || insurer == "待分派" {
			insurer = strings.TrimSpace(item.Insurer)
		}
		if insurer == "" || insurer == "待分派" {
			return errors.New("承保成功必须先确定保险公司")
		}
		policyNo := strings.TrimSpace(update.PolicyNo)
		if policyNo == "" {
			policyNo = strings.TrimSpace(item.PolicyNo)
		}
		premium := update.Premium
		if premium <= 0 {
			premium = item.Premium
		}
		policyStart := strings.TrimSpace(update.PolicyStart)
		if policyStart == "" {
			policyStart = strings.TrimSpace(item.PolicyStart)
		}
		policyEnd := strings.TrimSpace(update.PolicyEnd)
		if policyEnd == "" {
			policyEnd = strings.TrimSpace(item.PolicyEnd)
		}
		if err := validatePolicyFields(policyNo, premium, policyStart, policyEnd); err != nil {
			return err
		}
	}
	item.Status = update.Status
	if update.Insurer != "" {
		item.Insurer = update.Insurer
	}
	if update.Assignee != "" {
		item.Assignee = update.Assignee
	}
	if update.Reason != "" {
		item.ReviewReason = update.Reason
	}
	if update.PolicyNo != "" {
		item.PolicyNo = update.PolicyNo
	}
	if update.Premium > 0 {
		item.Premium = update.Premium
	}
	if update.PolicyStart != "" {
		item.PolicyStart = update.PolicyStart
	}
	if update.PolicyEnd != "" {
		item.PolicyEnd = update.PolicyEnd
	}
	now := time.Now().Format(dateTimeLayout)
	item.UpdatedAt = now
	detail := update.Reason
	if detail == "" && update.Status == "已分派待处理" {
		detail = "已分派给 " + item.Insurer + "，经办人 " + item.Assignee
	}
	if detail == "" && update.Status == "承保成功" {
		detail = "保险公司已反馈承保成功"
	}
	if detail == "" && update.Status == "挂起" {
		detail = "工单已挂起，等待补充处理条件"
	}
	if detail == "" {
		detail = "工单状态已更新"
	}
	item.Timeline = append(item.Timeline, model.TimelineEntry{Status: update.Status, Title: update.Status, Detail: detail, At: now, Actor: "当前操作员"})
	return nil
}

func validatePolicyFields(policyNo string, premium float64, policyStart, policyEnd string) error {
	if strings.TrimSpace(policyNo) == "" {
		return errors.New("承保成功必须填写保单号")
	}
	if premium <= 0 {
		return errors.New("承保成功必须填写大于0的保费")
	}
	start, startErr := time.Parse(dateLayout, strings.TrimSpace(policyStart))
	end, endErr := time.Parse(dateLayout, strings.TrimSpace(policyEnd))
	if startErr != nil || endErr != nil || !end.After(start) {
		return errors.New("承保成功必须填写有效的保险起止日期，止期必须晚于起期")
	}
	return nil
}

func canTransition(from, to string) bool {
	transitions := map[string]map[string]bool{
		"待审核":     {"待补充资料": true, "审核通过待分派": true, "承保成功": true, "不予承保": true, "挂起": true, "人工复核": true, "已作废": true},
		"待补充资料":   {"待审核": true, "承保成功": true, "挂起": true, "人工复核": true, "已作废": true},
		"审核通过待分派": {"已分派待处理": true, "挂起": true, "人工复核": true, "已作废": true},
		"已分派待处理":  {"保险公司处理中": true, "承保成功": true, "不予承保": true, "待补充资料": true, "挂起": true, "人工复核": true, "申诉中": true, "已作废": true},
		"保险公司处理中": {"承保成功": true, "不予承保": true, "待补充资料": true, "挂起": true, "人工复核": true, "申诉中": true, "已作废": true},
		"承保成功":    {},
		"不予承保":    {"已关闭": true, "人工复核": true, "申诉中": true},
		"挂起":      {"待审核": true, "已分派待处理": true, "保险公司处理中": true, "人工复核": true, "已关闭": true},
		"人工复核":    {"待审核": true, "已分派待处理": true, "保险公司处理中": true, "承保成功": true, "不予承保": true, "申诉中": true, "已关闭": true},
		"申诉中":     {"人工复核": true, "已关闭": true, "已作废": true},
		"已关闭":     {"人工复核": true},
		"已作废":     {},
	}
	return transitions[from][to]
}

func annualCount(items []model.Reservation, applicant string, year int) int {
	count := 0
	for _, item := range items {
		if item.Applicant == applicant && strings.HasPrefix(item.SubmittedAt, fmt.Sprint(year)) {
			count++
		}
	}
	return count
}

func nextBusinessDay(now time.Time, afterCutoff bool) time.Time {
	result := now
	if afterCutoff {
		result = result.AddDate(0, 0, 1)
	}
	for result.Weekday() == time.Saturday || result.Weekday() == time.Sunday {
		result = result.AddDate(0, 0, 1)
	}
	return result
}

func decorate(item model.Reservation) model.Reservation {
	item.Overdue = isOverdue(item)
	return item
}

func isOverdue(item model.Reservation) bool {
	active := map[string]bool{"待审核": true, "待补充资料": true, "审核通过待分派": true, "已分派待处理": true, "保险公司处理中": true}
	if !active[item.Status] || item.AcceptedFor == "" {
		return false
	}
	accepted, err := time.ParseInLocation(dateLayout, item.AcceptedFor, time.Local)
	if err != nil {
		return false
	}
	today := time.Now()
	return businessDaysBetween(accepted, today) >= 2
}

func businessDaysBetween(start, end time.Time) int {
	if !start.Before(end) {
		return 0
	}
	count := 0
	for cursor := start.AddDate(0, 0, 1); cursor.Before(end.AddDate(0, 0, 1)); cursor = cursor.AddDate(0, 0, 1) {
		if cursor.Weekday() != time.Saturday && cursor.Weekday() != time.Sunday {
			count++
		}
	}
	return count
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		var payload []byte
		if err := s.db.QueryRow(`SELECT payload FROM app_state WHERE id = 1`).Scan(&payload); err != nil {
			return err
		}
		return s.loadBytes(payload)
	}
	b, err := os.ReadFile(s.dataPath)
	if err != nil {
		return err
	}
	return s.loadBytes(b)
}

func (s *Store) loadBytes(b []byte) error {
	var state struct {
		NextID            int                    `json:"nextID"`
		NextAuditID       int                    `json:"nextAuditID"`
		NextIntegrationID int                    `json:"nextIntegrationID"`
		Reservations      []model.Reservation    `json:"reservations"`
		Notices           []model.Notice         `json:"notices"`
		AuditLogs         []model.AuditLog       `json:"auditLogs"`
		IntegrationLogs   []model.IntegrationLog `json:"integrationLogs"`
		Accounts          []model.Account        `json:"accounts"`
		Sessions          []model.Session        `json:"sessions"`
		Config            model.SystemConfig     `json:"config"`
	}
	if err := json.Unmarshal(b, &state); err != nil {
		return err
	}
	s.nextID = state.NextID
	s.nextAuditID = state.NextAuditID
	s.nextIntegrationID = state.NextIntegrationID
	s.reservations = state.Reservations
	s.notices = state.Notices
	s.auditLogs = state.AuditLogs
	s.integrationLogs = state.IntegrationLogs
	s.accounts = state.Accounts
	s.sessions = state.Sessions
	if s.nextIntegrationID < 1 {
		s.nextIntegrationID = len(s.integrationLogs) + 1
	}
	backfilled := s.backfillAuditLogsLocked()
	if state.Config.CutoffTime == "" {
		state.Config = defaultConfig()
	}
	if len(state.Config.Access.Menus) == 0 || len(state.Config.Access.Roles) == 0 {
		state.Config.Access = defaultConfig().Access
		backfilled = true
	}
	if len(state.Config.InsurerCatalog) == 0 {
		state.Config.InsurerCatalog = defaultConfig().InsurerCatalog
		backfilled = true
	}
	defaults := defaultConfig()
	if len(state.Config.VehicleTypes) == 0 {
		state.Config.VehicleTypes = defaults.VehicleTypes
		backfilled = true
	}
	if len(state.Config.VehicleUses) == 0 {
		state.Config.VehicleUses = defaults.VehicleUses
		backfilled = true
	}
	if len(state.Config.HolderTypes) == 0 {
		state.Config.HolderTypes = defaults.HolderTypes
		backfilled = true
	}
	if len(state.Config.PlateTypes) == 0 {
		state.Config.PlateTypes = defaults.PlateTypes
		backfilled = true
	}
	if len(state.Config.Sources) == 0 {
		state.Config.Sources = defaults.Sources
		backfilled = true
	}
	s.config = state.Config
	if backfilled {
		_ = s.persistLocked()
	}
	return nil
}

func (s *Store) backfillAuditLogsLocked() bool {
	if len(s.auditLogs) > 0 {
		return false
	}
	changed := false
	for _, reservation := range s.reservations {
		for _, entry := range reservation.Timeline {
			action := "工单状态更新"
			if entry.Title == "预约已提交" {
				action = "预约创建"
			} else if entry.Title == "补充材料已提交" {
				action = "补充材料提交"
			}
			if s.nextAuditID < 1 {
				s.nextAuditID = 1
			}
			s.auditLogs = append(s.auditLogs, model.AuditLog{ID: fmt.Sprintf("AUDIT%06d", s.nextAuditID), Action: action, TargetType: "预约", TargetID: reservation.ID, Detail: entry.Detail, Actor: entry.Actor, CreatedAt: entry.At})
			s.nextAuditID++
			changed = true
		}
	}
	return changed
}

func (s *Store) persistLocked() error {
	b, err := s.snapshotBytesLocked()
	if err != nil {
		return err
	}
	if s.db != nil {
		_, err = s.db.Exec(`INSERT INTO app_state(id, payload, updated_at) VALUES (1, ?, ?) ON CONFLICT(id) DO UPDATE SET payload = excluded.payload, updated_at = excluded.updated_at`, b, time.Now().Format(dateTimeLayout))
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.dataPath), 0755); err != nil {
		return err
	}
	tmp := s.dataPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.dataPath)
}

func (s *Store) snapshotBytesLocked() ([]byte, error) {
	state := struct {
		NextID            int                    `json:"nextID"`
		NextAuditID       int                    `json:"nextAuditID"`
		NextIntegrationID int                    `json:"nextIntegrationID"`
		Reservations      []model.Reservation    `json:"reservations"`
		Notices           []model.Notice         `json:"notices"`
		AuditLogs         []model.AuditLog       `json:"auditLogs"`
		IntegrationLogs   []model.IntegrationLog `json:"integrationLogs"`
		Accounts          []model.Account        `json:"accounts"`
		Sessions          []model.Session        `json:"sessions"`
		Config            model.SystemConfig     `json:"config"`
	}{NextID: s.nextID, NextAuditID: s.nextAuditID, NextIntegrationID: s.nextIntegrationID, Reservations: s.reservations, Notices: s.notices, AuditLogs: s.auditLogs, IntegrationLogs: s.integrationLogs, Accounts: s.accounts, Sessions: s.sessions, Config: s.config}
	return json.MarshalIndent(state, "", "  ")
}

func (s *Store) ExportSnapshot() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotBytesLocked()
}

func (s *Store) RestoreSnapshot(payload []byte) error {
	var state struct {
		NextID            int                    `json:"nextID"`
		NextAuditID       int                    `json:"nextAuditID"`
		NextIntegrationID int                    `json:"nextIntegrationID"`
		Reservations      []model.Reservation    `json:"reservations"`
		Notices           []model.Notice         `json:"notices"`
		AuditLogs         []model.AuditLog       `json:"auditLogs"`
		IntegrationLogs   []model.IntegrationLog `json:"integrationLogs"`
		Accounts          []model.Account        `json:"accounts"`
		Sessions          []model.Session        `json:"sessions"`
		Config            model.SystemConfig     `json:"config"`
	}
	if err := json.Unmarshal(payload, &state); err != nil {
		return errors.New("备份文件格式不正确")
	}
	if len(state.Reservations) == 0 || state.Config.CutoffTime == "" {
		return errors.New("备份文件缺少必要业务数据")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID = state.NextID
	s.nextAuditID = state.NextAuditID
	s.nextIntegrationID = state.NextIntegrationID
	s.reservations = state.Reservations
	s.notices = state.Notices
	s.auditLogs = state.AuditLogs
	s.integrationLogs = state.IntegrationLogs
	s.accounts = state.Accounts
	s.sessions = state.Sessions
	s.config = state.Config
	if len(s.config.Access.Menus) == 0 || len(s.config.Access.Roles) == 0 {
		s.config.Access = defaultConfig().Access
	}
	if len(s.config.InsurerCatalog) == 0 {
		s.config.InsurerCatalog = defaultConfig().InsurerCatalog
	}
	defaults := defaultConfig()
	if len(s.config.VehicleTypes) == 0 {
		s.config.VehicleTypes = defaults.VehicleTypes
	}
	if len(s.config.VehicleUses) == 0 {
		s.config.VehicleUses = defaults.VehicleUses
	}
	if len(s.config.HolderTypes) == 0 {
		s.config.HolderTypes = defaults.HolderTypes
	}
	if len(s.config.PlateTypes) == 0 {
		s.config.PlateTypes = defaults.PlateTypes
	}
	if len(s.config.Sources) == 0 {
		s.config.Sources = defaults.Sources
	}
	if len(s.accounts) == 0 {
		return errors.New("备份文件缺少账号数据")
	}
	return s.persistLocked()
}

func seedReservations() []model.Reservation {
	return []model.Reservation{
		{ID: "ZSTB202612220001", Applicant: "陈先生", Phone: "138****2761", VehicleUse: "非营运车辆", VehicleType: "客车", HolderType: "个人投保", Source: "保险公司门店工作人员引导", PlateType: "粤T", PlateNo: "粤T12345", Registered: true, Status: "已分派待处理", Insurer: "中国人民财产保险", Assignee: "张敏", AcceptedFor: "2026-12-22", Documents: []model.Document{{Name: "上一年度交强险保单.jpg", Kind: "上一年度保单", UploadedAt: "2026-12-22 15:32"}}, SubmittedAt: "2026-12-22 15:32", UpdatedAt: "2026-12-22 15:35", Timeline: []model.TimelineEntry{{Status: "已提交待审核", Title: "预约已提交", Detail: "投保人完成资料填写并提交申请", At: "2026-12-22 15:32", Actor: "系统"}, {Status: "审核通过待分派", Title: "审核通过", Detail: "资料完整，满足中山属地车辆准入条件", At: "2026-12-22 15:34", Actor: "审核员 李华"}, {Status: "已分派待处理", Title: "已分派至人保", Detail: "等待保险公司经办人处理", At: "2026-12-22 15:35", Actor: "调度员 王强"}}},
		{ID: "ZSTB202612220002", Applicant: "中山顺达物流有限公司", Phone: "139****8542", VehicleUse: "营运车辆", VehicleType: "货车", HolderType: "单位投保", Source: "中山市保险行业协会公众号", PlateType: "非粤T", Status: "待审核", Insurer: "待分派", AcceptedFor: "2026-12-22", Documents: []model.Document{{Name: "待补充属地证明", Kind: "中山属地证明", UploadedAt: "2026-12-22 15:16"}}, SubmittedAt: "2026-12-22 15:16", UpdatedAt: "2026-12-22 15:16", Timeline: []model.TimelineEntry{{Status: "已提交待审核", Title: "预约已提交", Detail: "等待协会审核资料", At: "2026-12-22 15:16", Actor: "系统"}}},
		{ID: "ZSTB202612210018", Applicant: "梁女士", Phone: "137****0938", VehicleUse: "非营运车辆", VehicleType: "摩托车", HolderType: "个人投保", Source: "亲友或同行推荐介绍", PlateType: "粤T", PlateNo: "粤T8A022", Registered: true, Status: "承保成功", Insurer: "中国平安财产保险", Assignee: "周宁", AcceptedFor: "2026-12-21", PolicyNo: "PZ202612210086", Premium: 950, PolicyStart: "2026-12-21", PolicyEnd: "2027-12-20", Documents: []model.Document{{Name: "上一年度交强险保单.jpg", Kind: "上一年度保单", UploadedAt: "2026-12-21 14:48"}}, SubmittedAt: "2026-12-21 14:48", UpdatedAt: "2026-12-22 10:03", Timeline: []model.TimelineEntry{{Status: "已提交待审核", Title: "预约已提交", Detail: "投保人完成资料填写并提交申请", At: "2026-12-21 14:48", Actor: "系统"}, {Status: "承保成功", Title: "承保成功", Detail: "保单已出单，保单号 PZ202612210086", At: "2026-12-22 10:03", Actor: "保险公司经办人"}}},
	}
}
