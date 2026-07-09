package domain

import "testing"

func TestGenerateStatisticsGroupsReportDetails(t *testing.T) {
	state := SeedState()
	stats := GenerateStatistics(&state, "report-2026-05")
	if len(stats) != 3 {
		t.Fatalf("expected 3 group stats, got %d", len(stats))
	}
	byGroup := map[string]Statistic{}
	for _, stat := range stats {
		byGroup[stat.GroupID] = stat
	}
	if byGroup["standard"].People != 1 || byGroup["standard"].FullPeople != 1 {
		t.Fatalf("standard stats not generated from monthly details: %+v", byGroup["standard"])
	}
	if byGroup["special_live"].People != 2 || byGroup["special_live"].MissingCount != 2 {
		t.Fatalf("special live stats mismatch: %+v", byGroup["special_live"])
	}
	if len(state.Statistics) != 3 {
		t.Fatalf("expected state statistics to be persisted in memory, got %d", len(state.Statistics))
	}
}
