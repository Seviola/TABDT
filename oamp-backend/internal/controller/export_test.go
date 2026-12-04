package controller

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"oamp-backend/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func TestGetExportFilterByRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name      string
		role      any
		schoolID  any
		wantWhere string
		wantArgs  []interface{}
		wantOK    bool
	}{
		{name: "public", wantWhere: "school_id IS NULL", wantOK: true},
		{name: "admin", role: "admin", wantWhere: "school_id IS NOT NULL", wantOK: true},
		{name: "guru school 1", role: "guru", schoolID: float64(1), wantWhere: "school_id = ?", wantArgs: []interface{}{uint(1)}, wantOK: true},
		{name: "guru school 2", role: "guru", schoolID: float64(2), wantWhere: "school_id = ?", wantArgs: []interface{}{uint(2)}, wantOK: true},
		{name: "parent", role: "orang_tua", schoolID: float64(3), wantWhere: "school_id = ?", wantArgs: []interface{}{uint(3)}, wantOK: true},
		{name: "teacher without school", role: "guru", wantOK: false},
		{name: "unknown role", role: "unexpected", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(nil)
			if tt.role != nil {
				ctx.Set("role", tt.role)
			}
			if tt.schoolID != nil {
				ctx.Set("school_id", tt.schoolID)
			}
			where, args, ok := getExportFilter(ctx)
			if where != tt.wantWhere || ok != tt.wantOK {
				t.Fatalf("getExportFilter() = (%q, %v), want (%q, %v)", where, ok, tt.wantWhere, tt.wantOK)
			}
			if len(args) != len(tt.wantArgs) {
				t.Fatalf("got %d filter args, want %d", len(args), len(tt.wantArgs))
			}
			for i := range args {
				if args[i] != tt.wantArgs[i] {
					t.Errorf("filter arg %d = %#v, want %#v", i, args[i], tt.wantArgs[i])
				}
			}
		})
	}
}

func TestWriteLeaderboardHistoryColumnsRejectsExcelColumnOverflow(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	participants := []model.Participant{{UID: "UID-A"}}
	tooManyAttempts := make([]model.GameSession, maxExcelColumns-10)
	histories := map[string]sessionTimeHistory{"UID-A": {Training: tooManyAttempts}}

	err := writeLeaderboardHistoryColumns(f, "Sheet1", nil, participants, histories, 0)
	if err == nil || !strings.Contains(err.Error(), "batas Excel") {
		t.Fatalf("expected clear Excel column limit error, got %v", err)
	}
	if value, readErr := f.GetCellValue("Sheet1", "L1"); readErr != nil {
		t.Fatalf("read first history header: %v", readErr)
	} else if value != "" {
		t.Fatalf("overflow should be detected before writing headers, got %q", value)
	}
}

func TestSortParticipantsForExcelUsesNumericGradeThenCaseInsensitiveNameAndUID(t *testing.T) {
	participants := []model.Participant{
		{ID: 4, UID: "UID-Z", Name: "Ada", Grade: "10"},
		{ID: 3, UID: "UID-B", Name: "andi", Grade: "2"},
		{ID: 2, UID: "UID-2", Name: "Budi", Grade: "2"},
		{ID: 1, UID: "UID-A", Name: "Andi", Grade: "2"},
	}

	sortParticipantsForExcel(participants)
	wantUIDs := []string{"UID-A", "UID-B", "UID-2", "UID-Z"}
	for i, wantUID := range wantUIDs {
		if participants[i].UID != wantUID {
			t.Fatalf("participant at row %d has UID %q, want %q", i, participants[i].UID, wantUID)
		}
	}
}

func TestLeaderboardExcelIncludesUnplayedParticipantsInClassNameOrder(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Leaderboard")

	participants := []model.Participant{
		{ID: 4, UID: "UID-Z", Name: "Ada", Age: 10, Grade: "10", Gender: "female"},
		{ID: 3, UID: "UID-B", Name: "andi", Age: 8, Grade: "2", Gender: "female"},
		{ID: 2, UID: "UID-2", Name: "Budi", Age: 9, Grade: "2", Gender: "male"},
		{ID: 1, UID: "UID-A", Name: "Andi", Age: 8, Grade: "2", Gender: "male"},
	}
	sortParticipantsForExcel(participants)
	entries := []LeaderboardEntry{{
		Rank: 7, ParticipantID: 2, UID: "UID-2", Name: "Budi", Gender: "male", Grade: "2", Age: 9,
		Score: 81.5, TotalTime: 42.25, LevelReached: 6, VisuoSpatialFit: 0.8, DexterityScore: 75.0,
	}}
	histories := map[string]sessionTimeHistory{
		"UID-2": {
			Training:    []model.GameSession{{ID: 1, ParticipantID: 2, Mode: "training", TotalTime: 55}},
			Competition: []model.GameSession{{ID: 2, ParticipantID: 2, Mode: "competition", TotalTime: 44}},
		},
	}

	if err := populateLeaderboardSheetWithAllParticipants(f, "Leaderboard", entries, participants, histories, 0); err != nil {
		t.Fatalf("populate leaderboard with all participants: %v", err)
	}
	wantRows := []struct {
		name, uid, grade, rank string
	}{
		{name: "Andi", uid: "UID-A", grade: "2", rank: ""},
		{name: "andi", uid: "UID-B", grade: "2", rank: ""},
		{name: "Budi", uid: "UID-2", grade: "2", rank: "7"},
		{name: "Ada", uid: "UID-Z", grade: "10", rank: ""},
	}
	for i, want := range wantRows {
		row := i + 2
		assertExcelCell(t, f, "Leaderboard", fmt.Sprintf("A%d", row), want.rank)
		assertExcelCell(t, f, "Leaderboard", fmt.Sprintf("B%d", row), want.name)
		assertExcelCell(t, f, "Leaderboard", fmt.Sprintf("C%d", row), want.uid)
		assertExcelCell(t, f, "Leaderboard", fmt.Sprintf("E%d", row), want.grade)
	}
	assertExcelCell(t, f, "Leaderboard", "G2", "")
	assertExcelCell(t, f, "Leaderboard", "H2", "")
	assertExcelCell(t, f, "Leaderboard", "G4", "81.5")
	assertExcelCell(t, f, "Leaderboard", "H4", "42.25")
	assertExcelCell(t, f, "Leaderboard", "L1", "TotalTimeLatihan1")
	assertExcelCell(t, f, "Leaderboard", "M1", "TotalTimeKompetisi1")
	assertExcelCell(t, f, "Leaderboard", "L2", "")
	assertExcelCell(t, f, "Leaderboard", "M2", "")
	assertExcelCell(t, f, "Leaderboard", "L4", "55")
	assertExcelCell(t, f, "Leaderboard", "M4", "44")
}

func TestFullDataWorkbookIncludesParticipantsWhenLeaderboardHasNoEntries(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "GameResults")

	participants := []model.Participant{
		{ID: 2, UID: "UID-B", Name: "Budi", Age: 9, Grade: "2", Gender: "male"},
		{ID: 1, UID: "UID-A", Name: "Andi", Age: 8, Grade: "2", Gender: "male"},
	}
	sortParticipantsForExcel(participants)
	if err := appendLeaderboardSheetWithAllParticipants(f, nil, participants, map[string]sessionTimeHistory{}); err != nil {
		t.Fatalf("append leaderboard sheet: %v", err)
	}

	assertExcelCell(t, f, "Leaderboard", "B2", "Andi")
	assertExcelCell(t, f, "Leaderboard", "C2", "UID-A")
	assertExcelCell(t, f, "Leaderboard", "B3", "Budi")
	assertExcelCell(t, f, "Leaderboard", "A2", "")
	assertExcelCell(t, f, "Leaderboard", "G2", "")
	assertExcelCell(t, f, "Leaderboard", "H2", "")
}

func TestAdminSchoolColumnFollowsAllSessionHistoryColumns(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Leaderboard")
	participants := []model.Participant{
		{ID: 1, UID: "UID-A", Name: "Andi", Grade: "2"},
		{ID: 2, UID: "UID-B", Name: "Budi", Grade: "2"},
	}
	histories := map[string]sessionTimeHistory{
		"UID-A": {
			Training:    []model.GameSession{{TotalTime: 12}},
			Competition: []model.GameSession{{TotalTime: 10}, {TotalTime: 9}},
		},
	}

	if err := populateLeaderboardSheetWithAllParticipants(f, "Leaderboard", nil, participants, histories, 0); err != nil {
		t.Fatalf("populate leaderboard: %v", err)
	}
	if err := appendAdminSchoolColumn(f, "Leaderboard", "admin", participants, histories, map[uint]string{1: "Sekolah Merah"}, 0); err != nil {
		t.Fatalf("append Admin school column: %v", err)
	}

	assertExcelCell(t, f, "Leaderboard", "L1", "TotalTimeLatihan1")
	assertExcelCell(t, f, "Leaderboard", "M1", "TotalTimeKompetisi1")
	assertExcelCell(t, f, "Leaderboard", "N1", "TotalTimeKompetisi2")
	assertExcelCell(t, f, "Leaderboard", "O1", "Asal Sekolah")
	assertExcelCell(t, f, "Leaderboard", "O2", "Sekolah Merah")
	assertExcelCell(t, f, "Leaderboard", "O3", "-")
	assertExcelCell(t, f, "Leaderboard", "B3", "Budi")
	assertExcelCell(t, f, "Leaderboard", "G3", "")
	assertExcelCell(t, f, "Leaderboard", "L3", "")
}

func TestAdminSchoolColumnIsOmittedForTeacherAndParent(t *testing.T) {
	for _, role := range []string{"guru", "orang_tua"} {
		t.Run(role, func(t *testing.T) {
			f := excelize.NewFile()
			defer f.Close()
			participants := []model.Participant{{ID: 1, UID: "UID-A"}}
			if err := appendAdminSchoolColumn(f, "Sheet1", role, participants, nil, map[uint]string{1: "Sekolah Merah"}, 0); err != nil {
				t.Fatalf("append school column for %s: %v", role, err)
			}
			assertExcelCell(t, f, "Sheet1", "L1", "")
		})
	}
}

func TestAdminSchoolColumnRejectsExcelColumnOverflow(t *testing.T) {
	participants := []model.Participant{{ID: 1, UID: "UID-A"}}
	histories := map[string]sessionTimeHistory{
		"UID-A": {Training: make([]model.GameSession, maxExcelColumns-11)},
	}
	f := excelize.NewFile()
	defer f.Close()

	err := appendAdminSchoolColumn(f, "Sheet1", "admin", participants, histories, map[uint]string{}, 0)
	if err == nil || !strings.Contains(err.Error(), "batas maksimal") {
		t.Fatalf("expected clear Excel column limit error, got %v", err)
	}
}

func TestGroupExportSessionHistoriesChronologicalAndSeparated(t *testing.T) {
	first := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	third := second.Add(time.Hour)
	rows := []model.GameSession{
		{ID: 30, ParticipantID: 101, Mode: "training", TotalTime: 42, CreatedAt: third},
		{ID: 8, ParticipantID: 101, Mode: "training", TotalTime: 50, CreatedAt: first},
		{ID: 5, ParticipantID: 101, Mode: "training", TotalTime: 52, CreatedAt: first},
		{ID: 12, ParticipantID: 101, Mode: "competition", TotalTime: 47, CreatedAt: second},
		{ID: 18, ParticipantID: 202, Mode: "competition", TotalTime: 39, CreatedAt: first},
		{ID: 19, ParticipantID: 303, Mode: "unknown-mode", TotalTime: 99, CreatedAt: first},
	}
	uidByParticipantID := map[uint]string{101: "UID-A", 202: "UID-B", 303: "UID-EMPTY"}
	histories := groupExportSessionHistories(rows, uidByParticipantID)

	historyA := histories["UID-A"]
	if len(historyA.Training) != 3 || historyA.Training[0].ID != 5 || historyA.Training[1].ID != 8 || historyA.Training[2].ID != 30 {
		t.Fatalf("training attempts not stably chronological: %#v", historyA.Training)
	}
	if historyA.Training[0].TotalTime != 52 || len(historyA.Competition) != 1 || historyA.Competition[0].TotalTime != 47 {
		t.Fatalf("mode histories mixed or lost: %#v", historyA)
	}
	historyB := histories["UID-B"]
	if len(historyB.Training) != 0 || len(historyB.Competition) != 1 || historyB.Competition[0].TotalTime != 39 {
		t.Fatalf("UID-B history was not isolated: %#v", historyB)
	}
	if _, exists := histories["UID-EMPTY"]; exists {
		t.Fatal("unrecognized mode should not be placed in a training or competition history")
	}
	if _, exists := histories["UID-NO-SESSIONS"]; exists {
		t.Fatal("participant without sessions should have no attempt data")
	}
}

func TestExportExcelLeaderboardWorkbookIncludesUnboundedSessionHistory(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Leaderboard")
	oldHeaders := []string{"Rank", "Name", "UID", "Gender", "Grade", "Age", "Score", "TotalTime", "LevelReached", "VisuoSpatialFit", "DexterityScore"}

	participants := []model.Participant{
		{ID: 1, UID: "UID-A", Name: "A"},
		{ID: 2, UID: "UID-B", Name: "B"},
		{ID: 3, UID: "UID-EMPTY", Name: "Empty"},
	}
	entries := []LeaderboardEntry{
		{Rank: 1, ParticipantID: 1, UID: "UID-A", Name: "A"},
		{Rank: 2, ParticipantID: 2, UID: "UID-B", Name: "B"},
		{Rank: 3, ParticipantID: 3, UID: "UID-EMPTY", Name: "Empty"},
	}
	start := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	sessions := make([]model.GameSession, 0, 103)
	for attempt := 1; attempt <= 100; attempt++ {
		sessions = append(sessions, model.GameSession{
			ID: uint(attempt), ParticipantID: 1, Mode: "training", TotalTime: float64(attempt) + 0.25,
			CreatedAt: start.Add(time.Duration(attempt) * time.Minute),
		})
	}
	sessions = append(sessions,
		model.GameSession{ID: 101, ParticipantID: 1, Mode: "competition", TotalTime: 47.5, CreatedAt: start},
		model.GameSession{ID: 102, ParticipantID: 2, Mode: "competition", TotalTime: 45.5, CreatedAt: start},
		model.GameSession{ID: 103, ParticipantID: 2, Mode: "competition", TotalTime: 44.5, CreatedAt: start.Add(time.Hour)},
	)
	histories := groupExportSessionHistories(sessions, map[uint]string{1: "UID-A", 2: "UID-B", 3: "UID-EMPTY"})
	if err := populateLeaderboardSheet(f, "Leaderboard", entries, participants, histories, 0); err != nil {
		t.Fatalf("populate Leaderboard: %v", err)
	}

	data, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("serialize export workbook: %v", err)
	}
	workbook, err := excelize.OpenReader(bytes.NewReader(data.Bytes()))
	if err != nil {
		t.Fatalf("open serialized export workbook: %v", err)
	}
	defer workbook.Close()

	for col, want := range oldHeaders {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		assertExcelCell(t, workbook, "Leaderboard", cell, want)
	}
	lastTrainingColumn, _ := excelize.CoordinatesToCellName(11+100, 1)
	firstCompetitionColumn, _ := excelize.CoordinatesToCellName(11+100+1, 1)
	lastCompetitionColumn, _ := excelize.CoordinatesToCellName(11+100+2, 1)
	assertExcelCell(t, workbook, "Leaderboard", "L1", "TotalTimeLatihan1")
	assertExcelCell(t, workbook, "Leaderboard", lastTrainingColumn, "TotalTimeLatihan100")
	assertExcelCell(t, workbook, "Leaderboard", firstCompetitionColumn, "TotalTimeKompetisi1")
	assertExcelCell(t, workbook, "Leaderboard", lastCompetitionColumn, "TotalTimeKompetisi2")
	assertExcelCell(t, workbook, "Leaderboard", "A2", "1")
	assertExcelCell(t, workbook, "Leaderboard", "C2", "UID-A")
	assertExcelCell(t, workbook, "Leaderboard", "L2", "1.25")
	assertExcelCell(t, workbook, "Leaderboard", lastTrainingColumn[:len(lastTrainingColumn)-1]+"2", "100.25")
	assertExcelCell(t, workbook, "Leaderboard", firstCompetitionColumn[:len(firstCompetitionColumn)-1]+"2", "47.5")
	assertExcelCell(t, workbook, "Leaderboard", firstCompetitionColumn[:len(firstCompetitionColumn)-1]+"3", "45.5")
	assertExcelCell(t, workbook, "Leaderboard", lastCompetitionColumn[:len(lastCompetitionColumn)-1]+"2", "")
	assertExcelCell(t, workbook, "Leaderboard", lastCompetitionColumn[:len(lastCompetitionColumn)-1]+"3", "44.5")
	assertExcelCell(t, workbook, "Leaderboard", "L3", "")
	assertExcelCell(t, workbook, "Leaderboard", "L4", "")
	assertExcelCell(t, workbook, "Leaderboard", firstCompetitionColumn[:len(firstCompetitionColumn)-1]+"4", "")

	// A later export recalculates the structure when a new attempt is added.
	sessions = append(sessions, model.GameSession{
		ID: 104, ParticipantID: 1, Mode: "training", TotalTime: 101.25, CreatedAt: start.Add(101 * time.Minute),
	})
	updatedHistories := groupExportSessionHistories(sessions, map[uint]string{1: "UID-A", 2: "UID-B", 3: "UID-EMPTY"})
	updatedWorkbook := excelize.NewFile()
	defer updatedWorkbook.Close()
	updatedWorkbook.SetSheetName("Sheet1", "Leaderboard")
	if err := populateLeaderboardSheet(updatedWorkbook, "Leaderboard", entries, participants, updatedHistories, 0); err != nil {
		t.Fatalf("populate updated Leaderboard: %v", err)
	}
	updatedLastTrainingColumn, _ := excelize.CoordinatesToCellName(11+101, 1)
	assertExcelCell(t, updatedWorkbook, "Leaderboard", updatedLastTrainingColumn, "TotalTimeLatihan101")
	assertExcelCell(t, updatedWorkbook, "Leaderboard", updatedLastTrainingColumn[:len(updatedLastTrainingColumn)-1]+"2", "101.25")
}

func assertExcelCell(t *testing.T, f *excelize.File, sheet, cell, want string) {
	t.Helper()
	value, err := f.GetCellValue(sheet, cell)
	if err != nil {
		t.Fatalf("read %s!%s: %v", sheet, cell, err)
	}
	if value != want {
		t.Errorf("%s!%s = %q, want %q", sheet, cell, value, want)
	}
}
