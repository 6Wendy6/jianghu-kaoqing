package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"jianghu-kaoqing/backend/internal/config"
	"jianghu-kaoqing/backend/internal/domain"
	"jianghu-kaoqing/backend/internal/store"
)

type Server struct {
	store store.Store
}

func NewRouter(cfg config.Config, st store.Store) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	server := &Server{store: st}
	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "time": time.Now().Format(time.RFC3339)})
	})
	api.GET("/dashboard", server.dashboard)
	api.GET("/state", server.state)
	api.GET("/roster", server.roster)
	api.POST("/roster", server.createEmployee)
	api.PUT("/roster/:id", server.updateEmployee)
	api.GET("/monthly-reports", server.monthlyReports)
	api.POST("/monthly-reports", server.createMonthlyReport)
	api.GET("/monthly-reports/:id/details", server.monthlyDetails)
	api.POST("/monthly-reports/:id/generate", server.generateStatistics)
	api.GET("/statistics", server.statistics)
	api.GET("/rule-groups", server.ruleGroups)
	api.POST("/rule-groups", server.createRuleGroup)
	api.PUT("/rule-groups/:id", server.updateRuleGroup)

	return r
}

func (s *Server) load(c *gin.Context) (domain.State, bool) {
	state, err := s.store.GetState(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return domain.State{}, false
	}
	return state, true
}

func (s *Server) save(c *gin.Context, state domain.State) bool {
	state.UpdatedAt = time.Now().Format(time.RFC3339)
	domain.RefreshDerived(&state)
	if err := s.store.SaveState(c.Request.Context(), state); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	return true
}

func (s *Server) state(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, state)
}

func (s *Server) dashboard(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	special := 0
	noStats := 0
	for _, employee := range state.Roster {
		if employee.PersonType == "直播/特殊人工" || employee.AttendanceGroup == "special_live" {
			special++
		}
		if employee.NoStats || employee.AttendanceGroup == "no_stats" {
			noStats++
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"monthCount":       len(state.MonthlyReports),
		"regularPeople":    len(state.Roster) - special - noStats,
		"specialPeople":    special,
		"noStatsPeople":    noStats,
		"statisticsCount":  len(state.Statistics),
		"ruleGroupCount":   len(state.RuleGroups),
		"lastStateUpdated": state.UpdatedAt,
	})
}

func (s *Server) roster(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, state.Roster)
}

func (s *Server) createEmployee(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	var employee domain.Employee
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(employee.ID) == "" {
		employee.ID = "emp-" + time.Now().Format("20060102150405")
	}
	if employee.Status == "" {
		employee.Status = "在职"
	}
	state.Roster = append(state.Roster, employee)
	if !s.save(c, state) {
		return
	}
	c.JSON(http.StatusCreated, employee)
}

func (s *Server) updateEmployee(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	var patch domain.Employee
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i := range state.Roster {
		if state.Roster[i].ID == c.Param("id") {
			patch.ID = state.Roster[i].ID
			state.Roster[i] = patch
			if !s.save(c, state) {
				return
			}
			c.JSON(http.StatusOK, patch)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
}

func (s *Server) monthlyReports(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	reports := make([]domain.MonthlyReport, len(state.MonthlyReports))
	copy(reports, state.MonthlyReports)
	for i := range reports {
		reports[i].Details = nil
	}
	c.JSON(http.StatusOK, reports)
}

func (s *Server) createMonthlyReport(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	var report domain.MonthlyReport
	if err := c.ShouldBindJSON(&report); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if report.ID == "" {
		report.ID = "report-" + report.Month
	}
	if report.ImportedAt == "" {
		report.ImportedAt = time.Now().Format(time.RFC3339)
	}
	state.MonthlyReports = append(state.MonthlyReports, report)
	if !s.save(c, state) {
		return
	}
	c.JSON(http.StatusCreated, report)
}

func (s *Server) monthlyDetails(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	for _, report := range state.MonthlyReports {
		if report.ID == c.Param("id") {
			c.JSON(http.StatusOK, report.Details)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "monthly report not found"})
}

func (s *Server) generateStatistics(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	stats := domain.GenerateStatistics(&state, c.Param("id"))
	if stats == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "monthly report not found"})
		return
	}
	if !s.save(c, state) {
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (s *Server) statistics(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, state.Statistics)
}

func (s *Server) ruleGroups(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, state.RuleGroups)
}

func (s *Server) createRuleGroup(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	var group domain.RuleGroup
	if err := c.ShouldBindJSON(&group); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if group.ID == "" {
		group.ID = "group-" + time.Now().Format("20060102150405")
	}
	state.RuleGroups = append(state.RuleGroups, group)
	if !s.save(c, state) {
		return
	}
	c.JSON(http.StatusCreated, group)
}

func (s *Server) updateRuleGroup(c *gin.Context) {
	state, ok := s.load(c)
	if !ok {
		return
	}
	var group domain.RuleGroup
	if err := c.ShouldBindJSON(&group); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i := range state.RuleGroups {
		if state.RuleGroups[i].ID == c.Param("id") {
			group.ID = state.RuleGroups[i].ID
			state.RuleGroups[i] = group
			if !s.save(c, state) {
				return
			}
			c.JSON(http.StatusOK, group)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "rule group not found"})
}
