package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestTaskHubHTTPFlowAndRace(t *testing.T) {
	hub := NewTaskHub(4, 32, DemoRunner{})
	defer hub.Close()
	handler := hub.Handler()

	// 1. 测试空 payload 返回 400
	badReq := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"payload":"  "}`))
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("期望 400, 实际 %d", badRec.Code)
	}

	// 2. 并发提交 12 个正常任务（-race 检测并发读写安全性）
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			body, _ := json.Marshal(map[string]any{"payload": "job", "timeoutMs": 200})
			req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("任务 %d 期望 200, 实际 %d: %s", i, rec.Code, rec.Body.String())
			}
		})
	}
	wg.Wait()

	// 3. 测试超时任务返回 504 Gateway Timeout
	slowReq := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"payload":"slow:export","timeoutMs":40}`))
	slowRec := httptest.NewRecorder()
	handler.ServeHTTP(slowRec, slowReq)
	if slowRec.Code != http.StatusGatewayTimeout {
		t.Fatalf("超时任务期望 504, 实际 %d (%s)", slowRec.Code, slowRec.Body.String())
	}

	// 4. 查询已存储任务与健康统计
	getReq := httptest.NewRequest(http.MethodGet, "/tasks?id=task-001", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("查询 task-001 期望 200, 实际 %d", getRec.Code)
	}
}
func TestConcurrentSubmitAndClose(t *testing.T) {
	for range 10 {
		hub := NewTaskHub(2, 4, DemoRunner{})
		start := make(chan struct{})
		var wg sync.WaitGroup

		for range 12 {
			wg.Go(func() {
				<-start
				ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
				defer cancel()
				if _, err := hub.Submit(ctx, "job"); err != nil &&
					!errors.Is(err, ErrHubClosed) &&
					!errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("unexpected submit error: %v", err)
				}
			})
		}

		close(start)
		hub.Close()
		wg.Wait()
	}
}
