(function () {
  const STORAGE_KEY = "go_learning_studio_v1";

  const state = {
    lessons: [],
    currentLessonId: "01",
    currentFileKey: "main.go",
    currentLab: "slice",
    currentTopicId: "vars",
    practiceLessonId: "01",
    progress: loadProgress()
  };

  function loadProgress() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        return {
          doneLessons: parsed.doneLessons || {},
          quizAnswers: parsed.quizAnswers || {},
          passedExercises: parsed.passedExercises || {},
          theme: parsed.theme || "dark"
        };
      }
    } catch (_) {}
    return { doneLessons: {}, quizAnswers: {}, passedExercises: {}, theme: "dark" };
  }

  function saveProgress() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state.progress));
    updateStatsBar();
  }

  async function init() {
    document.documentElement.setAttribute("data-theme", state.progress.theme || "dark");
    bindGlobalEvents();

    const res = await fetch("/api/lessons");
    const data = await res.json();
    state.lessons = data.lessons || [];
    if (state.lessons.length > 0) {
      state.currentLessonId = state.lessons[0].id;
      state.practiceLessonId = state.lessons[0].id;
    }

    renderSidebar();
    selectLesson(state.currentLessonId);
    renderCompareView();
    renderPracticeView();
    window.InteractiveLabs.render(state.currentLab, document.getElementById("labStage"));
    updateStatsBar();
  }

  function bindGlobalEvents() {
    // 顶部主导航切换
    document.querySelectorAll(".nav-tab").forEach((btn) => {
      btn.onclick = () => {
        document.querySelectorAll(".nav-tab").forEach((b) => b.classList.remove("active"));
        document.querySelectorAll(".tab-panel").forEach((p) => p.classList.remove("active"));
        btn.classList.add("active");
        document.getElementById("tab-" + btn.dataset.tab).classList.add("active");
      };
    });

    // 课程内子页签切换
    document.querySelectorAll(".subtab").forEach((btn) => {
      btn.onclick = () => {
        document.querySelectorAll(".subtab").forEach((b) => b.classList.remove("active"));
        document.querySelectorAll(".subpanel").forEach((p) => p.classList.remove("active"));
        btn.classList.add("active");
        document.getElementById("sub-" + btn.dataset.subtab).classList.add("active");
      };
    });

    // 主题切换
    document.getElementById("themeToggle").onclick = () => {
      const next = document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-theme", next);
      state.progress.theme = next;
      saveProgress();
    };

    // 搜索框
    document.getElementById("lessonSearch").oninput = () => renderSidebar();

    // 运行按钮
    document.getElementById("btnRunLesson").onclick = () => runCurrentLesson("run");
    document.getElementById("btnRunRace").onclick = () => runCurrentLesson("race");
    document.getElementById("btnRunTest").onclick = () => runCurrentLesson("test");
    document.getElementById("btnToggleDone").onclick = toggleCurrentLessonDone;

    // 沙盒
    document.getElementById("btnImportToSandbox").onclick = () => {
      const lesson = getLesson(state.currentLessonId);
      if (lesson) document.getElementById("sandboxEditor").value = lesson.mainCode;
    };
    document.getElementById("btnRunSandbox").onclick = runSandbox;

    // 实验室切换
    document.querySelectorAll(".lab-btn").forEach((btn) => {
      btn.onclick = () => {
        document.querySelectorAll(".lab-btn").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        state.currentLab = btn.dataset.lab;
        window.InteractiveLabs.render(state.currentLab, document.getElementById("labStage"));
      };
    });

    // 五语言勾选切换
    document.querySelectorAll(".lang-check").forEach((cb) => {
      cb.onchange = () => renderCompareView();
    });

    // 练习保存判题 & 重置
    document.getElementById("btnGradeExercise").onclick = gradeExercise;
    document.getElementById("btnResetExercise").onclick = resetExercise;

    // 编辑器支持 Tab 键缩进
    ["sandboxEditor", "exerciseEditor"].forEach((id) => {
      const el = document.getElementById(id);
      el.addEventListener("keydown", (e) => {
        if (e.key === "Tab") {
          e.preventDefault();
          const start = el.selectionStart;
          const end = el.selectionEnd;
          el.value = el.value.substring(0, start) + "\t" + el.value.substring(end);
          el.selectionStart = el.selectionEnd = start + 1;
        }
      });
    });
  }

  function getLesson(id) {
    return state.lessons.find((l) => l.id === id);
  }

  function updateStatsBar() {
    const doneCount = Object.values(state.progress.doneLessons).filter(Boolean).length;
    const totalLessons = state.lessons.length || 16;
    document.getElementById("lessonProgressText").textContent = `${doneCount} / ${totalLessons}`;
    document.getElementById("lessonProgressBar").style.width = `${Math.round((doneCount / totalLessons) * 100)}%`;

    let quizCorrect = 0;
    Object.keys(window.LESSON_QUIZZES).forEach((lid) => {
      const qs = window.LESSON_QUIZZES[lid];
      qs.forEach((q, idx) => {
        if (state.progress.quizAnswers[`${lid}_${idx}`] === q.answer) quizCorrect++;
      });
    });
    document.getElementById("quizScoreText").textContent = `${quizCorrect} / 32`;

    const exCount = Object.values(state.progress.passedExercises).filter(Boolean).length;
    document.getElementById("exercisePassText").textContent = `${exCount} / ${totalLessons}`;
  }

  // ---------------- Tab 1: 课程目录与代码运行 ----------------
  function renderSidebar() {
    const query = (document.getElementById("lessonSearch").value || "").trim().toLowerCase();
    const listEl = document.getElementById("lessonList");
    let lastStage = "";
    let html = "";

    state.lessons.forEach((l) => {
      if (query && !l.title.toLowerCase().includes(query) && !l.stage.toLowerCase().includes(query)) {
        return;
      }
      if (l.stage !== lastStage) {
        lastStage = l.stage;
        html += `<div class="stage-group-label">${escapeHtml(l.stage)}</div>`;
      }
      const done = !!state.progress.doneLessons[l.id];
      const active = l.id === state.currentLessonId;
      html += `
        <div class="lesson-item ${active ? "active" : ""}" data-id="${l.id}">
          <span class="lesson-check ${done ? "done" : ""}" data-check="${l.id}" title="点击打卡">${done ? "✓" : ""}</span>
          <span class="lesson-item-title">${escapeHtml(l.title)}</span>
        </div>`;
    });

    listEl.innerHTML = html || '<div class="muted" style="padding:12px">未找到匹配课程</div>';

    listEl.querySelectorAll(".lesson-item").forEach((el) => {
      el.onclick = (e) => {
        const checkId = e.target.getAttribute("data-check");
        if (checkId) {
          state.progress.doneLessons[checkId] = !state.progress.doneLessons[checkId];
          saveProgress();
          renderSidebar();
          if (checkId === state.currentLessonId) updateDoneBtn();
          return;
        }
        selectLesson(el.dataset.id);
      };
    });
  }

  function selectLesson(id) {
    state.currentLessonId = id;
    state.currentFileKey = "main.go";
    const lesson = getLesson(id);
    if (!lesson) return;

    document.getElementById("currentStageTag").textContent = lesson.stage;
    document.getElementById("currentLessonTitle").textContent = lesson.title;
    document.getElementById("btnRunTest").style.display = lesson.hasTest ? "inline-block" : "none";
    document.getElementById("sandboxEditor").value = lesson.mainCode;

    renderFilePills(lesson);
    renderCodeViewer(lesson.mainCode);
    document.getElementById("lessonReadmeView").innerHTML = renderMarkdown(lesson.readme || "暂无笔记");
    updateDoneBtn();
    renderSidebar();
  }

  function renderFilePills(lesson) {
    const wrap = document.getElementById("extraFilePills");
    const files = ["main.go", ...(lesson.extraFiles || [])];
    wrap.innerHTML = files
      .map(
        (f) =>
          `<button class="file-pill ${f === state.currentFileKey ? "active" : ""}" data-file="${escapeHtml(f)}">${escapeHtml(f)}</button>`
      )
      .join("");

    wrap.querySelectorAll(".file-pill").forEach((btn) => {
      btn.onclick = () => {
        state.currentFileKey = btn.dataset.file;
        const code =
          state.currentFileKey === "main.go" ? lesson.mainCode : lesson.extraCodes[state.currentFileKey] || "";
        renderCodeViewer(code);
        renderFilePills(lesson);
        // 自动切到源码tab
        document.querySelector('.subtab[data-subtab="code"]').click();
      };
    });
  }

  function updateDoneBtn() {
    const btn = document.getElementById("btnToggleDone");
    const done = !!state.progress.doneLessons[state.currentLessonId];
    btn.textContent = done ? "✅ 已掌握（点击取消）" : "✓ 标记掌握";
    btn.className = done ? "btn btn-done" : "btn btn-outline";
  }

  function toggleCurrentLessonDone() {
    state.progress.doneLessons[state.currentLessonId] = !state.progress.doneLessons[state.currentLessonId];
    saveProgress();
    updateDoneBtn();
    renderSidebar();
  }

  async function runCurrentLesson(mode) {
    const metaEl = document.getElementById("terminalMeta");
    const outEl = document.getElementById("lessonTerminal");
    metaEl.className = "terminal-meta";
    metaEl.textContent = "正在编译并运行...";
    outEl.textContent = "$ 执行中，请稍候...";

    try {
      const res = await fetch("/api/run", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ lessonId: state.currentLessonId, mode })
      });
      const data = await res.json();
      metaEl.className = "terminal-meta " + (data.success ? "ok" : "err");
      metaEl.textContent = `${data.success ? "EXIT 0 (成功)" : "EXIT NON-ZERO (失败)"} · ${data.durationMs} ms · $ ${data.command}`;
      outEl.textContent = data.output || "(无输出)";
    } catch (err) {
      metaEl.className = "terminal-meta err";
      metaEl.textContent = "请求失败";
      outEl.textContent = String(err);
    }
  }

  async function runSandbox() {
    const code = document.getElementById("sandboxEditor").value;
    const metaEl = document.getElementById("terminalMeta");
    const outEl = document.getElementById("lessonTerminal");
    metaEl.className = "terminal-meta";
    metaEl.textContent = "正在沙盒中运行...";
    outEl.textContent = "$ go run (sandbox)...";

    try {
      const res = await fetch("/api/run", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ mode: "sandbox", code })
      });
      const data = await res.json();
      metaEl.className = "terminal-meta " + (data.success ? "ok" : "err");
      metaEl.textContent = `${data.success ? "沙盒运行成功" : "沙盒编译/运行出错"} · ${data.durationMs} ms`;
      outEl.textContent = data.output || "(无输出)";
    } catch (err) {
      metaEl.className = "terminal-meta err";
      outEl.textContent = String(err);
    }
  }

  // ---------------- Tab 3: 五语言对照台 ----------------
  function renderCompareView() {
    const pillsEl = document.getElementById("compareTopicPills");
    pillsEl.innerHTML = window.COMPARE_TOPICS.map(
      (t) =>
        `<button class="topic-pill ${t.id === state.currentTopicId ? "active" : ""}" data-tid="${t.id}">${escapeHtml(t.title)}</button>`
    ).join("");

    pillsEl.querySelectorAll(".topic-pill").forEach((b) => {
      b.onclick = () => {
        state.currentTopicId = b.dataset.tid;
        renderCompareView();
      };
    });

    const selectedLangs = ["go"];
    document.querySelectorAll(".lang-check").forEach((cb) => {
      if (cb.checked) selectedLangs.push(cb.value);
    });

    const langLabels = {
      go: "Go (标准惯例)",
      java: "Java",
      kotlin: "Kotlin",
      python: "Python",
      js: "JavaScript"
    };

    const topic = window.COMPARE_TOPICS.find((t) => t.id === state.currentTopicId) || window.COMPARE_TOPICS[0];
    const cardsHtml = selectedLangs
      .map(
        (lang) => `
      <div class="lang-card ${lang === "go" ? "is-go" : ""}">
        <div class="lang-card-head">
          <span>${langLabels[lang]}</span>
          ${lang === "go" ? '<span style="color:var(--accent)">基准</span>' : ""}
        </div>
        <pre>${highlightGoLike(topic.snippets[lang] || "")}</pre>
      </div>`
      )
      .join("");

    document.getElementById("compareContent").innerHTML = `
      <div class="lab-explain" style="margin-top:0">
        <b>${escapeHtml(topic.title)} · 心智迁移要点：</b>${escapeHtml(topic.takeaway)}
      </div>
      <div class="compare-grid">${cardsHtml}</div>
    `;
  }

  // ---------------- Tab 4: 闯关小测 & 练习判题 ----------------
  function renderPracticeView() {
    const listEl = document.getElementById("practiceLessonList");
    listEl.innerHTML = state.lessons
      .map((l) => {
        const passed = !!state.progress.passedExercises[l.id];
        const qs = window.LESSON_QUIZZES[l.id] || [];
        let correct = 0;
        qs.forEach((q, i) => {
          if (state.progress.quizAnswers[`${l.id}_${i}`] === q.answer) correct++;
        });
        return `
          <div class="practice-item ${l.id === state.practiceLessonId ? "active" : ""}" data-id="${l.id}">
            <span>${escapeHtml(l.title.slice(0, 18))}</span>
            <span style="font-size:11px;color:${passed ? "var(--green)" : "var(--muted)"}">
              ${correct}/${qs.length} · ${passed ? "✅" : "○"}
            </span>
          </div>`;
      })
      .join("");

    listEl.querySelectorAll(".practice-item").forEach((el) => {
      el.onclick = () => {
        state.practiceLessonId = el.dataset.id;
        renderPracticeView();
      };
    });

    const lesson = getLesson(state.practiceLessonId);
    if (!lesson) return;

    document.getElementById("quizLessonHeading").textContent = `${lesson.title} · 随堂易错坑小测`;
    const qs = window.LESSON_QUIZZES[lesson.id] || [];
    let lessonCorrect = 0;

    const quizHtml = qs
      .map((q, qIdx) => {
        const key = `${lesson.id}_${qIdx}`;
        const picked = state.progress.quizAnswers[key];
        const answered = picked !== undefined;
        if (picked === q.answer) lessonCorrect++;

        const optsHtml = q.options
          .map((opt, oIdx) => {
            let cls = "quiz-opt";
            if (answered) {
              if (oIdx === q.answer) cls += " correct";
              else if (oIdx === picked) cls += " wrong";
            }
            return `<button class="${cls}" data-q="${qIdx}" data-o="${oIdx}">${String.fromCharCode(65 + oIdx)}. ${escapeHtml(opt)}</button>`;
          })
          .join("");

        return `
          <div class="quiz-box">
            <div class="quiz-q">${qIdx + 1}. ${escapeHtml(q.q)}</div>
            ${q.code ? `<div class="quiz-code">${escapeHtml(q.code)}</div>` : ""}
            <div class="quiz-options">${optsHtml}</div>
            ${
              answered
                ? `<div class="quiz-exp">${picked === q.answer ? "✅ 回答正确！" : "❌ 再想想看："} ${escapeHtml(q.explain)}</div>`
                : ""
            }
          </div>`;
      })
      .join("");

    document.getElementById("quizLessonBadge").textContent = `${lessonCorrect} / ${qs.length} 正确`;
    const qContainer = document.getElementById("quizContainer");
    qContainer.innerHTML = quizHtml;
    qContainer.querySelectorAll(".quiz-opt").forEach((btn) => {
      btn.onclick = () => {
        const key = `${lesson.id}_${btn.dataset.q}`;
        state.progress.quizAnswers[key] = Number(btn.dataset.o);
        saveProgress();
        renderPracticeView();
      };
    });

    // 练习编辑器部分
    document.getElementById("exerciseHeading").textContent = `第 ${lesson.id} 课 · 编程练习与自动判题`;
    document.getElementById("exerciseFileLabel").textContent = `${lesson.exerciseDir}/exercise.go`;
    document.getElementById("exerciseEditor").value = lesson.exerciseCode || "";
    renderCodeViewer(lesson.exerciseTest || "", document.getElementById("exerciseTestView"));
  }

  async function gradeExercise() {
    const lesson = getLesson(state.practiceLessonId);
    if (!lesson) return;
    const code = document.getElementById("exerciseEditor").value;
    lesson.exerciseCode = code;

    const term = document.getElementById("exerciseTerminal");
    term.textContent = "$ 正在保存并运行 go test -v -race ...";

    try {
      const res = await fetch("/api/exercise/save", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ lessonId: lesson.id, code })
      });
      const data = await res.json();
      term.textContent = `$ ${data.command} (${data.durationMs}ms)\n\n${data.output}`;
      if (data.success) {
        state.progress.passedExercises[lesson.id] = true;
        saveProgress();
        renderPracticeView();
      }
    } catch (err) {
      term.textContent = "判题请求失败: " + err;
    }
  }

  async function resetExercise() {
    const lesson = getLesson(state.practiceLessonId);
    if (!lesson) return;
    const res = await fetch("/api/exercise/reset", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ lessonId: lesson.id })
    });
    const data = await res.json();
    if (data.code) {
      lesson.exerciseCode = data.code;
      document.getElementById("exerciseEditor").value = data.code;
      document.getElementById("exerciseTerminal").textContent = "已重置为初始 TODO 模板。";
    }
  }

  // ---------------- 轻量语法高亮 & Markdown 渲染 ----------------
  function renderCodeViewer(code, targetEl) {
    const el = targetEl || document.getElementById("lessonCodeView");
    el.innerHTML = highlightGoLike(code);
  }

  function highlightGoLike(code) {
    const escaped = escapeHtml(code);
    const lines = escaped.split("\n").map((line) => {
      // 整行注释或行尾注释处理
      const cIdx = findCommentIndex(line);
      let body = cIdx >= 0 ? line.slice(0, cIdx) : line;
      let comment = cIdx >= 0 ? line.slice(cIdx) : "";

      body = body
        .replace(/(&quot;[^&]*?&quot;|`[^`]*?`)/g, '<span class="tok-str">$1</span>')
        .replace(
          /\b(package|import|func|var|const|type|struct|interface|return|if|else|for|range|switch|case|default|fallthrough|defer|go|select|chan|map|break|continue|nil|true|false|iota|make|new|len|cap|append|copy|delete|close|panic|recover|any|comparable|error)\b/g,
          '<span class="tok-kw">$1</span>'
        );

      if (comment) {
        comment = comment.replace(/(\[(?:语法|原理|对比|注意|避坑|最佳实践|练习 \d+)\])/g, '<span class="tok-tag">$1</span>');
        comment = `<span class="tok-comment">${comment}</span>`;
      }
      return body + comment;
    });
    return lines.join("\n");
  }

  function findCommentIndex(escapedLine) {
    let inStr = false;
    for (let i = 0; i < escapedLine.length - 1; i++) {
      if (escapedLine.slice(i, i + 6) === "&quot;") {
        inStr = !inStr;
        i += 5;
        continue;
      }
      if (!inStr && escapedLine[i] === "/" && escapedLine[i + 1] === "/") {
        return i;
      }
    }
    return -1;
  }

  function renderMarkdown(md) {
    const lines = md.replace(/\r\n/g, "\n").split("\n");
    let out = [];
    let inCode = false;
    let codeBuf = [];
    let inTable = false;
    let tableRows = [];

    const flushTable = () => {
      if (!inTable || tableRows.length === 0) return;
      let html = "<table><thead><tr>";
      const header = tableRows[0];
      header.forEach((c) => (html += `<th>${inlineMd(c)}</th>`));
      html += "</tr></thead><tbody>";
      for (let i = 1; i < tableRows.length; i++) {
        if (tableRows[i].every((c) => /^:?-+:?$/.test(c.trim()))) continue;
        html += "<tr>";
        tableRows[i].forEach((c) => (html += `<td>${inlineMd(c)}</td>`));
        html += "</tr>";
      }
      html += "</tbody></table>";
      out.push(html);
      inTable = false;
      tableRows = [];
    };

    for (const rawLine of lines) {
      if (rawLine.startsWith("```")) {
        flushTable();
        if (!inCode) {
          inCode = true;
          codeBuf = [];
        } else {
          out.push(`<pre><code>${escapeHtml(codeBuf.join("\n"))}</code></pre>`);
          inCode = false;
        }
        continue;
      }
      if (inCode) {
        codeBuf.push(rawLine);
        continue;
      }
      if (rawLine.trim().startsWith("|") && rawLine.trim().endsWith("|")) {
        inTable = true;
        const cells = rawLine
          .trim()
          .slice(1, -1)
          .split("|")
          .map((c) => c.trim());
        tableRows.push(cells);
        continue;
      } else {
        flushTable();
      }

      if (/^---+$/.test(rawLine.trim())) {
        out.push("<hr/>");
      } else if (rawLine.startsWith("### ")) {
        out.push(`<h3>${inlineMd(rawLine.slice(4))}</h3>`);
      } else if (rawLine.startsWith("## ")) {
        out.push(`<h2>${inlineMd(rawLine.slice(3))}</h2>`);
      } else if (rawLine.startsWith("# ")) {
        out.push(`<h1>${inlineMd(rawLine.slice(2))}</h1>`);
      } else if (rawLine.startsWith("> ")) {
        out.push(`<blockquote>${inlineMd(rawLine.slice(2))}</blockquote>`);
      } else if (/^\s*[-*]\s+/.test(rawLine)) {
        out.push(`<li>${inlineMd(rawLine.replace(/^\s*[-*]\s+/, ""))}</li>`);
      } else if (/^\s*\d+\.\s+/.test(rawLine)) {
        out.push(`<li>${inlineMd(rawLine.replace(/^\s*\d+\.\s+/, ""))}</li>`);
      } else if (rawLine.trim() === "") {
        out.push("");
      } else {
        out.push(`<p>${inlineMd(rawLine)}</p>`);
      }
    }
    flushTable();
    return out.join("\n");
  }

  function inlineMd(str) {
    return escapeHtml(str)
      .replace(/!\[([^\]]*)\]\(([^)]+)\)/g, (_, alt, src) => {
        const cleanSrc = src.replace(/^(\.\.\/)+assets\//, "/assets/");
        return `<div class="sketch-frame"><img src="${cleanSrc}" alt="${alt}" loading="lazy" /></div>`;
      })
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
      .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<span style="color:var(--accent)">$1</span>');
  }

  init();
})();
