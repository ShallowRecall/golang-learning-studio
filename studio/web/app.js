(function () {
  const STORAGE_KEY = "go_learning_studio_v2";
  const LEGACY_KEY = "go_learning_studio_v1";

  const LESSON_TO_LAB = {
    "02": "utf8",
    "04": "slice",
    "06": "pointer",
    "08": "defer",
    "11": "iface",
    "14": "chan",
    "15": "context"
  };

  const LESSON_TO_TOPIC = {
    "01": "vars",
    "02": "strings",
    "03": "control_flow",
    "04": "slices",
    "05": "maps",
    "06": "pointers",
    "07": "functions",
    "08": "defer_panic",
    "09": "errors",
    "10": "oop",
    "11": "iface",
    "12": "generics",
    "13": "packages",
    "14": "concurrency",
    "15": "sync_ctx",
    "16": "testing",
    "17": "modern_go",
    "18": "capstone"
  };

  const state = {
    isStaticMode: Boolean(window.__GO_STUDIO_STATIC__),
    introMarkdown: "",
    lessons: [],
    initialExerciseCodes: {},
    currentLessonId: "00",
    currentMode: "readme",
    currentFileKey: "main.go",
    currentLab: "slice",
    currentTopicId: "vars",
    sandboxOpen: false,
    pendingSelection: null, // { startOffset, endOffset, quote }
    editingHighlightId: null,
    thoughtDraftColor: "yellow",
    progress: loadProgress()
  };

  function loadProgress() {
    const defaults = {
      doneLessons: {},
      quizAnswers: {},
      passedExercises: {},
      exerciseDrafts: {},
      notes: {},
      highlights: {},
      theme: "light",
      fontSize: "16",
      readingWidth: "800",
      sidebarCollapsed: false,
      selectionToolbarEnabled: true
    };

    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        return {
          ...defaults,
          ...parsed,
          doneLessons: parsed.doneLessons || {},
          quizAnswers: parsed.quizAnswers || {},
          passedExercises: parsed.passedExercises || {},
          exerciseDrafts: parsed.exerciseDrafts || {},
          notes: parsed.notes || {},
          highlights: parsed.highlights || {},
          selectionToolbarEnabled: parsed.selectionToolbarEnabled !== false
        };
      }
      const legacyRaw = localStorage.getItem(LEGACY_KEY);
      if (legacyRaw) {
        const legacy = JSON.parse(legacyRaw);
        return {
          ...defaults,
          doneLessons: legacy.doneLessons || {},
          quizAnswers: legacy.quizAnswers || {},
          passedExercises: legacy.passedExercises || {}
        };
      }
    } catch (_) {}
    return defaults;
  }

  function saveProgress() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state.progress));
    updateStatsBar();
  }

  function applySettings() {
    const theme = state.progress.theme === "dark" ? "dark" : "light";
    const fontSize = state.progress.fontSize || "16";
    const width = state.progress.readingWidth || "800";
    const selEnabled = state.progress.selectionToolbarEnabled !== false;

    document.documentElement.setAttribute("data-theme", theme);
    document.documentElement.style.setProperty("--prose-size", `${fontSize}px`);
    document.documentElement.style.setProperty("--reading-max-w", `${width}px`);

    const shell = document.getElementById("appShell");
    if (shell) {
      shell.classList.toggle("sidebar-collapsed", !!state.progress.sidebarCollapsed);
    }

    document.querySelectorAll("#themeSeg button").forEach((b) => {
      b.classList.toggle("active", b.dataset.theme === theme);
    });
    document.querySelectorAll("#fontSizeSeg button").forEach((b) => {
      b.classList.toggle("active", b.dataset.size === String(fontSize));
    });
    document.querySelectorAll("#widthSeg button").forEach((b) => {
      b.classList.toggle("active", b.dataset.width === String(width));
    });
    document.querySelectorAll("#selToolbarSeg button").forEach((b) => {
      b.classList.toggle("active", (b.dataset.enabled === "true") === selEnabled);
    });
  }

  async function init() {
    applySettings();
    bindGlobalEvents();

    const dataUrl = state.isStaticMode ? "./api/lessons.json" : "./api/lessons";
    try {
      const res = await fetch(dataUrl);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      state.introMarkdown = data.intro || "";
      state.lessons = data.lessons || [];
      state.initialExerciseCodes = {};
      state.lessons.forEach((l) => {
        state.initialExerciseCodes[l.id] = l.exerciseCode || "";
      });
    } catch (err) {
      document.getElementById("currentLessonTitle").textContent = state.isStaticMode
        ? "静态课程数据加载失败"
        : "无法连接到本地 Go 学习服务";
      document.getElementById("lessonReadmeView").innerHTML = state.isStaticMode
        ? `<p>未能读取 <code>./api/lessons.json</code>，请检查静态站点部署文件是否完整：${escapeHtml(String(err))}</p>`
        : `<p>请确认已执行 <code>go run ./studio</code> 并检查网络请求：${escapeHtml(String(err))}</p>`;
      return;
    }

    if (state.isStaticMode) {
      applyStaticModeUI();
    }

    const params = new URLSearchParams(window.location.search);
    const urlLesson = params.get("lesson");
    if (urlLesson === "00" || getLesson(urlLesson)) {
      state.currentLessonId = urlLesson;
    } else if (!state.introMarkdown && state.lessons.length > 0) {
      state.currentLessonId = state.lessons[0].id;
    } else {
      state.currentLessonId = "00";
    }

    renderSidebar();
    selectLesson(state.currentLessonId, { scrollTop: false, updateUrl: false });
    renderCompareView();
    window.InteractiveLabs.render(state.currentLab, document.getElementById("labStage"));
    updateStatsBar();
    updateToc();
  }

  function applyStaticModeUI() {
    const runBtn = document.getElementById("btnRunLesson");
    const raceBtn = document.getElementById("btnRunRace");
    const testBtn = document.getElementById("btnRunTest");
    const sandboxBtn = document.getElementById("btnRunSandbox");
    const gradeBtn = document.getElementById("btnGradeExercise");

    if (runBtn) runBtn.textContent = "📋 复制 go run 命令";
    if (raceBtn) raceBtn.textContent = "⚡ 复制 -race 命令";
    if (testBtn) testBtn.textContent = "🧪 复制 go test 命令";
    if (sandboxBtn) sandboxBtn.textContent = "📋 复制沙盒代码";
    if (gradeBtn) gradeBtn.textContent = "💾 暂存草稿 & 复制判题命令";
  }

  function bindGlobalEvents() {
    // 模式胶囊切换栏
    document.querySelectorAll("#modeNav .mode-pill").forEach((btn) => {
      btn.onclick = () => switchMode(btn.dataset.mode);
    });

    // 左侧边栏收起 / 展开
    document.getElementById("btnCollapseSidebar").onclick = () => {
      state.progress.sidebarCollapsed = true;
      applySettings();
      saveProgress();
    };
    document.getElementById("btnExpandSidebar").onclick = () => {
      state.progress.sidebarCollapsed = false;
      applySettings();
      saveProgress();
    };

    // 顶部浅色 / 深色主题切换
    document.getElementById("themeToggle").onclick = () => {
      state.progress.theme = state.progress.theme === "dark" ? "light" : "dark";
      applySettings();
      saveProgress();
    };

    // 搜索框
    document.getElementById("lessonSearch").oninput = () => renderSidebar();

    // 复制链接按钮（兼容本地根路径与 GitHub Pages 子路径）
    document.getElementById("btnCopyLink").onclick = () => {
      const url = `${window.location.origin}${window.location.pathname}?lesson=${encodeURIComponent(state.currentLessonId)}`;
      copyText(url);
      const btn = document.getElementById("btnCopyLink");
      const label = btn.querySelector("span");
      btn.classList.add("copied");
      label.textContent = "已复制链接";
      setTimeout(() => {
        btn.classList.remove("copied");
        label.textContent = "复制链接";
      }, 1800);
    };

    // 阅读设置浮窗
    const settingsPop = document.getElementById("settingsPopover");
    document.getElementById("btnOpenSettings").onclick = () => {
      settingsPop.style.display = "flex";
    };
    document.getElementById("btnCloseSettings").onclick = () => {
      settingsPop.style.display = "none";
    };
    settingsPop.onclick = (e) => {
      if (e.target === settingsPop) settingsPop.style.display = "none";
    };

    document.querySelectorAll("#themeSeg button").forEach((btn) => {
      btn.onclick = () => {
        state.progress.theme = btn.dataset.theme;
        applySettings();
        saveProgress();
      };
    });
    document.querySelectorAll("#fontSizeSeg button").forEach((btn) => {
      btn.onclick = () => {
        state.progress.fontSize = btn.dataset.size;
        applySettings();
        saveProgress();
      };
    });
    document.querySelectorAll("#widthSeg button").forEach((btn) => {
      btn.onclick = () => {
        state.progress.readingWidth = btn.dataset.width;
        applySettings();
        saveProgress();
      };
    });
    document.querySelectorAll("#selToolbarSeg button").forEach((btn) => {
      btn.onclick = () => {
        state.progress.selectionToolbarEnabled = btn.dataset.enabled === "true";
        applySettings();
        saveProgress();
        if (!state.progress.selectionToolbarEnabled) hideSelectionToolbar();
      };
    });

    // 我的笔记浮窗（包含划词想法列表 + 整课自由笔记）
    const notesPop = document.getElementById("notesPopover");
    const noteArea = document.getElementById("lessonNoteArea");
    document.getElementById("btnOpenNotes").onclick = () => {
      const lesson = getLesson(state.currentLessonId);
      document.getElementById("notesDialogTitle").textContent =
        state.currentLessonId === "00"
          ? "课程导学笔记（自动保存至本地）"
          : lesson
          ? `第 ${lesson.id} 课学习笔记（自动保存至本地）`
          : "本课学习笔记（自动保存至本地）";
      renderNotesHighlightsList();
      noteArea.value = state.progress.notes[state.currentLessonId] || "";
      notesPop.style.display = "flex";
    };
    document.getElementById("btnCloseNotes").onclick = () => {
      notesPop.style.display = "none";
    };
    notesPop.onclick = (e) => {
      if (e.target === notesPop) notesPop.style.display = "none";
    };
    noteArea.oninput = () => {
      state.progress.notes[state.currentLessonId] = noteArea.value;
      saveProgress();
    };

    // 划词浮动工具条 & 写想法弹窗
    bindHighlightEvents();

    // 图片点击放大灯箱（文章配图 & 实验室小黑手绘图通用）
    const lightbox = document.getElementById("imgLightbox");
    const lightboxImg = document.getElementById("lightboxImg");
    document.addEventListener("click", (e) => {
      const img = e.target.closest(".sketch-frame img");
      if (img) {
        lightboxImg.src = img.currentSrc || img.src;
        lightboxImg.alt = img.alt || "";
        lightbox.style.display = "flex";
      }
    });
    lightbox.onclick = () => {
      lightbox.style.display = "none";
      lightboxImg.src = "";
    };

    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        settingsPop.style.display = "none";
        notesPop.style.display = "none";
        document.getElementById("thoughtPopover").style.display = "none";
        lightbox.style.display = "none";
        lightboxImg.src = "";
        hideSelectionToolbar();
      }
    });

    // 标记完成 & 上下课导航
    document.getElementById("btnToggleDone").onclick = toggleCurrentLessonDone;
    document.getElementById("btnPrevLesson").onclick = () => stepLesson(-1);
    document.getElementById("btnNextLesson").onclick = () => stepLesson(1);

    // 运行按钮与沙盒切换
    document.getElementById("btnRunLesson").onclick = () => runCurrentLesson("run");
    document.getElementById("btnRunRace").onclick = () => runCurrentLesson("race");
    document.getElementById("btnRunTest").onclick = () => runCurrentLesson("test");

    document.getElementById("btnToggleSandbox").onclick = () => {
      setSandboxOpen(!state.sandboxOpen);
    };
    document.getElementById("btnImportToSandbox").onclick = () => {
      const lesson = getLesson(state.currentLessonId);
      if (lesson) document.getElementById("sandboxEditor").value = lesson.mainCode;
    };
    document.getElementById("btnRunSandbox").onclick = runSandbox;

    // 实验室手动切换
    document.querySelectorAll("#labSelector .lab-btn").forEach((btn) => {
      btn.onclick = () => selectLab(btn.dataset.lab);
    });

    // 五语言勾选切换
    document.querySelectorAll(".lang-check").forEach((cb) => {
      cb.onchange = () => {
        cb.closest(".lang-chip")?.classList.toggle("active", cb.checked);
        renderCompareView();
      };
    });

    // 练习保存判题 & 重置
    document.getElementById("btnGradeExercise").onclick = gradeExercise;
    document.getElementById("btnResetExercise").onclick = resetExercise;

    // 编辑器支持 Tab 键缩进 + 静态模式下练习草稿自动保存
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

    document.getElementById("exerciseEditor").addEventListener("input", (e) => {
      if (!state.isStaticMode || state.currentLessonId === "00") return;
      state.progress.exerciseDrafts[state.currentLessonId] = e.target.value;
      saveProgress();
    });

    // 精讲笔记内部相对链接拦截（跳源码、跳转对应课程，并处理高亮点击）
    document.getElementById("lessonReadmeView").addEventListener("click", (e) => {
      const hlTarget = e.target.closest(".hl-mark, .thought-badge");
      if (hlTarget && hlTarget.dataset.hlId) {
        e.preventDefault();
        openThoughtEditorById(hlTarget.dataset.hlId);
        return;
      }

      const link = e.target.closest("a[data-action]");
      if (!link) return;
      e.preventDefault();
      const action = link.dataset.action;
      const targetId = link.dataset.lessonId;
      if (action === "code") {
        if (targetId && targetId !== state.currentLessonId) {
          selectLesson(targetId);
        }
        switchMode("code");
      } else if (action === "lesson" && targetId) {
        selectLesson(targetId);
      }
    });

    window.addEventListener("scroll", onScrollUpdate, { passive: true });
  }

  // ==================== 划词高亮 & 写想法系统 ====================
  function bindHighlightEvents() {
    const toolbar = document.getElementById("selectionToolbar");
    const prose = document.getElementById("lessonReadmeView");

    const checkSelection = () => {
      if (state.currentMode !== "readme" || state.progress.selectionToolbarEnabled === false) {
        hideSelectionToolbar();
        return;
      }
      const sel = window.getSelection();
      if (!sel || sel.isCollapsed || sel.rangeCount === 0) {
        hideSelectionToolbar();
        return;
      }
      const range = sel.getRangeAt(0);
      if (!prose.contains(range.commonAncestorContainer)) {
        hideSelectionToolbar();
        return;
      }
      const quote = sel.toString().trim();
      if (!quote || quote.length < 2) {
        hideSelectionToolbar();
        return;
      }
      const offsets = computeRangeOffsetsInProse(prose, range);
      if (!offsets) {
        hideSelectionToolbar();
        return;
      }

      const rect = range.getBoundingClientRect();
      if (rect.width === 0 && rect.height === 0) {
        hideSelectionToolbar();
        return;
      }

      state.pendingSelection = {
        startOffset: offsets.start,
        endOffset: offsets.end,
        quote
      };

      const centerX = Math.max(150, Math.min(window.innerWidth - 150, rect.left + rect.width / 2));
      const topY = Math.max(60, rect.top - 10);
      toolbar.style.left = `${centerX}px`;
      toolbar.style.top = `${topY}px`;
      toolbar.style.display = "flex";
    };

    document.addEventListener("mouseup", (e) => {
      if (toolbar.contains(e.target)) return;
      setTimeout(checkSelection, 10);
    });
    document.addEventListener("keyup", () => setTimeout(checkSelection, 10));
    document.addEventListener("mousedown", (e) => {
      if (!toolbar.contains(e.target) && !prose.contains(e.target)) {
        hideSelectionToolbar();
      }
    });

    // 4 个颜色圆点高亮
    toolbar.querySelectorAll(".color-dot[data-hl-color]").forEach((btn) => {
      btn.onmousedown = (e) => e.preventDefault();
      btn.onclick = () => {
        if (!state.pendingSelection) return;
        addOrUpdateHighlight({
          ...state.pendingSelection,
          color: btn.dataset.hlColor,
          thought: ""
        });
        window.getSelection()?.removeAllRanges();
        hideSelectionToolbar();
      };
    });

    // 写想法
    const btnThought = document.getElementById("btnSelThought");
    btnThought.onmousedown = (e) => e.preventDefault();
    btnThought.onclick = () => {
      if (!state.pendingSelection) return;
      const pending = { ...state.pendingSelection };
      window.getSelection()?.removeAllRanges();
      hideSelectionToolbar();
      openNewThoughtEditor(pending);
    };

    // 复制选中文本
    const btnCopy = document.getElementById("btnSelCopy");
    btnCopy.onmousedown = (e) => e.preventDefault();
    btnCopy.onclick = () => {
      if (state.pendingSelection?.quote) {
        copyText(state.pendingSelection.quote);
      }
      window.getSelection()?.removeAllRanges();
      hideSelectionToolbar();
    };

    // 不再显示
    const btnDisable = document.getElementById("btnSelDisable");
    btnDisable.onmousedown = (e) => e.preventDefault();
    btnDisable.onclick = () => {
      state.progress.selectionToolbarEnabled = false;
      applySettings();
      saveProgress();
      hideSelectionToolbar();
    };

    // 想法浮窗事件
    const thoughtPop = document.getElementById("thoughtPopover");
    document.getElementById("btnCloseThought").onclick = () => {
      thoughtPop.style.display = "none";
    };
    thoughtPop.onclick = (e) => {
      if (e.target === thoughtPop) thoughtPop.style.display = "none";
    };
    thoughtPop.querySelectorAll(".color-dot[data-thought-color]").forEach((btn) => {
      btn.onclick = () => {
        state.thoughtDraftColor = btn.dataset.thoughtColor;
        syncThoughtColorDots();
      };
    });
    document.getElementById("btnSaveThought").onclick = () => {
      const thought = document.getElementById("thoughtInput").value.trim();
      const list = getLessonHighlights(state.currentLessonId);
      const existing = list.find((h) => h.id === state.editingHighlightId);
      if (existing) {
        existing.color = state.thoughtDraftColor;
        existing.thought = thought;
      } else if (state.pendingSelection) {
        list.push({
          id: `hl_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
          startOffset: state.pendingSelection.startOffset,
          endOffset: state.pendingSelection.endOffset,
          quote: state.pendingSelection.quote,
          color: state.thoughtDraftColor,
          thought
        });
        state.pendingSelection = null;
      }
      saveProgress();
      reRenderReadmeWithHighlights();
      thoughtPop.style.display = "none";
    };
    document.getElementById("btnDeleteHighlight").onclick = () => {
      if (state.editingHighlightId) {
        const list = getLessonHighlights(state.currentLessonId).filter(
          (h) => h.id !== state.editingHighlightId
        );
        state.progress.highlights[state.currentLessonId] = list;
        saveProgress();
        reRenderReadmeWithHighlights();
      }
      thoughtPop.style.display = "none";
    };
  }

  function hideSelectionToolbar() {
    document.getElementById("selectionToolbar").style.display = "none";
  }

  function getLessonHighlights(lessonId) {
    if (!state.progress.highlights[lessonId]) {
      state.progress.highlights[lessonId] = [];
    }
    return state.progress.highlights[lessonId];
  }

  function addOrUpdateHighlight(entry) {
    const list = getLessonHighlights(state.currentLessonId);
    list.push({
      id: `hl_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      startOffset: entry.startOffset,
      endOffset: entry.endOffset,
      quote: entry.quote,
      color: entry.color || "yellow",
      thought: entry.thought || ""
    });
    saveProgress();
    reRenderReadmeWithHighlights();
  }

  function openNewThoughtEditor(pending) {
    state.editingHighlightId = null;
    state.pendingSelection = pending;
    state.thoughtDraftColor = "yellow";
    document.getElementById("thoughtQuoteText").textContent = pending.quote;
    document.getElementById("thoughtInput").value = "";
    document.getElementById("btnDeleteHighlight").style.visibility = "hidden";
    syncThoughtColorDots();
    document.getElementById("thoughtPopover").style.display = "flex";
    document.getElementById("thoughtInput").focus();
  }

  function openThoughtEditorById(hlId) {
    const item = getLessonHighlights(state.currentLessonId).find((h) => h.id === hlId);
    if (!item) return;
    state.editingHighlightId = item.id;
    state.pendingSelection = null;
    state.thoughtDraftColor = item.color || "yellow";
    document.getElementById("thoughtQuoteText").textContent = item.quote;
    document.getElementById("thoughtInput").value = item.thought || "";
    document.getElementById("btnDeleteHighlight").style.visibility = "visible";
    syncThoughtColorDots();
    document.getElementById("thoughtPopover").style.display = "flex";
    document.getElementById("thoughtInput").focus();
  }

  function syncThoughtColorDots() {
    document.querySelectorAll("#thoughtPopover .color-dot[data-thought-color]").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.thoughtColor === state.thoughtDraftColor);
    });
  }

  function getProseTextNodes(root) {
    const nodes = [];
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (!node.nodeValue) return NodeFilter.FILTER_REJECT;
        if (node.parentElement?.closest(".thought-badge, svg, style")) {
          return NodeFilter.FILTER_REJECT;
        }
        return NodeFilter.FILTER_ACCEPT;
      }
    });
    let total = 0;
    while (walker.nextNode()) {
      const n = walker.currentNode;
      nodes.push({ node: n, start: total, end: total + n.nodeValue.length });
      total += n.nodeValue.length;
    }
    return { nodes, total };
  }

  function computeRangeOffsetsInProse(prose, range) {
    const { nodes } = getProseTextNodes(prose);
    let start = -1;
    let end = -1;

    for (const item of nodes) {
      if (item.node === range.startContainer) {
        start = item.start + range.startOffset;
      }
      if (item.node === range.endContainer) {
        end = item.start + range.endOffset;
      }
    }
    if (start >= 0 && end > start) return { start, end };

    // 若起止容器为元素节点，利用 Range 字符串对比定位
    const fullText = nodes.map((n) => n.node.nodeValue).join("");
    const quote = range.toString();
    if (!quote) return null;
    const idx = fullText.indexOf(quote);
    return idx >= 0 ? { start: idx, end: idx + quote.length } : null;
  }

  function reRenderReadmeWithHighlights() {
    const prose = document.getElementById("lessonReadmeView");
    const md = getActiveMarkdown();
    prose.innerHTML = renderMarkdown(md || "暂无笔记");
    applyHighlightsToProse(prose, state.currentLessonId);
    updateToc();
  }

  function applyHighlightsToProse(prose, lessonId) {
    const list = getLessonHighlights(lessonId);
    if (!list || list.length === 0) return;

    // 为有想法的高亮按出现顺序编号
    const sorted = [...list].sort((a, b) => a.startOffset - b.startOffset);
    let thoughtIdx = 0;
    const badgeNums = new Map();
    sorted.forEach((h) => {
      if (h.thought && h.thought.trim()) {
        thoughtIdx++;
        badgeNums.set(h.id, thoughtIdx);
      }
    });

    // 从后往前包裹，避免前段 DOM 切分偏移干扰后续区间
    const reversed = [...sorted].reverse();
    for (const hl of reversed) {
      const { nodes } = getProseTextNodes(prose);
      const fullText = nodes.map((n) => n.node.nodeValue).join("");
      let start = hl.startOffset;
      let end = hl.endOffset;

      if (fullText.slice(start, end) !== hl.quote) {
        const fallbackIdx = fullText.indexOf(hl.quote);
        if (fallbackIdx < 0) continue;
        start = fallbackIdx;
        end = fallbackIdx + hl.quote.length;
      }

      let lastMark = null;
      for (let i = nodes.length - 1; i >= 0; i--) {
        const item = nodes[i];
        if (item.end <= start || item.start >= end) continue;
        const localStart = Math.max(0, start - item.start);
        const localEnd = Math.min(item.node.nodeValue.length, end - item.start);
        if (localEnd <= localStart) continue;

        const textNode = item.node;
        const val = textNode.nodeValue;
        const before = val.slice(0, localStart);
        const middle = val.slice(localStart, localEnd);
        const after = val.slice(localEnd);

        const frag = document.createDocumentFragment();
        if (before) frag.appendChild(document.createTextNode(before));
        const mark = document.createElement("mark");
        mark.className = `hl-mark hl-${hl.color || "yellow"}${hl.thought ? " hl-has-thought" : ""}`;
        mark.dataset.hlId = hl.id;
        mark.textContent = middle;
        frag.appendChild(mark);
        if (!lastMark) lastMark = mark;
        if (after) frag.appendChild(document.createTextNode(after));

        textNode.parentNode.replaceChild(frag, textNode);
      }

      if (lastMark && badgeNums.has(hl.id)) {
        const badge = document.createElement("span");
        badge.className = "thought-badge";
        badge.dataset.hlId = hl.id;
        badge.title = "点击查看或编辑想法";
        badge.textContent = String(badgeNums.get(hl.id));
        lastMark.after(badge);
      }
    }
  }

  function renderNotesHighlightsList() {
    const wrap = document.getElementById("highlightsNoteSection");
    const list = getLessonHighlights(state.currentLessonId);
    if (!list || list.length === 0) {
      wrap.innerHTML = `<div class="muted" style="margin-bottom:10px">提示：在正文中划词选中任意文字，即可弹出悬浮工具条添加高亮或「写想法」。</div>`;
      return;
    }

    wrap.innerHTML =
      `<div class="pane-label">本课划词高亮与想法（${list.length} 条）</div>` +
      list
        .map(
          (h) => `
        <div class="hl-note-item">
          <div class="hl-note-quote">
            <span><span class="color-dot ${escapeHtml(h.color || "yellow")}" style="width:10px;height:10px;display:inline-block;vertical-align:middle;margin-right:6px"></span>“${escapeHtml(h.quote.slice(0, 72))}${h.quote.length > 72 ? "…" : ""}”</span>
            <span style="display:flex;gap:6px;flex-shrink:0">
              <button type="button" class="btn btn-sm btn-outline hl-jump-btn" data-hl-id="${h.id}">定位</button>
              <button type="button" class="btn btn-sm btn-outline hl-edit-btn" data-hl-id="${h.id}">编辑</button>
            </span>
          </div>
          ${h.thought ? `<div class="hl-note-body">💡 ${escapeHtml(h.thought)}</div>` : ""}
        </div>`
        )
        .join("");

    wrap.querySelectorAll(".hl-jump-btn").forEach((btn) => {
      btn.onclick = () => {
        document.getElementById("notesPopover").style.display = "none";
        if (state.currentMode !== "readme") switchMode("readme");
        const target = document.querySelector(`.hl-mark[data-hl-id="${btn.dataset.hlId}"]`);
        if (target) {
          target.scrollIntoView({ behavior: "smooth", block: "center" });
          target.classList.add("hl-flash");
          setTimeout(() => target.classList.remove("hl-flash"), 1400);
        }
      };
    });
    wrap.querySelectorAll(".hl-edit-btn").forEach((btn) => {
      btn.onclick = () => {
        document.getElementById("notesPopover").style.display = "none";
        openThoughtEditorById(btn.dataset.hlId);
      };
    });
  }

  // ==================== 模式切换与课程导航 ====================
  function switchMode(mode) {
    state.currentMode = mode;
    document.querySelectorAll("#modeNav .mode-pill").forEach((b) => {
      b.classList.toggle("active", b.dataset.mode === mode);
    });
    document.querySelectorAll(".mode-view").forEach((v) => {
      v.classList.toggle("active", v.id === `view-${mode}`);
    });
    hideSelectionToolbar();
    updateToc();
  }

  function setSandboxOpen(open) {
    state.sandboxOpen = open;
    const readPanel = document.getElementById("codeReadPanel");
    const sandboxPanel = document.getElementById("sandboxPanel");
    const btn = document.getElementById("btnToggleSandbox");
    readPanel.style.display = open ? "none" : "block";
    sandboxPanel.style.display = open ? "block" : "none";
    btn.textContent = open ? "📖 返回只读源码" : "✏️ 沙盒改写";
  }

  function selectLab(labName) {
    state.currentLab = labName;
    document.querySelectorAll("#labSelector .lab-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.lab === labName);
    });
    window.InteractiveLabs.render(labName, document.getElementById("labStage"));
    if (state.currentMode === "labs") updateToc();
  }

  function getLesson(id) {
    return state.lessons.find((l) => l.id === id);
  }

  function getActiveMarkdown() {
    if (state.currentLessonId === "00") return state.introMarkdown;
    return getLesson(state.currentLessonId)?.readme || "";
  }

  function stepLesson(delta) {
    const seq = state.introMarkdown ? ["00", ...state.lessons.map((l) => l.id)] : state.lessons.map((l) => l.id);
    const idx = seq.indexOf(state.currentLessonId);
    if (idx < 0) return;
    const nextId = seq[idx + delta];
    if (nextId) selectLesson(nextId);
  }

  function updateStatsBar() {
    const doneCount = Object.values(state.progress.doneLessons).filter(Boolean).length;
    const totalLessons = state.lessons.length || 18;
    const pct = Math.round((doneCount / totalLessons) * 100);

    document.getElementById("lessonProgressText").textContent = String(doneCount);
    const totalEl = document.getElementById("lessonTotalCount");
    if (totalEl) totalEl.textContent = String(totalLessons);
    document.getElementById("lessonProgressPct").textContent = `${pct}%`;
    document.getElementById("lessonProgressBar").style.width = `${pct}%`;

    let quizCorrect = 0;
    let totalQuizzes = 0;
    Object.keys(window.LESSON_QUIZZES || {}).forEach((lid) => {
      const qs = window.LESSON_QUIZZES[lid] || [];
      totalQuizzes += qs.length;
      qs.forEach((q, idx) => {
        if (state.progress.quizAnswers[`${lid}_${idx}`] === q.answer) quizCorrect++;
      });
    });
    document.getElementById("quizScoreText").textContent = `${quizCorrect}/${totalQuizzes || 36}`;

    const exCount = Object.values(state.progress.passedExercises).filter(Boolean).length;
    document.getElementById("exercisePassText").textContent = `${exCount}/${totalLessons}`;
  }

  function countReadingStats(md) {
    const plain = String(md || "")
      .replace(/```[\s\S]*?```/g, " ")
      .replace(/!\[[^\]]*\]\([^)]+\)/g, " ")
      .replace(/[#>*`|_\-\[\]()]/g, " ");
    const cjk = (plain.match(/[\u4e00-\u9fff]/g) || []).length;
    const asciiWords = (plain.replace(/[\u4e00-\u9fff]/g, " ").match(/[A-Za-z0-9_]+/g) || []).length;
    const total = cjk + asciiWords;
    const mins = Math.max(1, Math.ceil(total / 320));
    return { total, mins };
  }

  // ---------------- 左侧目录渲染 ----------------
  function renderSidebar() {
    const query = (document.getElementById("lessonSearch").value || "").trim().toLowerCase();
    const listEl = document.getElementById("lessonList");
    let lastStage = "";
    let html = "";

    if (state.introMarkdown) {
      const introTitle = "00. 课程介绍与五语言学习路线";
      if (!query || introTitle.toLowerCase().includes(query) || "导学".includes(query)) {
        html += `<div class="stage-group-label">开始学习</div>`;
        html += `
          <div class="lesson-item ${state.currentLessonId === "00" ? "active" : ""}" data-id="00">
            <span class="lesson-check done" style="font-size:9px" title="导学章节">Go</span>
            <span class="lesson-item-title">${introTitle}</span>
          </div>`;
      }
    }

    state.lessons.forEach((l) => {
      if (query && !l.title.toLowerCase().includes(query) && !l.stage.toLowerCase().includes(query) && !l.id.includes(query)) {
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

  // ---------------- 选择课程：全局五视图联动 ----------------
  function selectLesson(id, options = { scrollTop: true, updateUrl: true }) {
    hideSelectionToolbar();
    state.currentLessonId = id;
    state.currentFileKey = "main.go";

    if (options.updateUrl !== false) {
      const nextUrl = `${window.location.pathname}?lesson=${encodeURIComponent(id)}`;
      window.history.replaceState(null, "", nextUrl);
    }

    const isIntro = id === "00";
    const lesson = isIntro ? null : getLesson(id);
    if (!isIntro && !lesson) return;

    // 导学页仅保留精讲笔记 / 实验室 / 五语言对照三个合适视图
    const codePill = document.querySelector('#modeNav .mode-pill[data-mode="code"]');
    const quizPill = document.querySelector('#modeNav .mode-pill[data-mode="quiz"]');
    if (codePill) codePill.style.display = isIntro ? "none" : "inline-flex";
    if (quizPill) quizPill.style.display = isIntro ? "none" : "inline-flex";
    if (isIntro && (state.currentMode === "code" || state.currentMode === "quiz")) {
      switchMode("readme");
    }

    // 头部信息、面包屑、字数阅读时长
    const md = getActiveMarkdown();
    const stats = countReadingStats(md);
    document.getElementById("lessonMetaInfo").textContent = `${stats.total} 字 · 预计阅读 ${stats.mins} 分钟`;

    if (isIntro) {
      document.getElementById("currentStageTag").textContent = "课程导学";
      document.getElementById("crumbLessonNum").textContent = "课程介绍";
      document.getElementById("currentLessonTitle").textContent = "课程介绍与五语言学习路线";
      document.getElementById("btnToggleDone").style.display = "none";
    } else {
      document.getElementById("currentStageTag").textContent = lesson.stage;
      document.getElementById("crumbLessonNum").textContent = `第 ${lesson.id} 课`;
      document.getElementById("currentLessonTitle").textContent = lesson.title;
      document.getElementById("btnToggleDone").style.display = "inline-block";

      document.getElementById("btnRunTest").style.display = lesson.hasTest ? "inline-flex" : "none";
      document.getElementById("sandboxEditor").value = lesson.mainCode;
      setSandboxOpen(false);
      renderFilePills(lesson);
      renderCodeViewer(lesson.mainCode);
      renderQuizAndExercise(lesson);
      if (state.isStaticMode) {
        const metaEl = document.getElementById("terminalMeta");
        const outEl = document.getElementById("lessonTerminal");
        metaEl.className = "terminal-meta";
        metaEl.textContent = "GitHub Pages 静态预览模式";
        outEl.textContent = `当前为静态部署站点，浏览器端无 Go 编译器。\n点击上方按钮可一键复制本地执行命令：\n  $ go run ./${lesson.lessonDir}\n\n若要在浏览器里直接一键编译运行与自动判题，请在本地克隆仓库后执行：\n  $ go run ./studio`;
      }
    }

    reRenderReadmeWithHighlights();

    if (LESSON_TO_LAB[id]) {
      selectLab(LESSON_TO_LAB[id]);
    }
    if (LESSON_TO_TOPIC[id]) {
      state.currentTopicId = LESSON_TO_TOPIC[id];
      renderCompareView();
    }

    // 底部上一课 / 下一课按钮
    const seq = state.introMarkdown
      ? [{ id: "00", title: "00. 课程介绍与五语言学习路线" }, ...state.lessons]
      : state.lessons;
    const idx = seq.findIndex((item) => item.id === id);
    const prevBtn = document.getElementById("btnPrevLesson");
    const nextBtn = document.getElementById("btnNextLesson");
    const prevItem = idx > 0 ? seq[idx - 1] : null;
    const nextItem = idx >= 0 && idx < seq.length - 1 ? seq[idx + 1] : null;

    prevBtn.disabled = !prevItem;
    document.getElementById("prevLessonTitle").textContent = prevItem ? prevItem.title : "已是开篇";
    nextBtn.disabled = !nextItem;
    document.getElementById("nextLessonTitle").textContent = nextItem ? nextItem.title : "已是最后一课";

    updateDoneBtn();
    renderSidebar();
    updateToc();

    if (options.scrollTop) {
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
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
        setSandboxOpen(false);
        renderCodeViewer(code);
        renderFilePills(lesson);
      };
    });
  }

  function updateDoneBtn() {
    const btn = document.getElementById("btnToggleDone");
    const done = !!state.progress.doneLessons[state.currentLessonId];
    btn.textContent = done ? "✓ 已完成（点击取消）" : "✓ 标记本课已完成";
    btn.classList.toggle("done", done);
  }

  function toggleCurrentLessonDone() {
    if (state.currentLessonId === "00") return;
    state.progress.doneLessons[state.currentLessonId] = !state.progress.doneLessons[state.currentLessonId];
    saveProgress();
    updateDoneBtn();
    renderSidebar();
  }

  // ---------------- 实时运行 & 沙盒 ----------------
  async function runCurrentLesson(mode) {
    const metaEl = document.getElementById("terminalMeta");
    const outEl = document.getElementById("lessonTerminal");

    if (state.isStaticMode) {
      const lesson = getLesson(state.currentLessonId);
      if (!lesson) return;
      let cmd = `go run ./${lesson.lessonDir}`;
      if (mode === "race") cmd = `go run -race ./${lesson.lessonDir}`;
      else if (mode === "test") cmd = `go test -v ./${lesson.lessonDir}`;
      copyText(cmd);
      metaEl.className = "terminal-meta ok";
      metaEl.textContent = `已复制本地执行命令（GitHub Pages 静态预览模式）`;
      outEl.textContent =
        `✅ 已复制到剪贴板，请在本地项目根目录终端运行：\n` +
        `$ ${cmd}\n\n` +
        `💡 若想在浏览器里直接点击编译并查看输出，请在本地执行：\n` +
        `$ go run ./studio`;
      return;
    }

    metaEl.className = "terminal-meta";
    metaEl.textContent = "正在编译并运行...";
    outEl.textContent = "$ 执行中，请稍候...";

    try {
      const res = await fetch("./api/run", {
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

    if (state.isStaticMode) {
      copyText(code);
      metaEl.className = "terminal-meta ok";
      metaEl.textContent = "已复制沙盒代码（静态站点无后端编译环境）";
      outEl.textContent =
        `✅ 已复制你修改后的 Go 代码到剪贴板！\n\n` +
        `运行方式二选一：\n` +
        `1. 本地启动完整工作台直接运行：go run ./studio\n` +
        `2. 粘贴到 Go 官方在线运行器：https://go.dev/play/`;
      return;
    }

    metaEl.className = "terminal-meta";
    metaEl.textContent = "正在沙盒中运行...";
    outEl.textContent = "$ go run (sandbox)...";

    try {
      const res = await fetch("./api/run", {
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

  // ---------------- 五语言对照台 ----------------
  function renderCompareView() {
    const pillsEl = document.getElementById("compareTopicPills");
    const topics = window.COMPARE_TOPICS || [];
    pillsEl.innerHTML = topics
      .map(
        (t) =>
          `<button class="topic-pill ${t.id === state.currentTopicId ? "active" : ""}" data-tid="${t.id}">${escapeHtml(t.title)}</button>`
      )
      .join("");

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

    const topic = topics.find((t) => t.id === state.currentTopicId) || topics[0];
    if (!topic) return;

    const cardsHtml = selectedLangs
      .map(
        (lang) => `
      <div class="lang-card ${lang === "go" ? "is-go" : ""}">
        <div class="lang-card-head">
          <span>${langLabels[lang]}</span>
          ${lang === "go" ? '<span style="color:var(--go-cyan)">基准</span>' : ""}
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

  // ---------------- 随堂小测 & 自动判题练习 ----------------
  function renderQuizAndExercise(lesson) {
    if (!lesson) return;
    document.getElementById("quizLessonHeading").textContent = `${lesson.title} · 随堂易错坑小测`;
    const qs = (window.LESSON_QUIZZES && window.LESSON_QUIZZES[lesson.id]) || [];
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
    qContainer.innerHTML = quizHtml || '<div class="muted">本课暂无小测题目</div>';
    qContainer.querySelectorAll(".quiz-opt").forEach((btn) => {
      btn.onclick = () => {
        const key = `${lesson.id}_${btn.dataset.q}`;
        state.progress.quizAnswers[key] = Number(btn.dataset.o);
        saveProgress();
        renderQuizAndExercise(lesson);
      };
    });

    document.getElementById("exerciseHeading").textContent = `第 ${lesson.id} 课 · 编程练习与自动判题`;
    document.getElementById("exerciseFileLabel").textContent = `${lesson.exerciseDir}/exercise.go`;
    const draftCode = state.isStaticMode ? state.progress.exerciseDrafts[lesson.id] : undefined;
    document.getElementById("exerciseEditor").value = draftCode !== undefined ? draftCode : lesson.exerciseCode || "";
    renderCodeViewer(lesson.exerciseTest || "", document.getElementById("exerciseTestView"));
    if (state.isStaticMode) {
      document.getElementById("exerciseTerminal").textContent =
        "GitHub Pages 静态预览模式：编辑器改动会自动暂存在浏览器 localStorage。\n点击「💾 暂存草稿 & 复制判题命令」可复制本地判题命令：\n  $ go test -v -race ./" +
        lesson.exerciseDir;
    } else {
      document.getElementById("exerciseTerminal").textContent = state.progress.passedExercises[lesson.id]
        ? "✅ 本课练习已通过 go test -v -race（可继续修改并重新验证）"
        : "点击「💾 保存并运行 go test 判题」开始自动验证...";
    }
  }

  async function gradeExercise() {
    const lesson = getLesson(state.currentLessonId);
    if (!lesson) return;
    const code = document.getElementById("exerciseEditor").value;
    lesson.exerciseCode = code;

    const term = document.getElementById("exerciseTerminal");
    if (state.isStaticMode) {
      state.progress.exerciseDrafts[lesson.id] = code;
      saveProgress();
      const cmd = `go test -v -race ./${lesson.exerciseDir}`;
      copyText(cmd);
      term.textContent =
        `✅ 草稿已自动保存至浏览器本地存储（刷新不丢失）。\n` +
        `✅ 已复制本地判题命令到剪贴板：\n` +
        `$ ${cmd}\n\n` +
        `💡 若想在网页端直接自动保存文件并执行判题，请在本地运行：\n` +
        `$ go run ./studio`;
      return;
    }

    term.textContent = "$ 正在保存并运行 go test -v -race ...";

    try {
      const res = await fetch("./api/exercise/save", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ lessonId: lesson.id, code })
      });
      const data = await res.json();
      term.textContent = `$ ${data.command} (${data.durationMs}ms)\n\n${data.output}`;
      if (data.success) {
        state.progress.passedExercises[lesson.id] = true;
        saveProgress();
      }
    } catch (err) {
      term.textContent = "判题请求失败: " + err;
    }
  }

  async function resetExercise() {
    const lesson = getLesson(state.currentLessonId);
    if (!lesson) return;
    if (state.isStaticMode) {
      delete state.progress.exerciseDrafts[lesson.id];
      saveProgress();
      const orig = state.initialExerciseCodes[lesson.id] ?? lesson.exerciseCode ?? "";
      lesson.exerciseCode = orig;
      document.getElementById("exerciseEditor").value = orig;
      document.getElementById("exerciseTerminal").textContent = "已清空本地暂存草稿，并恢复为初始练习模板。";
      return;
    }

    try {
      const res = await fetch("./api/exercise/reset", {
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
    } catch (err) {
      document.getElementById("exerciseTerminal").textContent = "重置失败: " + err;
    }
  }

  // ---------------- 右侧本节目录 (Outline TOC) & 顶部阅读进度条 ----------------
  function updateToc() {
    const tocList = document.getElementById("tocList");
    const rightToc = document.getElementById("rightToc");
    const activeView = document.querySelector(".mode-view.active");
    if (!tocList || !activeView) return;

    const headings = Array.from(activeView.querySelectorAll("h2, h3"));
    if (headings.length === 0) {
      rightToc.style.visibility = "hidden";
      tocList.innerHTML = "";
      return;
    }

    rightToc.style.visibility = "visible";
    tocList.innerHTML = headings
      .map((h, idx) => {
        if (!h.id) h.id = `toc-sec-${idx}`;
        const isSub = h.tagName === "H3";
        return `<a class="toc-link ${isSub ? "sub" : ""} ${idx === 0 ? "active" : ""}" data-target="${h.id}" href="#${h.id}">${escapeHtml(h.textContent.trim())}</a>`;
      })
      .join("");

    tocList.querySelectorAll(".toc-link").forEach((a) => {
      a.onclick = (e) => {
        e.preventDefault();
        const target = document.getElementById(a.dataset.target);
        if (target) {
          target.scrollIntoView({ behavior: "smooth", block: "start" });
          tocList.querySelectorAll(".toc-link").forEach((l) => l.classList.remove("active"));
          a.classList.add("active");
        }
      };
    });
    onScrollUpdate();
  }

  function onScrollUpdate() {
    // 1. 顶部阅读滚动进度条
    const doc = document.documentElement;
    const maxScroll = Math.max(1, doc.scrollHeight - window.innerHeight);
    const pct = Math.min(100, Math.max(0, (window.scrollY / maxScroll) * 100));
    const bar = document.getElementById("topScrollProgress");
    if (bar) bar.style.width = `${pct}%`;

    // 2. 右侧目录高亮跟踪
    const links = Array.from(document.querySelectorAll("#tocList .toc-link"));
    if (links.length === 0) return;

    let currentId = links[0].dataset.target;
    for (const link of links) {
      const el = document.getElementById(link.dataset.target);
      if (!el) continue;
      if (el.getBoundingClientRect().top <= 140) {
        currentId = link.dataset.target;
      }
    }
    links.forEach((l) => {
      l.classList.toggle("active", l.dataset.target === currentId);
    });
  }

  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).catch(() => {});
      return;
    }
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand("copy");
    } catch (_) {}
    document.body.removeChild(ta);
  }

  // ---------------- 轻量语法高亮 & Markdown / Mermaid 渲染 ----------------
  function renderCodeViewer(code, targetEl) {
    const el = targetEl || document.getElementById("lessonCodeView");
    el.innerHTML = highlightGoLike(code);
  }

  function highlightGoLike(code) {
    const escaped = escapeHtml(code);
    const lines = escaped.split("\n").map((line) => {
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
    const out = [];
    let inCode = false;
    let codeLang = "";
    let codeBuf = [];
    let inTable = false;
    let tableRows = [];
    let listType = "";
    let secCounter = 0;

    const flushList = () => {
      if (!listType) return;
      out.push(`</${listType}>`);
      listType = "";
    };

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
        flushList();
        flushTable();
        if (!inCode) {
          inCode = true;
          codeLang = rawLine.slice(3).trim().toLowerCase();
          codeBuf = [];
        } else {
          const rawCode = codeBuf.join("\n");
          if (codeLang === "mermaid" && typeof window.renderMermaidSvg === "function") {
            const svg = window.renderMermaidSvg(rawCode);
            if (svg) {
              out.push(`<div class="mermaid-wrap">${svg}</div>`);
              inCode = false;
              codeLang = "";
              continue;
            }
          }
          const isCodeHighlight = ["go", "java", "kotlin", "python", "js", "javascript"].includes(codeLang);
          const bodyHtml = isCodeHighlight ? highlightGoLike(rawCode) : escapeHtml(rawCode);
          out.push(`<pre><code>${bodyHtml}</code></pre>`);
          inCode = false;
          codeLang = "";
        }
        continue;
      }
      if (inCode) {
        codeBuf.push(rawLine);
        continue;
      }
      if (rawLine.trim().startsWith("|") && rawLine.trim().endsWith("|")) {
        flushList();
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
        flushList();
        out.push("<hr/>");
      } else if (rawLine.startsWith("### ")) {
        flushList();
        out.push(`<h3 id="sec-${secCounter++}">${inlineMd(rawLine.slice(4))}</h3>`);
      } else if (rawLine.startsWith("## ")) {
        flushList();
        out.push(`<h2 id="sec-${secCounter++}">${inlineMd(rawLine.slice(3))}</h2>`);
      } else if (rawLine.startsWith("# ")) {
        flushList();
        out.push(`<h1>${inlineMd(rawLine.slice(2))}</h1>`);
      } else if (rawLine.startsWith("> ")) {
        flushList();
        out.push(`<blockquote>${inlineMd(rawLine.slice(2))}</blockquote>`);
      } else if (/^\s*[-*]\s+/.test(rawLine)) {
        if (listType !== "ul") {
          flushList();
          listType = "ul";
          out.push("<ul>");
        }
        out.push(`<li>${inlineMd(rawLine.replace(/^\s*[-*]\s+/, ""))}</li>`);
      } else if (/^\s*\d+\.\s+/.test(rawLine)) {
        if (listType !== "ol") {
          flushList();
          listType = "ol";
          out.push("<ol>");
        }
        out.push(`<li>${inlineMd(rawLine.replace(/^\s*\d+\.\s+/, ""))}</li>`);
      } else if (rawLine.trim() === "") {
        flushList();
      } else {
        flushList();
        out.push(`<p>${inlineMd(rawLine)}</p>`);
      }
    }
    flushList();
    flushTable();
    return out.join("\n");
  }

  function inlineMd(str) {
    const codeSpans = [];
    let html = escapeHtml(str).replace(/`([^`]+)`/g, (_, code) => {
      const token = `\u0000CODE${codeSpans.length}\u0000`;
      codeSpans.push(`<code>${code}</code>`);
      return token;
    });

    html = html
      .replace(/!\[([^\]]*)\]\(([^)]+)\)/g, (_, alt, src) => {
        const cleanSrc = src.replace(/^(\.\.\/)+assets\//, "./assets/").replace(/^assets\//, "./assets/");
        return `<div class="sketch-frame"><img src="${cleanSrc}" alt="${alt}" loading="lazy" /></div>`;
      })
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
      .replace(/\[([^\]]+)\]\(([^)]+)\)/g, (_, label, href) => {
        if (href === "./main.go") {
          return `<a href="#code" data-action="code" style="color:var(--go-cyan);text-decoration:underline">${label}</a>`;
        }
        let m = href.match(/^(?:\.\.\/|\.\/lessons\/)(\d{2})_[^/]+\/README\.md$/);
        if (m) {
          return `<a href="#lesson-${m[1]}" data-action="lesson" data-lesson-id="${m[1]}" style="color:var(--go-cyan);text-decoration:underline">${label}</a>`;
        }
        m = href.match(/^\.\/lessons\/(\d{2})_[^/]+\/main\.go$/);
        if (m) {
          return `<a href="#code-${m[1]}" data-action="code" data-lesson-id="${m[1]}" style="color:var(--go-cyan);text-decoration:underline">${label}</a>`;
        }
        return `<span style="color:var(--go-cyan)">${label}</span>`;
      });

    return html.replace(/\u0000CODE(\d+)\u0000/g, (_, index) => codeSpans[Number(index)]);
  }

  init();
})();
