package actions

import (
	"context"
	"fmt"
	"sort"
	"time"

	"app/models"
)

type chartSeries struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Data []int  `json:"data"`
}

func Dashboard(ctx context.Context) map[string]any {
	total := map[string]int64{}
	if n, err := models.CountTasks(ctx); err == nil {
		total["taskCount"] = int64(n)
	}
	if n, err := models.CountProcesses(ctx); err == nil {
		total["processCount"] = int64(n)
	}
	if n, err := models.CountUsers(ctx); err == nil {
		total["userCount"] = int64(n)
	}
	if n, err := models.CountProjects(ctx); err == nil {
		total["projectCount"] = int64(n)
	}

	users, err := models.ActiveUsers(ctx, 12)
	if err != nil {
		users = []models.ActiveUser{}
	}
	projects, err := models.ProjectTaskCounts(ctx)
	if err != nil {
		projects = []models.ProjectTaskChart{}
	}

	times := weekStarts()
	labels := make([]string, len(times))
	for i, t := range times {
		year, week := t.ISOWeek()
		labels[i] = fmt.Sprintf("%d年第%d周", year, week)
	}
	projectNames, _ := models.ProjectNameMap(ctx)
	taskRows, _ := models.TasksCreatedSince(ctx, times[0])
	processRows, _ := models.ProcessesCreatedSince(ctx, times[0])
	series := append(
		buildChartSeries(processRows, times, "新增进程", projectNames),
		buildChartSeries(taskRows, times, "新增定时任务", projectNames)...,
	)

	return map[string]any{
		"totalGroup":       total,
		"activeUsers":      users,
		"projectTasks":     projects,
		"projectNewX":      labels,
		"projectNewCharts": series,
	}
}

func weekStarts() []time.Time {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := now.AddDate(0, 0, -(weekday - 1))
	monday = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, monday.Location())
	start := monday.AddDate(0, 0, -7*13)
	times := make([]time.Time, 14)
	for i := range times {
		times[i] = start.AddDate(0, 0, 7*i)
	}
	return times
}

func weekKey(t time.Time) string {
	year, week := t.ISOWeek()
	return fmt.Sprintf("%d-%d", year, week)
}

func buildChartSeries(rows []models.CreatedRow, times []time.Time, suffix string, projects map[int]string) []chartSeries {
	type key struct {
		projectID int
		week      string
	}
	counts := map[key]int{}
	ids := map[int]bool{}
	for _, row := range rows {
		counts[key{projectID: row.ProjectID, week: weekKey(row.Created)}]++
		ids[row.ProjectID] = true
	}

	projectIDs := make([]int, 0, len(ids))
	for id := range ids {
		projectIDs = append(projectIDs, id)
	}
	sort.Ints(projectIDs)

	out := make([]chartSeries, 0, len(projectIDs))
	for _, id := range projectIDs {
		name := projects[id]
		if name == "" {
			name = "项目待定"
		}
		data := make([]int, len(times))
		for i, t := range times {
			data[i] = counts[key{projectID: id, week: weekKey(t)}]
		}
		out = append(out, chartSeries{
			Name: fmt.Sprintf("%s %s", name, suffix),
			Type: "line",
			Data: data,
		})
	}
	return out
}
