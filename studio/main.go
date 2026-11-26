// ============================================================================
// GoLang 互动学习工作台后端服务 (net/http + //go:embed + os/exec)
// ============================================================================
// 本服务本身也是一个标准的 Go 工程实战示例，展示了：
//   1. //go:embed 将前端 HTML/CSS/JS 直接打包进单一可执行文件
//   2. net/http 标准库路由注册（Go 1.22+ 支持 "GET /api/..." 方法路由）
//   3. context.WithTimeout 限制外部命令（go run / go test）最长执行时间
//
// 启动方式：
//   go run ./studio
// ============================================================================

package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// [语法] Go 1.16+ embed 指令：编译期把 web 目录下全部静态资源嵌入二进制文件
//
//go:embed web/*
var webFS embed.FS

type LessonPayload struct {
	LessonMeta
	Readme       string            `json:"readme"`
	MainCode     string            `json:"mainCode"`
	ExtraCodes   map[string]string `json:"extraCodes"`
	ExerciseCode string            `json:"exerciseCode"`
	ExerciseTest string            `json:"exerciseTest"`
}

type RunRequest struct {
	LessonID string `json:"lessonId"`
	Mode     string `json:"mode"` // "run" | "test" | "race" | "exercise_test" | "sandbox"
	Code     string `json:"code"`
}

type RunResponse struct {
	Success    bool   `json:"success"`
	Command    string `json:"command"`
	Output     string `json:"output"`
	DurationMs int64  `json:"durationMs"`
}

type SaveExerciseRequest struct {
	LessonID string `json:"lessonId"`
	Code     string `json:"code"`
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP 服务监听地址")
	exportDir := flag.String("export", "", "导出纯静态站点到指定目录（用于 GitHub Pages 部署）")
	flag.Parse()

	rootDir, err := detectWorkspaceRoot()
	if err != nil {
		log.Fatalf("未找到 go.mod 工作区根目录: %v", err)
	}

	if *exportDir != "" {
		if err := exportStaticSite(rootDir, *exportDir); err != nil {
			log.Fatalf("导出静态站点失败: %v", err)
		}
		return
	}

	mux := http.NewServeMux()

	// 静态前端资源（从嵌入的 embed.FS 提供服务）
	subWeb, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(subWeb)))
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(rootDir, "assets")))))

	// API: 获取全部课程文档、源码与练习题
	mux.HandleFunc("GET /api/lessons", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, buildLessonsPayload(rootDir, true))
	})

	// API: 在受控超时环境下执行 go run / go test / -race / 沙盒代码
	mux.HandleFunc("POST /api/run", func(w http.ResponseWriter, r *http.Request) {
		var req RunRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求 JSON 格式错误"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()

		var resp RunResponse
		switch req.Mode {
		case "sandbox":
			resp = runSandboxCode(ctx, req.Code)
		default:
			meta, ok := findLessonByID(req.LessonID)
			if !ok {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知课程 ID"})
				return
			}
			resp = runLessonCommand(ctx, rootDir, meta, req.Mode)
		}
		writeJSON(w, http.StatusOK, resp)
	})

	// API: 保存练习代码并立刻执行 go test 判题
	mux.HandleFunc("POST /api/exercise/save", func(w http.ResponseWriter, r *http.Request) {
		var req SaveExerciseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求 JSON 格式错误"})
			return
		}
		meta, ok := findLessonByID(req.LessonID)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知课程 ID"})
			return
		}
		target := filepath.Join(rootDir, meta.ExerciseDir, "exercise.go")
		if err := os.WriteFile(target, []byte(req.Code), 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		resp := runLessonCommand(ctx, rootDir, meta, "exercise_test")
		writeJSON(w, http.StatusOK, resp)
	})

	// API: 重置某课练习为初始 TODO 模板
	mux.HandleFunc("POST /api/exercise/reset", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LessonID string `json:"lessonId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求 JSON 格式错误"})
			return
		}
		meta, ok := findLessonByID(req.LessonID)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知课程 ID"})
			return
		}
		target := filepath.Join(rootDir, meta.ExerciseDir, "exercise.go")
		if err := os.WriteFile(target, []byte(meta.ExerciseStub), 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"code": meta.ExerciseStub})
	})

	fmt.Printf("GoLang 互动学习工作台已启动: http://%s\n", *addr)
	fmt.Printf("工作区根目录: %s\n", rootDir)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func runLessonCommand(ctx context.Context, rootDir string, meta LessonMeta, mode string) RunResponse {
	var args []string
	switch mode {
	case "run":
		args = []string{"run", "./" + meta.LessonDir}
	case "race":
		args = []string{"run", "-race", "./" + meta.LessonDir}
	case "test":
		args = []string{"test", "-v", "./" + meta.LessonDir}
	case "exercise_test":
		args = []string{"test", "-v", "-race", "./" + meta.ExerciseDir}
	default:
		return RunResponse{Success: false, Output: "不支持的运行模式: " + mode}
	}

	return execGoCmd(ctx, rootDir, args)
}

func runSandboxCode(ctx context.Context, code string) RunResponse {
	tmpDir, err := os.MkdirTemp("", "go-studio-sandbox-*")
	if err != nil {
		return RunResponse{Success: false, Output: "创建沙盒目录失败: " + err.Error()}
	}
	defer os.RemoveAll(tmpDir)

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module sandbox\n\ngo 1.27\n"), 0o644); err != nil {
		return RunResponse{Success: false, Output: err.Error()}
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(code), 0o644); err != nil {
		return RunResponse{Success: false, Output: err.Error()}
	}
	return execGoCmd(ctx, tmpDir, []string{"run", "."})
}

func execGoCmd(ctx context.Context, dir string, args []string) RunResponse {
	start := time.Now()
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	elapsed := time.Since(start).Milliseconds()

	out := buf.String()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		out += "\n[系统提示] 执行超时（超过 12 秒已自动终止）"
	} else if err != nil && out == "" {
		out = err.Error()
	}

	return RunResponse{
		Success:    err == nil,
		Command:    "go " + joinArgs(args),
		Output:     out,
		DurationMs: elapsed,
	}
}

func joinArgs(args []string) string {
	var b bytes.Buffer
	for i, a := range args {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(a)
	}
	return b.String()
}

func detectWorkspaceRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not found go.mod in parent directories")
		}
		dir = parent
	}
}

func readFileText(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func buildLessonsPayload(rootDir string, includeWorkspace bool) map[string]any {
	items := make([]LessonPayload, 0, len(lessonsCatalog))
	for _, meta := range lessonsCatalog {
		item := LessonPayload{
			LessonMeta:   meta,
			Readme:       readFileText(filepath.Join(rootDir, meta.LessonDir, "README.md")),
			MainCode:     readFileText(filepath.Join(rootDir, meta.LessonDir, "main.go")),
			ExtraCodes:   make(map[string]string),
			ExerciseCode: readFileText(filepath.Join(rootDir, meta.ExerciseDir, "exercise.go")),
			ExerciseTest: readFileText(filepath.Join(rootDir, meta.ExerciseDir, "exercise_test.go")),
		}
		for _, extra := range meta.ExtraFiles {
			item.ExtraCodes[extra] = readFileText(filepath.Join(rootDir, meta.LessonDir, extra))
		}
		items = append(items, item)
	}
	res := map[string]any{
		"intro":   readFileText(filepath.Join(rootDir, "README.md")),
		"lessons": items,
	}
	if includeWorkspace {
		res["workspace"] = rootDir
	}
	return res
}

func exportStaticSite(rootDir, outDir string) error {
	cleanOut := filepath.Clean(outDir)
	absOut, err := filepath.Abs(cleanOut)
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return err
	}
	if cleanOut == "." || cleanOut == "/" || absOut == "/" || absOut == absRoot {
		return fmt.Errorf("拒绝清空受保护目录: %q", outDir)
	}

	if err := os.RemoveAll(absOut); err != nil {
		return err
	}
	if err := os.MkdirAll(absOut, 0o755); err != nil {
		return err
	}

	// 写入 .nojekyll，避免 GitHub Pages Jekyll 处理器忽略或改写静态资源
	if err := os.WriteFile(filepath.Join(absOut, ".nojekyll"), []byte(""), 0o644); err != nil {
		return err
	}

	// 1. 导出前端静态资源（web/*）
	subWeb, err := fs.Sub(webFS, "web")
	if err != nil {
		return err
	}
	err = fs.WalkDir(subWeb, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == "." {
			return nil
		}
		target := filepath.Join(absOut, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(subWeb, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return err
	}

	// 2. 覆盖 config.js 为纯静态模式标记
	if err := os.WriteFile(filepath.Join(absOut, "config.js"), []byte("window.__GO_STUDIO_STATIC__ = true;\n"), 0o644); err != nil {
		return err
	}

	// 3. 导出离线课程数据包 api/lessons.json
	apiDir := filepath.Join(absOut, "api")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		return err
	}
	payload := buildLessonsPayload(rootDir, false)
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(apiDir, "lessons.json"), jsonBytes, 0o644); err != nil {
		return err
	}

	// 4. 复制插图等静态资源目录 assets/
	assetsSrc := filepath.Join(rootDir, "assets")
	if _, err := os.Stat(assetsSrc); err == nil {
		if err := copyDir(assetsSrc, filepath.Join(absOut, "assets")); err != nil {
			return err
		}
	}

	fmt.Printf("静态站点导出完成: %s (共导出 %d 课，数据包 %.1f KB)\n",
		absOut, len(lessonsCatalog), float64(len(jsonBytes))/1024.0)
	return nil
}

func copyDir(srcDir, dstDir string) error {
	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
}
