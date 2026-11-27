// ============================================================================
// 第 18 课：综合实战收官项目 —— 并发任务调度 HTTP 网关 (TaskHub)
// ============================================================================
// 本课将前 17 课的核心能力串联成一个标准库工程实战：
//   1. 小接口解耦 (JobRunner) + 哨兵错误与 %w 错误链
//   2. 有界 Worker Pool (channel + sync.WaitGroup.Go) 控制并发度
//   3. sync.RWMutex 读写锁 + atomic.Int64 原子指标统计
//   4. context.WithTimeout 保护慢任务不拖垮 HTTP 接口
//   5. net/http 标准库方法路由 + encoding/json 编解码
//
// 运行本课：go run -race ./lessons/18_capstone_task_hub
// 运行单测：go test -v -race ./lessons/18_capstone_task_hub
// ============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrInvalidPayload = errors.New("任务内容不能为空")
	ErrHubClosed      = errors.New("调度网关已关闭")
)

// [最佳实践] 调用方定义 1 个方法的小接口，方便单元测试无缝注入 MockRunner
type JobRunner interface {
	Run(ctx context.Context, payload string) (string, error)
}

type TaskRecord struct {
	ID        string `json:"id"`
	Payload   string `json:"payload"`
	Status    string `json:"status"` // "done" | "failed" | "timeout"
	Result    string `json:"result,omitempty"`
	Error     string `json:"error,omitempty"`
	CostMs    int64  `json:"costMs"`
	CreatedAt string `json:"createdAt"`
}

type jobRequest struct {
	ctx     context.Context
	id      string
	payload string
	doneCh  chan TaskRecord
}

// TaskHub 是一个带并发池、状态存储与指标统计的任务调度中心
type TaskHub struct {
	runner    JobRunner
	queue     chan jobRequest
	submitMu  sync.RWMutex // 保护 queue 的发送与 close，避免 send on closed channel
	wg        sync.WaitGroup
	mu        sync.RWMutex
	records   map[string]TaskRecord
	seq       atomic.Int64
	completed atomic.Int64
	closed    atomic.Bool
}

func NewTaskHub(workers, queueCap int, runner JobRunner) *TaskHub {
	if workers <= 0 {
		workers = 2
	}
	if queueCap <= 0 {
		queueCap = 16
	}
	hub := &TaskHub{
		runner:  runner,
		queue:   make(chan jobRequest, queueCap),
		records: make(map[string]TaskRecord),
	}

	// 启动固定数量的工作协程（背压保护，防止突发流量打爆系统）
	for range workers {
		hub.wg.Go(func() {
			for job := range hub.queue {
				start := time.Now()
				rec := TaskRecord{
					ID:        job.id,
					Payload:   job.payload,
					CreatedAt: start.Format(time.RFC3339),
				}
				if job.ctx.Err() != nil {
					rec.Status = "timeout"
					rec.Error = job.ctx.Err().Error()
				} else {
					out, err := hub.runner.Run(job.ctx, job.payload)
					if err != nil {
						if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
							rec.Status = "timeout"
						} else {
							rec.Status = "failed"
						}
						rec.Error = err.Error()
					} else {
						rec.Status = "done"
						rec.Result = out
					}
				}
				rec.CostMs = time.Since(start).Milliseconds()

				hub.mu.Lock()
				hub.records[rec.ID] = rec
				hub.mu.Unlock()
				hub.completed.Add(1)

				job.doneCh <- rec
			}
		})
	}
	return hub
}

func (h *TaskHub) Submit(ctx context.Context, payload string) (TaskRecord, error) {
	if strings.TrimSpace(payload) == "" {
		return TaskRecord{}, fmt.Errorf("submit: %w", ErrInvalidPayload)
	}
	h.submitMu.RLock()
	if h.closed.Load() {
		h.submitMu.RUnlock()
		return TaskRecord{}, ErrHubClosed
	}

	id := fmt.Sprintf("task-%03d", h.seq.Add(1))
	req := jobRequest{
		ctx:     ctx,
		id:      id,
		payload: payload,
		doneCh:  make(chan TaskRecord, 1),
	}

	select {
	case h.queue <- req:
		h.submitMu.RUnlock()
	case <-ctx.Done():
		h.submitMu.RUnlock()
		return TaskRecord{}, ctx.Err()
	}

	select {
	case rec := <-req.doneCh:
		return rec, nil
	case <-ctx.Done():
		return TaskRecord{ID: id, Payload: payload, Status: "timeout", Error: ctx.Err().Error()}, ctx.Err()
	}
}

func (h *TaskHub) Get(id string) (TaskRecord, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	rec, ok := h.records[id]
	return rec, ok
}

func (h *TaskHub) Close() {
	h.submitMu.Lock()
	if h.closed.CompareAndSwap(false, true) {
		close(h.queue)
	}
	h.submitMu.Unlock()
	h.wg.Wait()
}

// Handler 返回标准库 net/http 路由处理器（Go 1.22+ 方法路由）
func (h *TaskHub) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Payload   string `json:"payload"`
			TimeoutMs int    `json:"timeoutMs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErrJSON(w, http.StatusBadRequest, "JSON 请求体格式错误")
			return
		}
		timeout := 150 * time.Millisecond
		if body.TimeoutMs > 0 {
			timeout = time.Duration(body.TimeoutMs) * time.Millisecond
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		rec, err := h.Submit(ctx, body.Payload)
		if errors.Is(err, ErrInvalidPayload) {
			writeErrJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			writeJSON(w, http.StatusGatewayTimeout, rec)
			return
		}
		if err != nil {
			writeErrJSON(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rec)
	})

	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		rec, ok := h.Get(id)
		if !ok {
			writeErrJSON(w, http.StatusNotFound, "未找到任务记录")
			return
		}
		writeJSON(w, http.StatusOK, rec)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "ok",
			"completed": h.completed.Load(),
		})
	})

	return mux
}

func writeErrJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// 模拟真实业务执行器：若包含 "slow:" 则故意模拟耗时操作以触发超时控制
type DemoRunner struct{}

func (DemoRunner) Run(ctx context.Context, payload string) (string, error) {
	delay := 15 * time.Millisecond
	if strings.HasPrefix(payload, "slow:") {
		delay = 180 * time.Millisecond
	}
	select {
	case <-time.After(delay):
		return "PROCESSED:" + strings.ToUpper(payload), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	hub := NewTaskHub(3, 16, DemoRunner{})
	defer hub.Close()

	// 使用标准库 httptest.NewServer 演练完整 HTTP 往返请求
	srv := httptest.NewServer(hub.Handler())
	defer srv.Close()

	fmt.Println("=== 综合实战：并发任务调度网关端到端演示 ===")
	postTask := func(payload string, timeoutMs int) {
		reqBytes, _ := json.Marshal(map[string]any{"payload": payload, "timeoutMs": timeoutMs})
		resp, err := srv.Client().Post(srv.URL+"/tasks", "application/json", bytes.NewReader(reqBytes))
		if err != nil {
			fmt.Println("请求异常:", err)
			return
		}
		defer resp.Body.Close()
		var rec TaskRecord
		_ = json.NewDecoder(resp.Body).Decode(&rec)
		fmt.Printf("HTTP %d | id=%s status=%s result=%q err=%q\n", resp.StatusCode, rec.ID, rec.Status, rec.Result, rec.Error)
	}

	// 1. 并发提交 3 个正常任务
	var clientWG sync.WaitGroup
	for _, p := range []string{"resize-avatar", "send-email", "sync-index"} {
		clientWG.Go(func() { postTask(p, 200) })
	}
	clientWG.Wait()

	// 2. 提交一个超慢任务，触发 60ms Context 超时熔断返回 HTTP 504
	postTask("slow:heavy-report", 60)

	// 3. 查看健康检查指标
	hResp, hErr := srv.Client().Get(srv.URL + "/health")
	if hErr != nil {
		fmt.Println("健康检查异常:", hErr)
		return
	}
	defer hResp.Body.Close()
	var health map[string]any
	_ = json.NewDecoder(hResp.Body).Decode(&health)
	fmt.Println("网关健康指标:", health)
	// -> 输出: 网关健康指标: map[completed:4 status:ok]
}
