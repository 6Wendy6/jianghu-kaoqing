package domain

import (
	"sort"
	"time"
)

type State struct {
	Roster         []Employee      `json:"roster"`
	MonthlyReports []MonthlyReport `json:"monthlyReports"`
	RuleGroups     []RuleGroup     `json:"ruleGroups"`
	Statistics     []Statistic     `json:"statistics"`
	Users          []User          `json:"users"`
	UpdatedAt      string          `json:"updatedAt"`
}

type Employee struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Account         string `json:"account"`
	Department      string `json:"department"`
	Position        string `json:"position"`
	PersonType      string `json:"personType"`
	AttendanceGroup string `json:"attendanceGroup"`
	NoStats         bool   `json:"noStats"`
	JoinDate        string `json:"joinDate"`
	LeaveDate       string `json:"leaveDate"`
	Status          string `json:"status"`
}

type MonthlyReport struct {
	ID           string             `json:"id"`
	Month        string             `json:"month"`
	FileName     string             `json:"fileName"`
	ImportedAt   string             `json:"importedAt"`
	People       int                `json:"people"`
	LateCount    int                `json:"lateCount"`
	MissingCount int                `json:"missingCount"`
	PatchCount   int                `json:"patchCount"`
	Details      []MonthlyDetail    `json:"details"`
	Summary      MonthlyReportStats `json:"summary"`
}

type MonthlyReportStats struct {
	FullAttendance int     `json:"fullAttendance"`
	DeductDays     float64 `json:"deductDays"`
	SpecialPeople  int     `json:"specialPeople"`
	NoStatsPeople  int     `json:"noStatsPeople"`
}

type MonthlyDetail struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Account         string  `json:"account"`
	Rule            string  `json:"rule"`
	RequiredDays    float64 `json:"requiredDays"`
	ActualDays      float64 `json:"actualDays"`
	LateCount       int     `json:"lateCount"`
	MissingPunch    int     `json:"missingPunch"`
	PatchCount      int     `json:"patchCount"`
	PersonalLeave   float64 `json:"personalLeave"`
	DeductDays      float64 `json:"deductDays"`
	FullAttendance  bool    `json:"fullAttendance"`
	PersonType      string  `json:"personType"`
	AttendanceGroup string  `json:"attendanceGroup"`
}

type RuleGroup struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Kind         string   `json:"kind"`
	RequiredDays float64  `json:"requiredDays"`
	Workdays     []string `json:"workdays"`
	Holidays     []string `json:"holidays"`
	MemberCount  int      `json:"memberCount"`
}

type Statistic struct {
	ID           string  `json:"id"`
	Month        string  `json:"month"`
	GeneratedAt  string  `json:"generatedAt"`
	GroupID      string  `json:"groupId"`
	GroupName    string  `json:"groupName"`
	People       int     `json:"people"`
	FullPeople   int     `json:"fullPeople"`
	LateCount    int     `json:"lateCount"`
	MissingCount int     `json:"missingCount"`
	DeductDays   float64 `json:"deductDays"`
}

type User struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Account    string `json:"account"`
	Role       string `json:"role"`
	Department string `json:"department"`
	Status     string `json:"status"`
}

func SeedState() State {
	now := time.Now().Format(time.RFC3339)
	roster := []Employee{
		{ID: "emp-001", Name: "陈丽钦", Account: "chenliqin", Department: "人力行政部", Position: "HR负责人", PersonType: "普通员工", AttendanceGroup: "standard", JoinDate: "2024-03-01", Status: "在职"},
		{ID: "emp-002", Name: "苏辉煌", Account: "suhuihuang", Department: "AI赋能中台", Position: "项目负责人", PersonType: "领导层", AttendanceGroup: "leadership", JoinDate: "2023-08-12", Status: "在职"},
		{ID: "emp-003", Name: "郑承和", Account: "zhengchenghe", Department: "直播部", Position: "直播运营", PersonType: "直播/特殊人工", AttendanceGroup: "special_live", JoinDate: "2025-01-10", Status: "在职"},
		{ID: "emp-004", Name: "袁天财", Account: "yuantiancai", Department: "直播部", Position: "直播中控", PersonType: "直播/特殊人工", AttendanceGroup: "special_live", JoinDate: "2025-02-18", Status: "在职"},
		{ID: "emp-005", Name: "测试离职员工", Account: "left-user", Department: "运营部", Position: "运营", PersonType: "普通员工", AttendanceGroup: "standard", JoinDate: "2024-07-01", LeaveDate: "2026-06-20", Status: "离职"},
	}
	groups := []RuleGroup{
		{ID: "standard", Name: "普通考勤", Kind: "standard", RequiredDays: 22},
		{ID: "leadership", Name: "领导层", Kind: "leadership", RequiredDays: 22},
		{ID: "special_live", Name: "直播/特殊人工", Kind: "special", RequiredDays: 24},
		{ID: "no_stats", Name: "无需统计", Kind: "excluded", RequiredDays: 0},
	}
	report := MonthlyReport{
		ID:           "report-2026-05",
		Month:        "2026-05",
		FileName:     "2026.5总部打卡月报.xlsx",
		ImportedAt:   now,
		People:       5,
		LateCount:    7,
		MissingCount: 2,
		PatchCount:   3,
		Details: []MonthlyDetail{
			{ID: "detail-001", Name: "陈丽钦", Account: "chenliqin", Rule: "普通考勤", RequiredDays: 22, ActualDays: 22, LateCount: 0, MissingPunch: 0, PatchCount: 0, FullAttendance: true, PersonType: "普通员工", AttendanceGroup: "standard"},
			{ID: "detail-002", Name: "苏辉煌", Account: "suhuihuang", Rule: "领导层", RequiredDays: 22, ActualDays: 21.5, LateCount: 1, MissingPunch: 0, PatchCount: 0, DeductDays: 0.5, PersonType: "领导层", AttendanceGroup: "leadership"},
			{ID: "detail-003", Name: "郑承和", Account: "zhengchenghe", Rule: "直播/特殊人工", RequiredDays: 24, ActualDays: 24, LateCount: 3, MissingPunch: 1, PatchCount: 2, PersonType: "直播/特殊人工", AttendanceGroup: "special_live"},
			{ID: "detail-004", Name: "袁天财", Account: "yuantiancai", Rule: "直播/特殊人工", RequiredDays: 24, ActualDays: 23, LateCount: 3, MissingPunch: 1, PatchCount: 1, DeductDays: 1, PersonType: "直播/特殊人工", AttendanceGroup: "special_live"},
		},
	}
	state := State{
		Roster:         roster,
		MonthlyReports: []MonthlyReport{report},
		RuleGroups:     groups,
		Users:          []User{{ID: "user-001", Name: "陈丽钦", Account: "chenliqin", Role: "管理员", Department: "人力行政部", Status: "启用"}},
		UpdatedAt:      now,
	}
	RefreshDerived(&state)
	return state
}

func RefreshDerived(state *State) {
	groupName := map[string]string{}
	for i := range state.RuleGroups {
		count := 0
		for _, employee := range state.Roster {
			if employee.AttendanceGroup == state.RuleGroups[i].ID {
				count++
			}
		}
		state.RuleGroups[i].MemberCount = count
		groupName[state.RuleGroups[i].ID] = state.RuleGroups[i].Name
	}
	for reportIndex := range state.MonthlyReports {
		report := &state.MonthlyReports[reportIndex]
		report.People = len(report.Details)
		report.LateCount = 0
		report.MissingCount = 0
		report.PatchCount = 0
		report.Summary = MonthlyReportStats{}
		for i := range report.Details {
			detail := &report.Details[i]
			if detail.Rule == "" {
				detail.Rule = groupName[detail.AttendanceGroup]
			}
			if detail.FullAttendance {
				report.Summary.FullAttendance++
			}
			if detail.PersonType == "直播/特殊人工" || detail.AttendanceGroup == "special_live" {
				report.Summary.SpecialPeople++
			}
			if detail.AttendanceGroup == "no_stats" {
				report.Summary.NoStatsPeople++
			}
			report.LateCount += detail.LateCount
			report.MissingCount += detail.MissingPunch
			report.PatchCount += detail.PatchCount
			report.Summary.DeductDays += detail.DeductDays
		}
	}
}

func GenerateStatistics(state *State, reportID string) []Statistic {
	RefreshDerived(state)
	var report *MonthlyReport
	for i := range state.MonthlyReports {
		if state.MonthlyReports[i].ID == reportID {
			report = &state.MonthlyReports[i]
			break
		}
	}
	if report == nil {
		return nil
	}
	statsByGroup := map[string]*Statistic{}
	for _, detail := range report.Details {
		groupID := detail.AttendanceGroup
		if groupID == "" {
			groupID = "standard"
		}
		stat := statsByGroup[groupID]
		if stat == nil {
			stat = &Statistic{
				ID:          "stat-" + report.Month + "-" + groupID,
				Month:       report.Month,
				GeneratedAt: time.Now().Format(time.RFC3339),
				GroupID:     groupID,
				GroupName:   groupNameByID(state.RuleGroups, groupID),
			}
			statsByGroup[groupID] = stat
		}
		stat.People++
		if detail.FullAttendance {
			stat.FullPeople++
		}
		stat.LateCount += detail.LateCount
		stat.MissingCount += detail.MissingPunch
		stat.DeductDays += detail.DeductDays
	}
	stats := make([]Statistic, 0, len(statsByGroup))
	for _, stat := range statsByGroup {
		stats = append(stats, *stat)
	}
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].GroupName < stats[j].GroupName
	})
	state.Statistics = upsertStatistics(state.Statistics, stats)
	state.UpdatedAt = time.Now().Format(time.RFC3339)
	return stats
}

func groupNameByID(groups []RuleGroup, id string) string {
	for _, group := range groups {
		if group.ID == id {
			return group.Name
		}
	}
	return "未分组"
}

func upsertStatistics(existing, incoming []Statistic) []Statistic {
	next := make([]Statistic, 0, len(existing)+len(incoming))
	replaced := map[string]bool{}
	for _, item := range existing {
		keep := true
		for _, stat := range incoming {
			if item.ID == stat.ID {
				keep = false
				break
			}
		}
		if keep {
			next = append(next, item)
		}
	}
	for _, stat := range incoming {
		if !replaced[stat.ID] {
			next = append(next, stat)
			replaced[stat.ID] = true
		}
	}
	return next
}
