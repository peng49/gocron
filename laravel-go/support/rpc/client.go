package rpc

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/status"

	pb "app/support/rpc/proto"
)

var (
	poolMu sync.RWMutex
	pool   = map[string]*grpc.ClientConn{}

	cancelMu sync.Mutex
	cancels  = map[string]context.CancelFunc{}
)

func addr(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}

func conn(target string) (*grpc.ClientConn, error) {
	poolMu.RLock()
	c, ok := pool[target]
	poolMu.RUnlock()
	if ok {
		return c, nil
	}

	poolMu.Lock()
	defer poolMu.Unlock()
	if c, ok := pool[target]; ok {
		return c, nil
	}
	c, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                20 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: backoff.Config{
			BaseDelay: 3 * time.Second,
			MaxDelay:  60 * time.Second,
		}}),
	)
	if err != nil {
		return nil, err
	}
	pool[target] = c
	return c, nil
}

func Release(host string, port int) {
	target := addr(host, port)
	poolMu.Lock()
	if c, ok := pool[target]; ok {
		delete(pool, target)
		_ = c.Close()
	}
	poolMu.Unlock()
}

func taskKey(host string, port int, id int64) string {
	return fmt.Sprintf("%s:%d:%d", host, port, id)
}

// Exec runs a shell task on one gocron-node.
func Exec(ctx context.Context, host string, port int, req *pb.TaskRequest) (string, error) {
	c, err := conn(addr(host, port))
	if err != nil {
		return "", err
	}
	timeout := req.Timeout
	if timeout <= 0 || timeout > 86400 {
		timeout = 86400
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	key := taskKey(host, port, req.Id)
	cancelMu.Lock()
	cancels[key] = cancel
	cancelMu.Unlock()
	defer func() {
		cancelMu.Lock()
		delete(cancels, key)
		cancelMu.Unlock()
	}()

	resp, err := pb.NewTaskClient(c).Run(runCtx, req)
	if err != nil {
		if status.Code(err) == codes.Unavailable {
			Release(host, port)
		}
		return "", parseError(err)
	}
	if resp.Error != "" {
		return resp.Output, errors.New(resp.Error)
	}
	return resp.Output, nil
}

// Stop cancels an in-flight task on one node.
func Stop(host string, port int, id int64) {
	cancelMu.Lock()
	cancel, ok := cancels[taskKey(host, port, id)]
	cancelMu.Unlock()
	if ok {
		cancel()
	}
}

// Ping checks that a node answers by running a harmless command.
func Ping(ctx context.Context, host string, port int) (string, error) {
	return Exec(ctx, host, port, &pb.TaskRequest{Command: "echo hello", Timeout: 5})
}

func parseError(err error) error {
	switch status.Code(err) {
	case codes.Unavailable:
		return errors.New("无法连接远程服务器")
	case codes.DeadlineExceeded:
		return errors.New("执行超时, 强制结束")
	case codes.Canceled:
		return errors.New("手动停止")
	}
	return err
}

// StartWorker starts a managed process on a node.
func StartWorker(ctx context.Context, host string, port int, command, logFile string) (int64, error) {
	c, err := conn(addr(host, port))
	if err != nil {
		return 0, err
	}
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := pb.NewProcessClient(c).StartWorker(runCtx, &pb.StartRequest{Command: command, LogFile: logFile})
	if err != nil {
		return 0, parseError(err)
	}
	return resp.Pid, nil
}

// StopWorker stops a managed process on a node.
func StopWorker(ctx context.Context, host string, port int, pid int) error {
	c, err := conn(addr(host, port))
	if err != nil {
		return err
	}
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err = pb.NewProcessClient(c).StopWorker(runCtx, &pb.StopRequest{Pid: int64(pid)})
	return err
}

// WorkerState returns the node's reported process state.
func WorkerState(ctx context.Context, host string, port int, pid int) (string, error) {
	c, err := conn(addr(host, port))
	if err != nil {
		return "", err
	}
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := pb.NewProcessClient(c).WorkerStateCheck(runCtx, &pb.StateRequest{Pid: int64(pid)})
	if err != nil {
		return "", err
	}
	return resp.State, nil
}
