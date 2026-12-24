package store

import (
	"path/filepath"
	"testing"
	"time"

	"toubao/server/internal/model"
)

func TestNextBusinessDayAfterCutoffSkipsWeekend(t *testing.T) {
	friday := time.Date(2026, 12, 25, 16, 1, 0, 0, time.Local)
	got := nextBusinessDay(friday, true)
	want := "2026-12-28"
	if got.Format(dateLayout) != want {
		t.Fatalf("nextBusinessDay() = %s, want %s", got.Format(dateLayout), want)
	}
}

func TestValidateRequiresConsentAndNonYueTDocument(t *testing.T) {
	input := model.ReservationInput{Applicant: "测试单位", Phone: "13800138000", Registered: true, PlateType: "非粤T", Consent: false}
	if err := validate(input); err == nil || err.Error() != "请先确认个人信息收集告知书" {
		t.Fatalf("validate() error = %v, want consent error", err)
	}
	input.Consent = true
	if err := validate(input); err == nil || err.Error() != "非粤T号牌已注册车辆需上传中山属地证明" {
		t.Fatalf("validate() error = %v, want document error", err)
	}
}

func TestCreateEnforcesAnnualLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New(path)
	input := model.ReservationInput{Applicant: "年度测试投保人", Phone: "13800138000", Consent: true, Registered: false}
	for i := 0; i < 3; i++ {
		if _, err := s.Create(input); err != nil {
			t.Fatalf("Create() attempt %d error = %v", i+1, err)
		}
	}
	if _, err := s.Create(input); err == nil || err.Error() != "同一投保人每年最多预约3次" {
		t.Fatalf("Create() fourth attempt error = %v, want annual limit error", err)
	}
}

func TestApplyUpdateRequiresReasonAndStoresPolicy(t *testing.T) {
	item := model.Reservation{Status: "待审核"}
	if err := applyUpdate(&item, model.StatusUpdate{Status: "待补充资料"}); err == nil {
		t.Fatal("applyUpdate() accepted missing supplement reason")
	}
	if err := applyUpdate(&item, model.StatusUpdate{Status: "承保成功", Insurer: "中国人民财产保险", PolicyNo: "P-001", Premium: 860, PolicyStart: "2026-12-23", PolicyEnd: "2027-12-22"}); err != nil {
		t.Fatalf("applyUpdate() error = %v", err)
	}
	if item.Status != "承保成功" || item.PolicyNo != "P-001" || item.Premium != 860 || len(item.Timeline) != 1 {
		t.Fatalf("applyUpdate() did not store policy result: %+v", item)
	}
}

func TestAppendDocumentsReopensSupplementReservation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New(path)
	created, err := s.Create(model.ReservationInput{Applicant: "补充材料测试", Phone: "13800138000", Consent: true, Registered: false})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	updated, err := s.Update(created.ID, model.StatusUpdate{Status: "待补充资料", Reason: "请补充属地证明"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	updated, err = s.AppendDocuments(updated.ID, []model.Document{{Name: "proof.pdf", Kind: "补充材料"}})
	if err != nil {
		t.Fatalf("AppendDocuments() error = %v", err)
	}
	if updated.Status != "待审核" || len(updated.Documents) != 1 || updated.ReviewReason != "" || updated.Timeline[len(updated.Timeline)-1].Title != "补充材料已提交" {
		t.Fatalf("AppendDocuments() result = %+v", updated)
	}
}

func TestQueryRequiresMatchingReservationAndPhone(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "state.json"))
	created, err := s.Create(model.ReservationInput{Applicant: "查询测试", Phone: "13800138000", Consent: true, Registered: false})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, ok := s.Query(created.ID, "13800138001"); ok {
		t.Fatal("Query() matched a reservation with the wrong phone")
	}
	if got, ok := s.Query(created.ID, "13800138000"); !ok || got.ID != created.ID {
		t.Fatalf("Query() = %+v, %v, want matching reservation", got, ok)
	}
}

func TestDecorateMarksOldActiveReservationOverdue(t *testing.T) {
	item := model.Reservation{Status: "待审核", AcceptedFor: time.Now().AddDate(0, 0, -3).Format(dateLayout)}
	if !decorate(item).Overdue {
		t.Fatal("decorate() did not mark an old active reservation overdue")
	}
	item.Status = "承保成功"
	if decorate(item).Overdue {
		t.Fatal("decorate() marked a completed reservation overdue")
	}
}

func TestNoticesSupportReadStateAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New(path)
	notices := s.Notices("", "")
	if len(notices) == 0 {
		t.Fatal("Notices() returned no notices for seeded reservations")
	}
	target := notices[0]
	updated, ok, err := s.MarkNoticeRead(target.ID)
	if err != nil || !ok || !updated.Read {
		t.Fatalf("MarkNoticeRead() = %+v, %v, %v", updated, ok, err)
	}
	if unread := s.Notices("unread", ""); len(unread) != len(notices)-1 {
		t.Fatalf("unread notices = %d, want %d", len(unread), len(notices)-1)
	}

	reloaded := New(path)
	read := reloaded.Notices("read", "")
	if len(read) != 1 || read[0].ID != target.ID {
		t.Fatalf("persisted read notices = %+v, want %s", read, target.ID)
	}
}

func TestAuditLogsTrackBusinessActionsAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New(path)
	created, err := s.Create(model.ReservationInput{Applicant: "审计测试", Phone: "13800138000", Consent: true, Registered: false})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := s.Update(created.ID, model.StatusUpdate{Status: "审核通过待分派"}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	logs := s.AuditLogs("", "", created.ID)
	if len(logs) < 2 {
		t.Fatalf("AuditLogs() = %+v, want create and update records", logs)
	}
	foundUpdate := false
	for _, item := range logs {
		if item.Action == "工单状态更新" && item.TargetID == created.ID {
			foundUpdate = true
		}
	}
	if !foundUpdate {
		t.Fatalf("audit logs do not contain update action = %+v", logs)
	}

	reloaded := New(path)
	if got := reloaded.AuditLogs("预约创建", "预约", created.ID); len(got) != 1 {
		t.Fatalf("persisted create audit logs = %+v", got)
	}
}

func TestExceptionStatusRequiresReasonAndCanReopen(t *testing.T) {
	item := model.Reservation{Status: "已关闭"}
	if err := applyUpdate(&item, model.StatusUpdate{Status: "人工复核"}); err == nil {
		t.Fatal("applyUpdate() accepted missing exception reason")
	}
	if err := applyUpdate(&item, model.StatusUpdate{Status: "人工复核", Reason: "客户提出申诉"}); err != nil {
		t.Fatalf("applyUpdate() error = %v", err)
	}
	if item.Status != "人工复核" {
		t.Fatalf("status = %s, want 人工复核", item.Status)
	}
}

func TestIntegrationLogIdempotency(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "state.json"))
	first, duplicate, err := s.RecordIntegrationLog(model.IntegrationLog{ReservationID: "ZSTB-1", Insurer: "测试保险公司", Event: "承保结果回传", IdempotencyKey: "key-1", Status: "received"})
	if err != nil || duplicate || first.ID == "" {
		t.Fatalf("first integration log = %+v, duplicate=%v, err=%v", first, duplicate, err)
	}
	second, duplicate, err := s.RecordIntegrationLog(model.IntegrationLog{ReservationID: "ZSTB-1", Insurer: "测试保险公司", Event: "承保结果回传", IdempotencyKey: "key-1", Status: "received"})
	if err != nil || !duplicate || second.ID != first.ID {
		t.Fatalf("duplicate integration log = %+v, duplicate=%v, err=%v", second, duplicate, err)
	}
}

func TestSQLiteStorePersistsAndMigratesState(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "state.json")
	seed := New(jsonPath)
	created, err := seed.Create(model.ReservationInput{Applicant: "SQLite迁移测试", Phone: "13800138000", Consent: true})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	dbStore := New(filepath.Join(dir, "toubao.db"))
	if got, ok := dbStore.Get(created.ID); !ok || got.ID != created.ID {
		t.Fatalf("migrated reservation = %+v, ok=%v", got, ok)
	}
	if _, err := dbStore.Update(created.ID, model.StatusUpdate{Status: "待补充资料", Reason: "SQLite持久化测试"}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	reloaded := New(filepath.Join(dir, "toubao.db"))
	got, ok := reloaded.Get(created.ID)
	if !ok || got.Status != "待补充资料" {
		t.Fatalf("reloaded reservation = %+v, ok=%v", got, ok)
	}
}

func TestSQLiteSessionPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.db")
	s := New(path)
	session := model.Session{Token: "token-1", Username: "admin", DisplayName: "协会管理员", Role: "admin", ExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339)}
	if err := s.SaveSession(session); err != nil {
		t.Fatalf("SaveSession() error = %v", err)
	}
	reloaded := New(path)
	got, ok := reloaded.FindSession("token-1")
	if !ok || got.Username != "admin" {
		t.Fatalf("FindSession() = %+v, ok=%v", got, ok)
	}
}

func TestRestoreSnapshotReplacesSQLiteState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restore.db")
	s := New(path)
	payload, err := s.ExportSnapshot()
	if err != nil {
		t.Fatalf("ExportSnapshot() error = %v", err)
	}
	if err := s.RestoreSnapshot(payload); err != nil {
		t.Fatalf("RestoreSnapshot() error = %v", err)
	}
	if got, ok := s.Get("ZSTB202612220001"); !ok || got.ID == "" {
		t.Fatalf("restored reservation = %+v, ok=%v", got, ok)
	}
}
