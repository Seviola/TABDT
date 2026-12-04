package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"oamp-backend/internal/config"
	"oamp-backend/internal/model"
	"oamp-backend/pkg/response"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

type sessionTimeHistory struct {
	Training    []model.GameSession
	Competition []model.GameSession
}

const maxExcelColumns = 16384

// fetchExportSessionHistories loads every stored session for the selected
// participants and keeps each mode in stable chronological order.
func fetchExportSessionHistories(participants []model.Participant) (map[string]sessionTimeHistory, error) {
	histories := make(map[string]sessionTimeHistory, len(participants))
	if len(participants) == 0 {
		return histories, nil
	}

	participantIDs := make([]uint, 0, len(participants))
	uidByParticipantID := make(map[uint]string, len(participants))
	for _, participant := range participants {
		participantIDs = append(participantIDs, participant.ID)
		uidByParticipantID[participant.ID] = participant.UID
	}

	var sessions []model.GameSession
	if err := config.DB.Where("participant_id IN ?", participantIDs).
		Order("created_at ASC").Order("id ASC").Find(&sessions).Error; err != nil {
		return nil, err
	}

	histories = groupExportSessionHistories(sessions, uidByParticipantID)
	trainingCount, competitionCount := 0, 0
	for _, history := range histories {
		trainingCount += len(history.Training)
		competitionCount += len(history.Competition)
	}
	log.Printf("[export-history] fetched=%d training=%d competition=%d participants=%d", len(sessions), trainingCount, competitionCount, len(participants))
	return histories, nil
}

func fetchParticipantSchoolNames(participants []model.Participant) (map[uint]string, error) {
	schoolNames := make(map[uint]string, len(participants))
	if len(participants) == 0 {
		return schoolNames, nil
	}

	participantIDs := make([]uint, 0, len(participants))
	for _, participant := range participants {
		participantIDs = append(participantIDs, participant.ID)
	}

	var rows []struct {
		ParticipantID uint   `gorm:"column:participant_id"`
		SchoolName    string `gorm:"column:school_name"`
	}
	err := config.DB.Table("participants AS p").
		Select("p.id AS participant_id, COALESCE(NULLIF(s.name, ''), '-') AS school_name").
		Joins("LEFT JOIN schools AS s ON s.id = p.school_id").
		Where("p.id IN ?", participantIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		schoolNames[row.ParticipantID] = row.SchoolName
	}
	return schoolNames, nil
}

func groupExportSessionHistories(sessions []model.GameSession, uidByParticipantID map[uint]string) map[string]sessionTimeHistory {
	sort.SliceStable(sessions, func(i, j int) bool {
		if sessions[i].CreatedAt.Equal(sessions[j].CreatedAt) {
			return sessions[i].ID < sessions[j].ID
		}
		return sessions[i].CreatedAt.Before(sessions[j].CreatedAt)
	})
	histories := make(map[string]sessionTimeHistory)
	for _, session := range sessions {
		uid := uidByParticipantID[session.ParticipantID]
		if uid == "" {
			log.Printf("[export-history] skipping session id=%d: participant UID not found", session.ID)
			continue
		}
		history := histories[uid]
		switch strings.ToLower(strings.TrimSpace(session.Mode)) {
		case "training", "normal", "latihan":
			history.Training = append(history.Training, session)
		case "competition", "tournament", "kompetisi":
			history.Competition = append(history.Competition, session)
		default:
			log.Printf("[export-history] skipping session id=%d uid=%s: unrecognized mode %q", session.ID, uid, session.Mode)
			continue
		}
		histories[uid] = history
	}
	return histories
}

func writeLeaderboardHistoryColumns(f *excelize.File, sheet string, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory, headerStyle int) error {
	maxTraining, maxCompetition := exportHistoryColumnCounts(participants, histories)
	if maxTraining+maxCompetition > maxExcelColumns-11 {
		return fmt.Errorf("riwayat sesi membutuhkan %d kolom tambahan; batas Excel adalah %d kolom", maxTraining+maxCompetition, maxExcelColumns-11)
	}

	col := 12 // The existing Leaderboard fields occupy columns A:K.
	for attempt := 1; attempt <= maxTraining; attempt++ {
		cell, err := excelize.CoordinatesToCellName(col, 1)
		if err != nil {
			return fmt.Errorf("buat kolom riwayat latihan ke-%d: %w", attempt, err)
		}
		if err := f.SetCellValue(sheet, cell, fmt.Sprintf("TotalTimeLatihan%d", attempt)); err != nil {
			return fmt.Errorf("tulis kolom riwayat latihan ke-%d: %w", attempt, err)
		}
		col++
	}
	for attempt := 1; attempt <= maxCompetition; attempt++ {
		cell, err := excelize.CoordinatesToCellName(col, 1)
		if err != nil {
			return fmt.Errorf("buat kolom riwayat kompetisi ke-%d: %w", attempt, err)
		}
		if err := f.SetCellValue(sheet, cell, fmt.Sprintf("TotalTimeKompetisi%d", attempt)); err != nil {
			return fmt.Errorf("tulis kolom riwayat kompetisi ke-%d: %w", attempt, err)
		}
		col++
	}
	if col > 12 && headerStyle != 0 {
		lastHeader, err := excelize.CoordinatesToCellName(col-1, 1)
		if err != nil {
			return fmt.Errorf("tentukan rentang header riwayat sesi: %w", err)
		}
		if err := f.SetCellStyle(sheet, "A1", lastHeader, headerStyle); err != nil {
			return fmt.Errorf("atur gaya header riwayat sesi: %w", err)
		}
	}

	for i, entry := range entries {
		history := histories[entry.UID]
		row := i + 2
		col = 12
		for _, session := range history.Training {
			cell, err := excelize.CoordinatesToCellName(col, row)
			if err != nil {
				return fmt.Errorf("buat sel durasi latihan UID %s percobaan %d: %w", entry.UID, col-11, err)
			}
			if err := f.SetCellValue(sheet, cell, session.TotalTime); err != nil {
				return fmt.Errorf("tulis durasi latihan UID %s percobaan %d: %w", entry.UID, col-11, err)
			}
			col++
		}
		col = 12 + maxTraining
		for _, session := range history.Competition {
			cell, err := excelize.CoordinatesToCellName(col, row)
			if err != nil {
				return fmt.Errorf("buat sel durasi kompetisi UID %s percobaan %d: %w", entry.UID, col-11-maxTraining, err)
			}
			if err := f.SetCellValue(sheet, cell, session.TotalTime); err != nil {
				return fmt.Errorf("tulis durasi kompetisi UID %s percobaan %d: %w", entry.UID, col-11-maxTraining, err)
			}
			col++
		}
	}
	return nil
}

func exportHistoryColumnCounts(participants []model.Participant, histories map[string]sessionTimeHistory) (int, int) {
	maxTraining, maxCompetition := 0, 0
	for _, participant := range participants {
		history := histories[participant.UID]
		if len(history.Training) > maxTraining {
			maxTraining = len(history.Training)
		}
		if len(history.Competition) > maxCompetition {
			maxCompetition = len(history.Competition)
		}
	}
	return maxTraining, maxCompetition
}

func appendAdminSchoolColumn(f *excelize.File, sheet, role string, participants []model.Participant, histories map[string]sessionTimeHistory, schoolNames map[uint]string, headerStyle int) error {
	if role != "admin" {
		return nil
	}

	maxTraining, maxCompetition := exportHistoryColumnCounts(participants, histories)
	column := 12 + maxTraining + maxCompetition
	if column > maxExcelColumns {
		return fmt.Errorf("kolom Asal Sekolah melewati batas maksimal %d kolom Excel", maxExcelColumns)
	}

	headerCell, err := excelize.CoordinatesToCellName(column, 1)
	if err != nil {
		return fmt.Errorf("tentukan kolom Asal Sekolah: %w", err)
	}
	if err := f.SetCellValue(sheet, headerCell, "Asal Sekolah"); err != nil {
		return fmt.Errorf("tulis header Asal Sekolah: %w", err)
	}
	if headerStyle != 0 {
		if err := f.SetCellStyle(sheet, headerCell, headerCell, headerStyle); err != nil {
			return fmt.Errorf("atur gaya header Asal Sekolah: %w", err)
		}
	}

	for i, participant := range participants {
		name := strings.TrimSpace(schoolNames[participant.ID])
		if name == "" {
			name = "-"
		}
		cell, err := excelize.CoordinatesToCellName(column, i+2)
		if err != nil {
			return fmt.Errorf("tentukan sel Asal Sekolah peserta %s: %w", participant.UID, err)
		}
		if err := f.SetCellValue(sheet, cell, name); err != nil {
			return fmt.Errorf("tulis Asal Sekolah peserta %s: %w", participant.UID, err)
		}
	}
	return nil
}

func populateLeaderboardSheet(f *excelize.File, sheet string, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory, headerStyle int) error {
	return populateLeaderboardSheetRows(f, sheet, entries, participants, histories, headerStyle, false)
}

func populateLeaderboardSheetWithAllParticipants(f *excelize.File, sheet string, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory, headerStyle int) error {
	return populateLeaderboardSheetRows(f, sheet, entries, participants, histories, headerStyle, true)
}

func populateLeaderboardSheetRows(f *excelize.File, sheet string, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory, headerStyle int, includeAllParticipants bool) error {
	rowHasResult := make([]bool, len(entries))
	for i := range rowHasResult {
		rowHasResult[i] = true
	}
	if includeAllParticipants {
		entries, rowHasResult = alignLeaderboardEntriesToParticipants(participants, entries)
	}

	headers := []string{"Rank", "Name", "UID", "Gender", "Grade", "Age", "Score", "TotalTime", "LevelReached", "VisuoSpatialFit", "DexterityScore"}
	lastHeader, err := excelize.CoordinatesToCellName(len(headers), 1)
	if err != nil {
		return err
	}
	for i, header := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return err
		}
	}
	if headerStyle != 0 {
		if err := f.SetCellStyle(sheet, "A1", lastHeader, headerStyle); err != nil {
			return err
		}
	}
	for i, entry := range entries {
		row := i + 2
		var values []interface{}
		if rowHasResult[i] {
			values = []interface{}{entry.Rank, entry.Name, entry.UID, entry.Gender, entry.Grade, entry.Age, entry.Score, entry.TotalTime, entry.LevelReached, entry.VisuoSpatialFit, entry.DexterityScore}
		} else {
			participant := participants[i]
			values = []interface{}{"", participant.Name, participant.UID, participant.Gender, participant.Grade, participant.Age, "", "", "", "", ""}
		}
		for col, value := range values {
			cell, err := excelize.CoordinatesToCellName(col+1, row)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sheet, cell, value); err != nil {
				return err
			}
		}
	}
	return writeLeaderboardHistoryColumns(f, sheet, entries, participants, histories, headerStyle)
}

func alignLeaderboardEntriesToParticipants(participants []model.Participant, entries []LeaderboardEntry) ([]LeaderboardEntry, []bool) {
	entriesByID := make(map[uint]LeaderboardEntry, len(entries))
	entriesByUID := make(map[string]LeaderboardEntry, len(entries))
	for _, entry := range entries {
		if _, exists := entriesByID[entry.ParticipantID]; !exists {
			entriesByID[entry.ParticipantID] = entry
		}
		if _, exists := entriesByUID[entry.UID]; !exists {
			entriesByUID[entry.UID] = entry
		}
	}

	orderedEntries := make([]LeaderboardEntry, 0, len(participants))
	rowHasResult := make([]bool, 0, len(participants))
	for _, participant := range participants {
		entry, hasResult := entriesByID[participant.ID]
		if !hasResult {
			entry, hasResult = entriesByUID[participant.UID]
		}
		if !hasResult {
			entry = LeaderboardEntry{
				ParticipantID: participant.ID,
				UID:           participant.UID,
				Name:          participant.Name,
				Gender:        participant.Gender,
				Grade:         participant.Grade,
				Age:           participant.Age,
			}
		}
		orderedEntries = append(orderedEntries, entry)
		rowHasResult = append(rowHasResult, hasResult)
	}
	return orderedEntries, rowHasResult
}

func sortParticipantsForExcel(participants []model.Participant) {
	sort.SliceStable(participants, func(i, j int) bool {
		leftGrade, leftHasNumber := gradeSortNumber(participants[i].Grade)
		rightGrade, rightHasNumber := gradeSortNumber(participants[j].Grade)
		if leftHasNumber != rightHasNumber {
			return leftHasNumber
		}
		if leftHasNumber && leftGrade != rightGrade {
			if len(leftGrade) != len(rightGrade) {
				return len(leftGrade) < len(rightGrade)
			}
			return leftGrade < rightGrade
		}

		leftGradeText := strings.ToLower(strings.TrimSpace(participants[i].Grade))
		rightGradeText := strings.ToLower(strings.TrimSpace(participants[j].Grade))
		if leftGradeText != rightGradeText {
			return leftGradeText < rightGradeText
		}

		leftName := strings.ToLower(strings.TrimSpace(participants[i].Name))
		rightName := strings.ToLower(strings.TrimSpace(participants[j].Name))
		if leftName != rightName {
			return leftName < rightName
		}
		if participants[i].UID != participants[j].UID {
			return participants[i].UID < participants[j].UID
		}
		return participants[i].ID < participants[j].ID
	})
}

func gradeSortNumber(grade string) (string, bool) {
	grade = strings.TrimSpace(grade)
	for start := 0; start < len(grade); start++ {
		if grade[start] < '0' || grade[start] > '9' {
			continue
		}
		end := start
		for end < len(grade) && grade[end] >= '0' && grade[end] <= '9' {
			end++
		}
		number := strings.TrimLeft(grade[start:end], "0")
		if number == "" {
			number = "0"
		}
		return number, true
	}
	return "", false
}

func appendLeaderboardSheet(f *excelize.File, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory) error {
	sheet := "Leaderboard"
	if _, err := f.NewSheet(sheet); err != nil {
		return err
	}
	return populateLeaderboardSheet(f, sheet, entries, participants, histories, 0)
}

func appendLeaderboardSheetWithAllParticipants(f *excelize.File, entries []LeaderboardEntry, participants []model.Participant, histories map[string]sessionTimeHistory) error {
	sheet := "Leaderboard"
	if _, err := f.NewSheet(sheet); err != nil {
		return err
	}
	return populateLeaderboardSheetWithAllParticipants(f, sheet, entries, participants, histories, 0)
}

func appendParticipantsSheet(f *excelize.File, participants []model.Participant) {
	sheet := "Participants"
	f.NewSheet(sheet)
	headers := []string{"ID", "UID", "Name", "Age", "Grade", "Gender", "Height", "Weight", "HeartRate", "GripStrength", "Dexterity"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}
	for i, participant := range participants {
		row := i + 2
		values := []interface{}{participant.ID, participant.UID, participant.Name, participant.Age, participant.Grade, participant.Gender, participant.Height, participant.Weight, participant.HeartRate, participant.GripStrength, participant.Dexterity}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			f.SetCellValue(sheet, cell, value)
		}
	}
}

func exportLeaderboardSchoolID(c *gin.Context) *uint {
	var leaderboardSchoolID *uint
	roleValue, roleExists := c.Get("role")
	schoolValue, schoolExists := c.Get("school_id")
	if !roleExists {
		return nil
	}
	role, _ := roleValue.(string)
	if role == "admin" {
		adminSchoolID := uint(0)
		return &adminSchoolID
	}
	if (role == "guru" || role == "orang_tua") && schoolExists && schoolValue != nil {
		switch id := schoolValue.(type) {
		case float64:
			schoolID := uint(id)
			leaderboardSchoolID = &schoolID
		case uint:
			leaderboardSchoolID = &id
		case int:
			schoolID := uint(id)
			leaderboardSchoolID = &schoolID
		case int64:
			schoolID := uint(id)
			leaderboardSchoolID = &schoolID
		}
	}
	return leaderboardSchoolID
}

func ExportExcel(c *gin.Context) {
	where, args, ok := getExportFilter(c)
	if !ok {
		response.Error(c, http.StatusForbidden, "Akun tidak memiliki akses export")
		return
	}

	log.Printf("[export-excel] filter=%s args=%v", where, args)
	f := excelize.NewFile()
	defer f.Close()

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#CCCCCC"}},
	})

	sheetLeaderboard := "Leaderboard"
	f.SetSheetName("Sheet1", sheetLeaderboard)

	entries, err := fetchLeaderboardWithError(0, nil, "", exportLeaderboardSchoolID(c))
	if err != nil {
		log.Printf("[export-excel] leaderboard query failed: %v", err)
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data leaderboard untuk export")
		return
	}

	sheetParticipants := "Participants"
	f.NewSheet(sheetParticipants)

	pHeaders := []string{"ID", "UID", "Name", "Age", "Grade", "Gender", "Height", "Weight", "HeartRate", "GripStrength", "Dexterity"}
	for i, h := range pHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetParticipants, cell, h)
	}
	f.SetCellStyle(sheetParticipants, "A1", fmt.Sprintf("%c1", 'A'+len(pHeaders)-1), headerStyle)

	var participants []model.Participant
	if err := config.DB.
		Where(where, args...).
		Order("id asc").
		Find(&participants).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
		return
	}
	sortParticipantsForExcel(participants)
	log.Printf("[export-excel] participants filtered=%d", len(participants))
	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	var schoolNames map[uint]string
	if role == "admin" {
		schoolNames, err = fetchParticipantSchoolNames(participants)
		if err != nil {
			log.Printf("[export-excel] school name query failed: %v", err)
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil asal sekolah peserta")
			return
		}
	}
	histories, err := fetchExportSessionHistories(participants)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil riwayat waktu sesi")
		return
	}
	if err := populateLeaderboardSheetWithAllParticipants(f, sheetLeaderboard, entries, participants, histories, headerStyle); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambahkan riwayat waktu ke sheet Leaderboard")
		return
	}
	if err := appendAdminSchoolColumn(f, sheetLeaderboard, role, participants, histories, schoolNames, headerStyle); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambahkan asal sekolah ke sheet Leaderboard")
		return
	}

	for i, p := range participants {
		row := i + 2
		f.SetCellValue(sheetParticipants, fmt.Sprintf("A%d", row), p.ID)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("B%d", row), p.UID)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("C%d", row), p.Name)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("D%d", row), p.Age)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("E%d", row), p.Grade)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("F%d", row), p.Gender)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("G%d", row), p.Height)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("H%d", row), p.Weight)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("I%d", row), p.HeartRate)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("J%d", row), p.GripStrength)
		f.SetCellValue(sheetParticipants, fmt.Sprintf("K%d", row), p.Dexterity)
	}

	sheetSessions := "Sessions"
	f.NewSheet(sheetSessions)

	sHeaders := []string{"ID", "ParticipantID", "Mode", "LevelReached", "TotalTime", "Score", "CognitiveAge", "VisuoSpatialFit", "DexterityScore", "CreatedAt"}
	for i, h := range sHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetSessions, cell, h)
	}
	f.SetCellStyle(sheetSessions, "A1", fmt.Sprintf("%c1", 'A'+len(sHeaders)-1), headerStyle)

	var sessions []model.GameSession
	if len(participants) > 0 {
		participantIDs := make([]uint, 0, len(participants))

		for _, participant := range participants {
			participantIDs = append(participantIDs, participant.ID)
		}

		if err := config.DB.
			Where("participant_id IN ?", participantIDs).
			Order("id asc").
			Find(&sessions).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil data sesi")
			return
		}
	}

	for i, s := range sessions {
		row := i + 2
		f.SetCellValue(sheetSessions, fmt.Sprintf("A%d", row), s.ID)
		f.SetCellValue(sheetSessions, fmt.Sprintf("B%d", row), s.ParticipantID)
		f.SetCellValue(sheetSessions, fmt.Sprintf("C%d", row), s.Mode)
		f.SetCellValue(sheetSessions, fmt.Sprintf("D%d", row), s.LevelReached)
		f.SetCellValue(sheetSessions, fmt.Sprintf("E%d", row), s.TotalTime)
		f.SetCellValue(sheetSessions, fmt.Sprintf("F%d", row), s.Score)
		f.SetCellValue(sheetSessions, fmt.Sprintf("G%d", row), s.CognitiveAge)
		f.SetCellValue(sheetSessions, fmt.Sprintf("H%d", row), s.VisuoSpatialFit)
		f.SetCellValue(sheetSessions, fmt.Sprintf("I%d", row), s.DexterityScore)
		f.SetCellValue(sheetSessions, fmt.Sprintf("J%d", row), s.CreatedAt.Format(time.RFC3339))
	}

	// ── Game Results (raw per-level data for analysis) ────────────────────
	sheetResults := "GameResults"
	f.NewSheet(sheetResults)

	rHeaders := []string{"UID", "Mode", "NickName", "Gender", "Age", "Task01", "Task02", "Task03", "Task04", "Task05", "Task06", "Task07", "Task08", "TaskAvg", "CognitiveAge", "VisuoSpatial", "CogAgeList", "VariantList", "ClientTs", "CreatedAt"}
	for i, h := range rHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetResults, cell, h)
	}
	f.SetCellStyle(sheetResults, "A1", fmt.Sprintf("%c1", 'A'+len(rHeaders)-1), headerStyle)

	var results []model.GameResult
	participantUIDs := make([]string, 0, len(participants))

	for _, participant := range participants {
		participantUIDs = append(participantUIDs, participant.UID)
	}

	if len(participantUIDs) > 0 {
		if err := config.DB.
			Where("uid IN ?", participantUIDs).
			Order("created_at desc").
			Find(&results).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil data hasil permainan")
			return
		}
	}

	for i, r := range results {
		row := i + 2
		varJSON, _ := json.Marshal(r.VariantList)
		cogJSON, _ := json.Marshal(r.CogAgeList)
		f.SetCellValue(sheetResults, fmt.Sprintf("A%d", row), r.UID)
		f.SetCellValue(sheetResults, fmt.Sprintf("B%d", row), r.Mode)
		f.SetCellValue(sheetResults, fmt.Sprintf("C%d", row), r.NickName)
		f.SetCellValue(sheetResults, fmt.Sprintf("D%d", row), r.Gender)
		f.SetCellValue(sheetResults, fmt.Sprintf("E%d", row), r.Age)
		f.SetCellValue(sheetResults, fmt.Sprintf("F%d", row), r.Task01)
		f.SetCellValue(sheetResults, fmt.Sprintf("G%d", row), r.Task02)
		f.SetCellValue(sheetResults, fmt.Sprintf("H%d", row), r.Task03)
		f.SetCellValue(sheetResults, fmt.Sprintf("I%d", row), r.Task04)
		f.SetCellValue(sheetResults, fmt.Sprintf("J%d", row), r.Task05)
		f.SetCellValue(sheetResults, fmt.Sprintf("K%d", row), r.Task06)
		f.SetCellValue(sheetResults, fmt.Sprintf("L%d", row), r.Task07)
		f.SetCellValue(sheetResults, fmt.Sprintf("M%d", row), r.Task08)
		f.SetCellValue(sheetResults, fmt.Sprintf("N%d", row), r.TaskAvg)
		f.SetCellValue(sheetResults, fmt.Sprintf("O%d", row), r.CognitiveAge)
		f.SetCellValue(sheetResults, fmt.Sprintf("P%d", row), r.VisuoSpatial)
		f.SetCellValue(sheetResults, fmt.Sprintf("Q%d", row), string(cogJSON))
		f.SetCellValue(sheetResults, fmt.Sprintf("R%d", row), string(varJSON))
		f.SetCellValue(sheetResults, fmt.Sprintf("S%d", row), r.ClientTs)
		f.SetCellValue(sheetResults, fmt.Sprintf("T%d", row), r.CreatedAt.Format(time.RFC3339))
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate Excel")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=oamp-report.xlsx")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func ExportPDF(c *gin.Context) {
	where, args, ok := getExportFilter(c)
	if !ok {
		// Keep ExportPDF's prior public-scope fallback when no recognized
		// school scope is available.
		where, args = "school_id IS NULL", nil
	}
	var participants []model.Participant
	if err := config.DB.Where(where, args...).Order("id asc").Find(&participants).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
		return
	}
	histories, err := fetchExportSessionHistories(participants)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil riwayat waktu sesi")
		return
	}
	entries := fetchLeaderboard(0, nil, "", exportLeaderboardSchoolID(c))

	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 16)
	pdf.Cell(0, 10, "OAMP Leaderboard Report")
	pdf.Ln(14)

	if len(entries) == 0 {
		pdf.SetFont("Helvetica", "", 12)
		pdf.Cell(0, 10, "No game sessions recorded yet.")
	} else {
		headers := []string{"#", "Name", "Grade", "Age", "VisuoSpatial", "TotalTime", "Level", "Dexterity"}
		colWidths := []float64{10, 50, 20, 15, 35, 30, 20, 30}

		pdf.SetFont("Helvetica", "B", 10)
		pdf.SetFillColor(200, 200, 200)
		for i, h := range headers {
			pdf.CellFormat(colWidths[i], 8, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)

		pdf.SetFont("Helvetica", "", 10)
		for i, e := range entries {
			if i%2 == 0 {
				pdf.SetFillColor(240, 240, 240)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			row := []string{
				fmt.Sprintf("%d", e.Rank),
				e.Name,
				e.Grade,
				fmt.Sprintf("%d", e.Age),
				fmt.Sprintf("%.2f", e.VisuoSpatialFit),
				fmt.Sprintf("%.2f", e.TotalTime),
				fmt.Sprintf("%d", e.LevelReached),
				fmt.Sprintf("%.2f", e.DexterityScore),
			}
			for j, val := range row {
				pdf.CellFormat(colWidths[j], 7, val, "1", 0, "C", true, 0, "")
			}
			pdf.Ln(-1)
		}
	}

	// Keep the existing compact leaderboard page and add a chronological detail
	// page so all attempts remain readable without squeezing dynamic columns.
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 14)
	pdf.Cell(0, 10, "Riwayat Durasi Sesi")
	pdf.Ln(13)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(200, 200, 200)
	for _, cell := range []struct {
		width float64
		label string
	}{{14, "Rank"}, {28, "UID"}, {48, "Name"}, {26, "Mode"}, {20, "Attempt"}, {40, "Waktu Sesi"}, {25, "TotalTime"}} {
		pdf.CellFormat(cell.width, 7, cell.label, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetFont("Helvetica", "", 8)
	rankByUID := make(map[string]int, len(entries))
	for _, entry := range entries {
		rankByUID[entry.UID] = entry.Rank
	}
	for participantIndex, participant := range participants {
		history := histories[participant.UID]
		attempt := 0
		if len(history.Training) == 0 && len(history.Competition) == 0 {
			if participantIndex%2 == 0 {
				pdf.SetFillColor(255, 255, 255)
			} else {
				pdf.SetFillColor(240, 240, 240)
			}
			cells := []string{fmt.Sprintf("%d", rankByUID[participant.UID]), participant.UID, participant.Name, "", "", "", ""}
			widths := []float64{14, 28, 48, 26, 20, 40, 25}
			for i, value := range cells {
				pdf.CellFormat(widths[i], 6, value, "1", 0, "C", true, 0, "")
			}
			pdf.Ln(-1)
			continue
		}
		for _, group := range []struct {
			mode     string
			sessions []model.GameSession
		}{{"Latihan", history.Training}, {"Kompetisi", history.Competition}} {
			for i, session := range group.sessions {
				attempt++
				if attempt%2 == 0 {
					pdf.SetFillColor(255, 255, 255)
				} else {
					pdf.SetFillColor(240, 240, 240)
				}
				cells := []string{fmt.Sprintf("%d", rankByUID[participant.UID]), participant.UID, participant.Name, group.mode, fmt.Sprintf("%d", i+1), session.CreatedAt.Format("02/01/2006 15:04:05"), fmt.Sprintf("%.2f", session.TotalTime)}
				widths := []float64{14, 28, 48, 26, 20, 40, 25}
				for i, value := range cells {
					pdf.CellFormat(widths[i], 6, value, "1", 0, "C", true, 0, "")
				}
				pdf.Ln(-1)
			}
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate PDF")
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=oamp-leaderboard.pdf")
	c.Data(http.StatusOK, "application/pdf", buf.Bytes())
}

func ExportRapor(c *gin.Context) {
	uid := c.Param("uid")

	var participant model.Participant
	if err := config.DB.Where("uid = ?", uid).First(&participant).Error; err != nil {
		response.Error(c, http.StatusNotFound, "Participant not found")
		return
	}

	var sessions []model.GameSession
	config.DB.Where("participant_id = ?", participant.ID).Order("created_at asc").Order("id asc").Find(&sessions)

	var result model.GameResult
	config.DB.Where("uid = ?", uid).First(&result)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetAutoPageBreak(true, 15)

	// ── Branded Header ──────────────────────────────────────────────────
	red := [3]int{220, 38, 38}
	pdf.SetFillColor(red[0], red[1], red[2])
	pdf.Rect(0, 0, 210, 35, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 20)
	pdf.SetY(8)
	pdf.CellFormat(0, 10, "🧩  Otak Atik Merah Putih", "", 0, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetY(20)
	pdf.CellFormat(0, 5, "Block Design Test — Kartu Hasil Peserta", "", 0, "C", false, 0, "")
	pdf.Ln(40)

	// ── Avatar Circle ───────────────────────────────────────────────────
	initial := strings.ToUpper(string(participant.Name[0]))
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFillColor(red[0], red[1], red[2])
	pdf.Circle(105, 52, 10, "F")
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetY(48)
	pdf.CellFormat(0, 10, initial, "", 0, "C", false, 0, "")
	pdf.Ln(14)

	// ── Name + Meta ─────────────────────────────────────────────────────
	pdf.SetTextColor(30, 30, 30)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 8, participant.Name, "", 0, "C", false, 0, "")
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(100, 100, 100)
	pdf.CellFormat(0, 5, fmt.Sprintf("%s · %d tahun · %s · UID: %s", participant.Grade, participant.Age, participant.Gender, participant.UID), "", 0, "C", false, 0, "")
	pdf.Ln(10)

	// ── KPI Card ────────────────────────────────────────────────────────
	var bestScore float64
	var maxLevel int
	var avgCognitive int
	for _, s := range sessions {
		if s.Score > bestScore {
			bestScore = s.Score
		}
		if s.LevelReached > maxLevel {
			maxLevel = s.LevelReached
		}
	}
	if result.UID != "" {
		avgCognitive = int(result.CognitiveAge)
	}
	visuoSpatialStr := "—"
	if result.UID != "" {
		visuoSpatialStr = fmt.Sprintf("%.0f%%", result.VisuoSpatial)
	}
	pdf.SetDrawColor(red[0], red[1], red[2])
	pdf.SetFillColor(254, 242, 242)
	pdf.RoundedRect(15, pdf.GetY(), 180, 25, 3, "1234", "DF")

	kpiLabels := []string{"Skor Terbaik", "Level", "Usia Kognitif", "Visuo-Spatial"}
	kpiValues := []string{
		fmt.Sprintf("%.0f pts", bestScore),
		fmt.Sprintf("%d/8", maxLevel),
		fmt.Sprintf("%d th", avgCognitive),
		visuoSpatialStr,
	}
	kpiCellW := 45.0
	kpiBase := 15.0
	kpiY := pdf.GetY()
	for i := 0; i < 4; i++ {
		x := kpiBase + float64(i)*kpiCellW
		pdf.SetFillColor(red[0], red[1], red[2])
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.SetX(x)
		pdf.SetY(kpiY + 2)
		pdf.CellFormat(kpiCellW, 5, kpiLabels[i], "", 0, "C", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.SetX(x)
		pdf.SetY(kpiY + 7.5)
		pdf.CellFormat(kpiCellW, 6, kpiValues[i], "", 0, "C", false, 0, "")
	}
	pdf.Ln(30)

	// ── Biodata ─────────────────────────────────────────────────────────
	pdf.SetTextColor(30, 30, 30)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 7, "Biodata")
	pdf.Ln(8)
	pdf.SetFont("Helvetica", "", 10)
	bio := [][]string{
		{"Tinggi Badan", ifPositive(participant.Height, "%.1f cm", "")},
		{"Berat Badan", ifPositive(participant.Weight, "%.1f kg", "")},
		{"Kekuatan Grip", ifPositive(participant.GripStrength, "%.1f kg", "")},
		{"Dexterity", ifPositive(participant.Dexterity, "%.0f", "")},
	}
	for _, row := range bio {
		pdf.SetFont("Helvetica", "B", 10)
		pdf.CellFormat(40, 5, row[0], "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 10)
		pdf.CellFormat(50, 5, row[1], "", 0, "L", false, 0, "")
		pdf.Ln(6)
	}
	pdf.Ln(2)

	// ── Per-Level Breakdown ─────────────────────────────────────────────
	if result.UID != "" && (result.Task01+result.Task02+result.Task03+result.Task04+result.Task05+result.Task06+result.Task07+result.Task08) > 0 {
		pdf.SetFont("Helvetica", "B", 11)
		pdf.Cell(0, 7, "Waktu Per Level")
		pdf.Ln(8)
		tasks := []float64{result.Task01, result.Task02, result.Task03, result.Task04, result.Task05, result.Task06, result.Task07, result.Task08}
		for i := 0; i < 8; i++ {
			col := i % 4
			if col == 0 {
				pdf.SetX(15)
			}
			pdf.SetFont("Helvetica", "B", 9)
			pdf.SetTextColor(red[0], red[1], red[2])
			pdf.CellFormat(10, 6, fmt.Sprintf("L%d", i+1), "", 0, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 9)
			pdf.SetTextColor(30, 30, 30)
			pdf.CellFormat(32, 6, fmt.Sprintf("%.2fs", tasks[i]), "", 0, "L", false, 0, "")
			if col == 3 {
				pdf.Ln(7)
			}
		}
		pdf.Ln(12)
	}

	// ── Session History ─────────────────────────────────────────────────
	if len(sessions) > 0 {
		pdf.SetFont("Helvetica", "B", 11)
		pdf.Cell(0, 7, fmt.Sprintf("Riwayat Permainan (%d sesi)", len(sessions)))
		pdf.Ln(9)

		hdr := []string{"#", "Tanggal", "Mode", "Level", "TotalTime", "Skor"}
		hdrW := []float64{8, 38, 22, 15, 25, 22}
		pdf.SetFillColor(red[0], red[1], red[2])
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 9)
		for i, h := range hdr {
			pdf.CellFormat(hdrW[i], 7, h, "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)

		pdf.SetTextColor(30, 30, 30)
		pdf.SetFont("Helvetica", "", 9)
		for i, s := range sessions {
			if i%2 == 0 {
				pdf.SetFillColor(254, 242, 242)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			row := []string{
				fmt.Sprintf("%d", i+1),
				s.CreatedAt.Format("02/01/06 15:04"),
				s.Mode,
				fmt.Sprintf("%d", s.LevelReached),
				fmt.Sprintf("%.2f", s.TotalTime),
				fmt.Sprintf("%.0f", s.Score),
			}
			for j, val := range row {
				pdf.CellFormat(hdrW[j], 6, val, "1", 0, "C", true, 0, "")
			}
			pdf.Ln(-1)
		}
	} else {
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(150, 150, 150)
		pdf.Cell(0, 6, "Belum ada sesi permainan.")
	}

	// ── Footer ──────────────────────────────────────────────────────────
	pdf.Ln(8)
	pdf.SetDrawColor(red[0], red[1], red[2])
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(4)
	pdf.SetFont("Helvetica", "I", 8)
	pdf.SetTextColor(150, 150, 150)
	pdf.CellFormat(0, 5, fmt.Sprintf("Otak Atik Merah Putih © %d — Dicetak pada %s", time.Now().Year(), time.Now().Format("02 Jan 2006 15:04")), "", 0, "C", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate rapor")
		return
	}

	safeName := sanitizeFilename(participant.Name)
	filename := fmt.Sprintf("rapor-%s.pdf", safeName)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(http.StatusOK, "application/pdf", buf.Bytes())
}

var nonAlphaNum = regexp.MustCompile(`[^\w\-]`)

func sanitizeFilename(name string) string {
	s := strings.TrimSpace(name)
	s = strings.ReplaceAll(s, " ", "-")
	s = nonAlphaNum.ReplaceAllString(s, "")
	if s == "" {
		s = "unknown"
	}
	return s
}

func ifPositive(value float64, format, fallback string) string {
	if value > 0 {
		return fmt.Sprintf(format, value)
	}
	if fallback != "" {
		return fallback
	}
	return "—"
}

// ExportCSV — GET /api/v1/export/csv — downloadable ZIP of all data tables as CSV
func ExportCSV(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	// Sheet: GameResults (raw per-level data)
	f.SetSheetName("Sheet1", "GameResults")
	rHeaders := []string{"UID", "Mode", "NickName", "Gender", "Age", "Task01", "Task02", "Task03", "Task04", "Task05", "Task06", "Task07", "Task08", "TaskAvg", "CognitiveAge", "VisuoSpatial", "CogAgeList", "VariantList", "ClientTs", "CreatedAt"}
	for i, h := range rHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("GameResults", cell, h)
	}
	where, args, ok := getExportFilter(c)
	if !ok {
		response.Error(c, http.StatusForbidden, "Akun tidak memiliki akses export")
		return
	}

	log.Printf("[export-csv] filter=%s args=%v", where, args)

	var participants []model.Participant
	if err := config.DB.
		Where(where, args...).
		Order("id asc").
		Find(&participants).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
		return
	}
	sortParticipantsForExcel(participants)

	participantUIDs := make([]string, 0, len(participants))
	for _, participant := range participants {
		participantUIDs = append(participantUIDs, participant.UID)
	}

	var results []model.GameResult
	if len(participantUIDs) > 0 {
		if err := config.DB.
			Where("uid IN ?", participantUIDs).
			Order("created_at desc").
			Find(&results).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil data hasil permainan")
			return
		}
	}
	histories, err := fetchExportSessionHistories(participants)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil riwayat waktu sesi")
		return
	}
	if err := appendLeaderboardSheetWithAllParticipants(f, fetchLeaderboard(0, nil, "", exportLeaderboardSchoolID(c)), participants, histories); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambahkan riwayat waktu ke sheet Leaderboard")
		return
	}
	appendParticipantsSheet(f, participants)

	log.Printf("[export-csv] participants filtered=%d, results filtered=%d",
		len(participants),
		len(results),
	)
	for i, r := range results {
		row := i + 2
		varJSON, _ := json.Marshal(r.VariantList)
		cogJSON, _ := json.Marshal(r.CogAgeList)
		f.SetCellValue("GameResults", fmt.Sprintf("A%d", row), r.UID)
		f.SetCellValue("GameResults", fmt.Sprintf("B%d", row), r.Mode)
		f.SetCellValue("GameResults", fmt.Sprintf("C%d", row), r.NickName)
		f.SetCellValue("GameResults", fmt.Sprintf("D%d", row), r.Gender)
		f.SetCellValue("GameResults", fmt.Sprintf("E%d", row), r.Age)
		f.SetCellValue("GameResults", fmt.Sprintf("F%d", row), r.Task01)
		f.SetCellValue("GameResults", fmt.Sprintf("G%d", row), r.Task02)
		f.SetCellValue("GameResults", fmt.Sprintf("H%d", row), r.Task03)
		f.SetCellValue("GameResults", fmt.Sprintf("I%d", row), r.Task04)
		f.SetCellValue("GameResults", fmt.Sprintf("J%d", row), r.Task05)
		f.SetCellValue("GameResults", fmt.Sprintf("K%d", row), r.Task06)
		f.SetCellValue("GameResults", fmt.Sprintf("L%d", row), r.Task07)
		f.SetCellValue("GameResults", fmt.Sprintf("M%d", row), r.Task08)
		f.SetCellValue("GameResults", fmt.Sprintf("N%d", row), r.TaskAvg)
		f.SetCellValue("GameResults", fmt.Sprintf("O%d", row), r.CognitiveAge)
		f.SetCellValue("GameResults", fmt.Sprintf("P%d", row), r.VisuoSpatial)
		f.SetCellValue("GameResults", fmt.Sprintf("Q%d", row), string(cogJSON))
		f.SetCellValue("GameResults", fmt.Sprintf("R%d", row), string(varJSON))
		f.SetCellValue("GameResults", fmt.Sprintf("S%d", row), r.ClientTs)
		f.SetCellValue("GameResults", fmt.Sprintf("T%d", row), r.CreatedAt.Format(time.RFC3339))
	}

	// Sheet: Sessions
	f.NewSheet("Sessions")
	sHeaders := []string{"ID", "ParticipantID", "Mode", "LevelReached", "TotalTime", "CognitiveAge", "VisuoSpatialFit", "DexterityScore", "Score", "CreatedAt"}
	for i, h := range sHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sessions", cell, h)
	}
	var sessions []model.GameSession
	participantIDs := make([]uint, 0, len(participants))
	for _, participant := range participants {
		participantIDs = append(participantIDs, participant.ID)
	}

	if len(participantIDs) > 0 {
		if err := config.DB.
			Where("participant_id IN ?", participantIDs).
			Order("id asc").
			Find(&sessions).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil data sesi")
			return
		}
	}

	log.Printf("[export-csv] sessions filtered=%d", len(sessions))
	for i, s := range sessions {
		row := i + 2
		f.SetCellValue("Sessions", fmt.Sprintf("A%d", row), s.ID)
		f.SetCellValue("Sessions", fmt.Sprintf("B%d", row), s.ParticipantID)
		f.SetCellValue("Sessions", fmt.Sprintf("C%d", row), s.Mode)
		f.SetCellValue("Sessions", fmt.Sprintf("D%d", row), s.LevelReached)
		f.SetCellValue("Sessions", fmt.Sprintf("E%d", row), s.TotalTime)
		f.SetCellValue("Sessions", fmt.Sprintf("F%d", row), s.CognitiveAge)
		f.SetCellValue("Sessions", fmt.Sprintf("G%d", row), s.VisuoSpatialFit)
		f.SetCellValue("Sessions", fmt.Sprintf("H%d", row), s.DexterityScore)
		f.SetCellValue("Sessions", fmt.Sprintf("I%d", row), s.Score)
		f.SetCellValue("Sessions", fmt.Sprintf("J%d", row), s.CreatedAt.Format(time.RFC3339))
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate export")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=oamp-full-export.xlsx")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// SendExportToTelegram — POST /api/v1/export/telegram — generate Excel + send via Telegram
func SendExportToTelegram(c *gin.Context) {
	token := getEnv("TELEGRAM_BOT_TOKEN", "")
	chatID := getEnv("TELEGRAM_CHAT_ID", "")
	if token == "" || chatID == "" {
		response.Error(c, http.StatusBadRequest, "Telegram not configured")
		return
	}

	// Generate Excel in memory
	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", "GameResults")
	rHeaders := []string{"UID", "Mode", "NickName", "Gender", "Age", "Task01", "Task02", "Task03", "Task04", "Task05", "Task06", "Task07", "Task08", "TaskAvg", "CognitiveAge", "VisuoSpatial", "CogAgeList", "VariantList", "ClientTs", "CreatedAt"}
	for i, h := range rHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("GameResults", cell, h)
	}
	where, args, ok := getExportFilter(c)
	if !ok {
		response.Error(c, http.StatusForbidden, "Akun tidak memiliki akses export")
		return
	}

	log.Printf("[export-telegram] filter=%s args=%v", where, args)

	var participants []model.Participant
	if err := config.DB.
		Where(where, args...).
		Order("id asc").
		Find(&participants).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
		return
	}

	participantUIDs := make([]string, 0, len(participants))
	for _, participant := range participants {
		participantUIDs = append(participantUIDs, participant.UID)
	}

	var results []model.GameResult
	if len(participantUIDs) > 0 {
		if err := config.DB.
			Where("uid IN ?", participantUIDs).
			Order("created_at desc").
			Find(&results).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal mengambil data hasil permainan")
			return
		}
	}
	histories, err := fetchExportSessionHistories(participants)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil riwayat waktu sesi")
		return
	}
	if err := appendLeaderboardSheet(f, fetchLeaderboard(0, nil, "", exportLeaderboardSchoolID(c)), participants, histories); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambahkan riwayat waktu ke sheet Leaderboard")
		return
	}
	appendParticipantsSheet(f, participants)

	log.Printf(
		"[export-telegram] participants filtered=%d, results filtered=%d",
		len(participants),
		len(results),
	)
	for i, r := range results {
		row := i + 2
		varJSON, _ := json.Marshal(r.VariantList)
		cogJSON, _ := json.Marshal(r.CogAgeList)
		f.SetCellValue("GameResults", fmt.Sprintf("A%d", row), r.UID)
		f.SetCellValue("GameResults", fmt.Sprintf("B%d", row), r.Mode)
		f.SetCellValue("GameResults", fmt.Sprintf("C%d", row), r.NickName)
		f.SetCellValue("GameResults", fmt.Sprintf("D%d", row), r.Gender)
		f.SetCellValue("GameResults", fmt.Sprintf("E%d", row), r.Age)
		f.SetCellValue("GameResults", fmt.Sprintf("F%d", row), r.Task01)
		f.SetCellValue("GameResults", fmt.Sprintf("G%d", row), r.Task02)
		f.SetCellValue("GameResults", fmt.Sprintf("H%d", row), r.Task03)
		f.SetCellValue("GameResults", fmt.Sprintf("I%d", row), r.Task04)
		f.SetCellValue("GameResults", fmt.Sprintf("J%d", row), r.Task05)
		f.SetCellValue("GameResults", fmt.Sprintf("K%d", row), r.Task06)
		f.SetCellValue("GameResults", fmt.Sprintf("L%d", row), r.Task07)
		f.SetCellValue("GameResults", fmt.Sprintf("M%d", row), r.Task08)
		f.SetCellValue("GameResults", fmt.Sprintf("N%d", row), r.TaskAvg)
		f.SetCellValue("GameResults", fmt.Sprintf("O%d", row), r.CognitiveAge)
		f.SetCellValue("GameResults", fmt.Sprintf("P%d", row), r.VisuoSpatial)
		f.SetCellValue("GameResults", fmt.Sprintf("Q%d", row), string(cogJSON))
		f.SetCellValue("GameResults", fmt.Sprintf("R%d", row), string(varJSON))
		f.SetCellValue("GameResults", fmt.Sprintf("S%d", row), r.ClientTs)
		f.SetCellValue("GameResults", fmt.Sprintf("T%d", row), r.CreatedAt.Format(time.RFC3339))
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to generate Excel")
		return
	}

	// Send via Telegram (async, fire-and-forget)
	go func(data []byte) {
		url := fmt.Sprintf("https://api.telegram.org/bot%s/sendDocument", token)
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		w.WriteField("chat_id", chatID)
		w.WriteField("caption", "📊 OAMP Full Export — Game Results")
		part, _ := w.CreateFormFile("document", "oamp-export.xlsx")
		part.Write(data)
		w.Close()

		resp, err := http.Post(url, w.FormDataContentType(), &b)
		if err != nil {
			log.Printf("[telegram] export send failed: %v", err)
			return
		}
		resp.Body.Close()
		log.Printf("[telegram] export sent to chat %s", chatID)
	}(buf.Bytes())

	response.OKWithMessage(c, "Mengirim export ke Telegram...", nil)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getExportFilter(c *gin.Context) (string, []interface{}, bool) {
	roleValue, roleExists := c.Get("role")
	schoolValue, schoolExists := c.Get("school_id")

	role, _ := roleValue.(string)

	log.Printf(
		"[export-filter] role=%v roleExists=%v school_id=%v schoolExists=%v",
		role,
		roleExists,
		schoolValue,
		schoolExists,
	)

	// Tanpa role
	if !roleExists || role == "" {
		return "school_id IS NULL", nil, true
	}

	// Admin = semua data sekolah, tidak dengan data umum
	if role == "admin" {
		return "school_id IS NOT NULL", nil, true
	}

	// Guru dan orang tua = hanya sekolah dari akun tersebut
	if role == "guru" || role == "orang_tua" {
		if !schoolExists || schoolValue == nil {
			log.Printf("[export-filter] %s tidak memiliki school_id", role)
			return "", nil, false
		}

		switch id := schoolValue.(type) {
		case float64:
			return "school_id = ?", []interface{}{uint(id)}, true

		case uint:
			return "school_id = ?", []interface{}{id}, true

		case int:
			return "school_id = ?", []interface{}{uint(id)}, true

		case int64:
			return "school_id = ?", []interface{}{uint(id)}, true

		default:
			log.Printf(
				"[export-filter] tipe school_id tidak dikenali: %T (%v)",
				schoolValue,
				schoolValue,
			)
			return "", nil, false
		}
	}

	// Role tidak dikenal
	log.Printf("[export-filter] role tidak dikenal: %v", role)
	return "", nil, false
}
