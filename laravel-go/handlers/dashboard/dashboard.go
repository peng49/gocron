package dashboard

import (
	"fmt"
	"sort"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/models"
)

type activeUser struct {
	Username string `json:"username" db:"username"`
	Count    uint   `json:"count" db:"count"`
}

type projectTaskChart struct {
	Name  string `json:"name" db:"name"`
	Value int64  `json:"value" db:"value"`
}

type createdRow struct {
	ProjectID int       `db:"project_id"`
	Created   time.Time `db:"created"`
}

type chartSeries struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Data []int  `json:"data"`
}

func Index(r *web.Request) *web.Response {
	total := map[string]int64{}
	if n, err := db.Table("task").Count(r); err == nil {
		total["taskCount"] = int64(n)
	}
	if n, err := db.Table("process").Count(r); err == nil {
		total["processCount"] = int64(n)
	}
	if n, err := db.Table("user").Count(r); err == nil {
		total["userCount"] = int64(n)
	}
	if n, err := db.Table("project").Count(r); err == nil {
		total["projectCount"] = int64(n)
	}

	users, _ := db.Select[activeUser](r,
		"select username, count(0) as count from operate_log where username != '' group by username order by count desc limit 12")
	if users == nil {
		users = []activeUser{}
	}
	projects, _ := db.Select[projectTaskChart](r,
		"select p.name, count(t.id) as value from project p left join task t on t.project_id = p.id group by p.id")
	if projects == nil {
		projects = []projectTaskChart{}
	}

	times := weekStarts()
	labels := make([]string, len(times))
	for i, t := range times {
		year, week := t.ISOWeek()
		labels[i] = fmt.Sprintf("%d年 第%d周", year, week)
	}
	projectNames := projectNameMap(r)
	taskRows := createdRows(r, "task", times[0])
	processRows := createdRows(r, "process", times[0])
	series := append(
		buildSeries(processRows, times, "新增进程", projectNames),
		buildSeries(taskRows, times, "新增定时任务", projectNames)...,
	)

	return api.Success("操作成功", map[string]any{
		"totalGroup":       total,
		"activeUsers":      users,
		"projectTasks":     projects,
		"projectNewX":      labels,
		"projectNewCharts": series,
	})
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

func createdRows(ctx *web.Request, table string, start time.Time) []createdRow {
	rows, err := db.Select[createdRow](ctx,
		fmt.Sprintf("select project_id, created from %s where created > ?", table), start)
	if err != nil {
		return nil
	}
	return rows
}

func projectNameMap(ctx *web.Request) map[int]string {
	projects, _ := db.Select[models.Project](ctx, "select id, name from project")
	out := map[int]string{0: "项目待定"}
	for _, project := range projects {
		out[project.ID] = project.Name
	}
	return out
}

func buildSeries(rows []createdRow, times []time.Time, suffix string, projects map[int]string) []chartSeries {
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
