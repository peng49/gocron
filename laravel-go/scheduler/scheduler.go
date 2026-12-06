package scheduler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"go.laravel.com/db"

	"app/models"
	"app/rpc"
	pb "app/rpc/proto"
)

const httpTimeout = 300

type Manager struct {
	cron    *cron.Cron
	mu      sync.Mutex
	entries map[int]cron.EntryID
	running sync.Map
	slots   chan struct{}
	wg      sync.WaitGroup
	appCtx  context.Context
}

var Default = New()

func New() *Manager {
	n, _ := strconv.Atoi(os.Getenv("CONCURRENCY_QUEUE"))
	if n <= 0 {
		n = 500
	}
	return &Manager{
		cron:    cron.New(),
		entries: map[int]cron.EntryID{},
		slots:   make(chan struct{}, n),
	}
}

// Start loads every enabled parent task and blocks until ctx is canceled.
func (m *Manager) Start(ctx context.Context) error {
	m.appCtx = ctx
	tasks, err := loadActiveTasks(ctx)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		m.Add(task)
	}
	slog.Info("定时任务初始化完成", "count", len(tasks))
	m.cron.Start()
	<-ctx.Done()
	stopCtx := m.cron.Stop()
	<-stopCtx.Done()
	m.wg.Wait()
	return nil
}

func loadActiveTasks(ctx context.Context) ([]models.Task, error) {
	return db.Table("task").
		Where("status", "=", 1).
		Where("level", "=", 1).
		OrderBy("id").
		Get[models.Task](ctx)
}

// Add registers or replaces one task.
func (m *Manager) Add(task models.Task) {
	if task.Level != 1 {
		return
	}
	m.Remove(task.ID)
	id := task.ID
	entry, err := m.cron.AddFunc(task.Spec, func() { m.ExecuteByID(id) })
	if err != nil {
		slog.Error("添加任务到调度器失败", "task_id", id, "spec", task.Spec, "error", err)
		return
	}
	m.mu.Lock()
	m.entries[id] = entry
	m.mu.Unlock()
}

func (m *Manager) Remove(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry, ok := m.entries[id]; ok {
		m.cron.Remove(entry)
		delete(m.entries, id)
	}
}

func (m *Manager) NextRun(id int) time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.entries[id]
	if !ok {
		return time.Time{}
	}
	for _, e := range m.cron.Entries() {
		if e.ID == entry {
			return e.Next
		}
	}
	return time.Time{}
}

// NextRunForSpec computes the next run from a cron expression. The web process
// and the scheduler may run separately, so the UI cannot rely on the
// scheduler's in-memory entries.
func NextRunForSpec(spec string) time.Time {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return time.Time{}
	}
	return schedule.Next(time.Now())
}

// RunNow starts a task immediately without touching its cron entry. The
// caller's context must carry the application scope; use
// context.WithoutCancel(r) when starting from an HTTP request.
func (m *Manager) RunNow(ctx context.Context, task models.Task) {
	go m.execute(ctx, task)
}

func (m *Manager) ExecuteByID(id int) {
	ctx := m.appCtx
	if ctx == nil {
		slog.Error("scheduler has no application context", "task_id", id)
		return
	}
	task, err := LoadTask(ctx, id)
	if err != nil || task.ID == 0 {
		slog.Error("加载任务失败", "task_id", id, "error", err)
		return
	}
	if task.Status != 1 || task.Level != 1 {
		return
	}
	m.execute(ctx, task)
}

func (m *Manager) execute(ctx context.Context, task models.Task) {
	if task.Multi == 0 {
		if _, loaded := m.running.LoadOrStore(task.ID, struct{}{}); loaded {
			_, _ = createTaskLog(ctx, task, models.Cancel)
			return
		}
		defer m.running.Delete(task.ID)
	}

	m.slots <- struct{}{}
	defer func() { <-m.slots }()

	m.wg.Add(1)
	defer m.wg.Done()

	logID, err := createTaskLog(ctx, task, models.Running)
	if err != nil {
		slog.Error("写入任务日志失败", "task_id", task.ID, "error", err)
		return
	}

	attempts := int(task.RetryTimes) + 1
	if attempts < 1 {
		attempts = 1
	}
	var result string
	var runErr error
	retries := int8(0)
	for i := 0; i < attempts; i++ {
		if i > 0 {
			retries = int8(i)
			if task.RetryInterval > 0 {
				time.Sleep(time.Duration(task.RetryInterval) * time.Second)
			}
		}
		result, runErr = runOnce(ctx, task, logID)
		if runErr == nil {
			break
		}
	}
	updateTaskLog(ctx, logID, result, runErr, retries)

	if task.Level == 1 {
		go m.runDependencies(ctx, task, runErr)
	}
	go notify(task, result, runErr)
}

func runOnce(ctx context.Context, task models.Task, logID int64) (string, error) {
	if task.Protocol == 1 {
		return runHTTP(ctx, task)
	}
	return runRPC(ctx, task, logID)
}

func runHTTP(ctx context.Context, task models.Task) (string, error) {
	timeout := task.Timeout
	if timeout <= 0 || timeout > httpTimeout {
		timeout = httpTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	var req *http.Request
	var err error
	if task.HTTPMethod == 1 {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, task.Command, nil)
	} else {
		command, params, _ := strings.Cut(task.Command, "?")
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, command, strings.NewReader(params))
		if req != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}
	if err != nil {
		return fmt.Sprintf("创建HTTP请求错误-%s", err), err
	}
	req.Header.Set("User-Agent", "golang/gocron")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Sprintf("执行HTTP请求错误-%s", err), err
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return fmt.Sprintf("读取HTTP请求返回值失败-%s", readErr), readErr
	}
	if resp.StatusCode != http.StatusOK {
		return string(body), fmt.Errorf("HTTP状态码非200-->%d", resp.StatusCode)
	}
	return string(body), nil
}

func runRPC(ctx context.Context, task models.Task, logID int64) (string, error) {
	if len(task.Hosts) == 0 {
		return "", errors.New("任务节点列表为空")
	}
	type outcome struct {
		text string
		err  error
	}
	ch := make(chan outcome, len(task.Hosts))
	for _, host := range task.Hosts {
		go func(h models.Host) {
			output, err := rpc.Exec(ctx, h.Name, h.Port, &pb.TaskRequest{
				Command: task.Command,
				Timeout: int32(task.Timeout),
				Id:      logID,
			})
			msg := ""
			if err != nil {
				msg = err.Error()
			}
			ch <- outcome{
				text: fmt.Sprintf("主机: [%s-%s:%d]\n%s\n%s\n\n", h.Alias, h.Name, h.Port, msg, output),
				err:  err,
			}
		}(host)
	}
	var text string
	var firstErr error
	for range task.Hosts {
		o := <-ch
		text += o.text
		if o.err != nil && firstErr == nil {
			firstErr = o.err
		}
	}
	return text, firstErr
}

func (m *Manager) runDependencies(ctx context.Context, task models.Task, parentErr error) {
	ids := strings.TrimSpace(task.DependencyTaskID)
	if ids == "" {
		return
	}
	if task.DependencyStatus == 1 && parentErr != nil {
		return
	}
	raw := strings.Split(ids, ",")
	keys := make([]int, 0, len(raw))
	for _, item := range raw {
		id, err := strconv.Atoi(strings.TrimSpace(item))
		if err == nil && id > 0 {
			keys = append(keys, id)
		}
	}
	if len(keys) == 0 {
		return
	}
	children, err := db.Table("task").Where("level", "=", 2).WhereIn("id", keys).Get[models.Task](ctx)
	if err != nil {
		slog.Error("加载依赖任务失败", "task_id", task.ID, "error", err)
		return
	}
	for _, child := range children {
		child.Hosts, _ = LoadHosts(ctx, child)
		m.execute(ctx, child)
	}
}

// LoadTask loads a task with its hosts.
func LoadTask(ctx context.Context, id int) (models.Task, error) {
	rows, err := db.Table("task").Where("id", "=", id).Limit(1).Get[models.Task](ctx)
	if err != nil || len(rows) == 0 {
		return models.Task{}, err
	}
	task := rows[0]
	task.Hosts, _ = LoadHosts(ctx, task)
	return task, nil
}

// LoadHosts resolves task_host rows, falling back to the project's hosts.
func LoadHosts(ctx context.Context, task models.Task) ([]models.Host, error) {
	hosts, err := db.Select[models.Host](ctx,
		"select h.* from host h inner join task_host th on th.host_id = h.id where th.task_id = ? order by h.id", task.ID)
	if err != nil {
		return nil, err
	}
	if len(hosts) > 0 || task.ProjectID == 0 {
		return hosts, nil
	}
	return db.Select[models.Host](ctx,
		"select h.* from host h inner join project_host ph on ph.host_id = h.id where ph.project_id = ? order by h.id", task.ProjectID)
}

func createTaskLog(ctx context.Context, task models.Task, status int8) (int64, error) {
	hostname := ""
	if task.Protocol == 2 {
		for _, host := range task.Hosts {
			hostname += fmt.Sprintf("%s - %s<br>", host.Alias, host.Name)
		}
	}
	return db.Table("task_log").InsertGetID(ctx, db.Values{
		"task_id":     task.ID,
		"name":        task.Name,
		"spec":        task.Spec,
		"protocol":    task.Protocol,
		"command":     task.Command,
		"timeout":     task.Timeout,
		"retry_times": 0,
		"hostname":    hostname,
		"start_time":  time.Now(),
		"status":      status,
		"result":      "",
	})
}

func updateTaskLog(ctx context.Context, id int64, result string, runErr error, retries int8) {
	status := models.Finish
	if runErr != nil {
		status = 0
	}
	_, err := db.Table("task_log").Where("id", "=", id).Update(ctx, db.Values{
		"status":      status,
		"result":      result,
		"retry_times": retries,
		"end_time":    time.Now(),
	})
	if err != nil {
		slog.Error("更新任务日志失败", "log_id", id, "error", err)
	}
}

func notify(task models.Task, result string, runErr error) {
	// Notifications are delivered in a later iteration; keep the task log
	// authoritative for the first version.
	_ = task
	_ = result
	_ = runErr
}
