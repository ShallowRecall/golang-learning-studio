// 5 个可交互“数形结合”HTML 动态实验室

window.InteractiveLabs = (function () {
  // ---------------- Lab 1: Slice 内存与共享污染沙盒 ----------------
  let sliceState = null;
  function resetSliceState() {
    sliceState = {
      backing: [1, 2, 3, 4, 5],
      baseStart: 0,
      baseLen: 5,
      baseCap: 5,
      subActive: false,
      subIsolated: false,
      subStart: 1,
      subLen: 2,
      subCap: 4,
      subOwnBacking: null, // 一旦 sub 扩容脱离原数组，则存放新数组
      pollutedIndex: -1,
      message: "当前为初始状态 base := []int{1, 2, 3, 4, 5}，请点击上方操作观察 Len / Cap 与底层数组变化。",
      tone: "info"
    };
  }
  resetSliceState();

  function renderSliceLab(container) {
    const s = sliceState;
    const baseEnd = s.baseStart + s.baseLen;
    const subEnd = s.subStart + s.subLen;

    let cellsHtml = s.backing
      .map((val, idx) => {
        const inBase = idx >= s.baseStart && idx < baseEnd;
        const inSub = s.subActive && !s.subOwnBacking && idx >= s.subStart && idx < subEnd;
        const isPolluted = idx === s.pollutedIndex;
        let cls = "mem-cell";
        if (inBase) cls += " in-base";
        if (inSub) cls += " in-sub";
        if (isPolluted) cls += " polluted";
        if (!inBase && !inSub) cls += " empty";
        return `
          <div class="${cls}">
            <div class="mem-idx">[${idx}]</div>
            <div class="mem-val">${val}</div>
            <div class="mem-badges">
              ${inBase ? '<span class="tag-b">base</span>' : ""}
              ${inSub ? '<span class="tag-s">sub</span>' : ""}
            </div>
          </div>`;
      })
      .join("");

    let ownSubHtml = "";
    if (s.subOwnBacking) {
      ownSubHtml = `
        <div style="margin-top:12px">
          <div class="pane-label">sub 扩容后分配的新底层数组（append 已不影响 base）：</div>
          <div class="mem-array">
            ${s.subOwnBacking
              .map(
                (v, i) => `
              <div class="mem-cell ${i < s.subLen ? "in-sub" : "empty"}">
                <div class="mem-idx">[${i}]</div>
                <div class="mem-val">${i < s.subLen ? v : "_"}</div>
                <div class="mem-badges">${i < s.subLen ? '<span class="tag-s">sub</span>' : ""}</div>
              </div>`
              )
              .join("")}
          </div>
        </div>`;
    }

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 1：切片（Slice）底层数组与“共享污染”动态推演</h2>
        <p class="muted">直观对比 <code>sub := base[1:3]</code>（未锁容量导致串改）与 <code>sub := base[1:3:3]</code>（三下标限制 append 容量）。</p>

        <div class="lab-controls">
          <button class="btn btn-info" id="slSubUnsafe">1. 普通切分 sub := base[1:3]</button>
          <button class="btn btn-primary" id="slSubSafe">2. 安全切分 sub := base[1:3:3]</button>
          <button class="btn btn-warn" id="slAppendSub" ${!s.subActive ? "disabled" : ""}>3. sub = append(sub, 999)</button>
          <button class="btn btn-outline" id="slAppendBase">4. base = append(base, 6)</button>
          <button class="btn btn-outline" id="slReset">↺ 重置</button>
        </div>

        <div class="pane-label">原底层数组内存槽位（Backing Array）：</div>
        <div class="mem-array">${cellsHtml}</div>
        ${ownSubHtml}

        <div class="header-boxes">
          <div class="header-box">
            <strong>base 切片头 (64 位通常 24B)：</strong><br/>
            Ptr: &amp;backing[0] | Len: <strong>${s.baseLen}</strong> | Cap: <strong>${s.baseCap}</strong>
          </div>
          <div class="header-box">
            <strong>sub 切片头 (64 位通常 24B)：</strong><br/>
            ${
              s.subActive
                ? `Ptr: ${s.subOwnBacking ? "&amp;newArray[0]" : "&amp;backing[" + s.subStart + "]"} | Len: <strong>${s.subLen}</strong> | Cap: <strong>${s.subCap}</strong>`
                : "尚未切分（点击按钮 1 或 2 创建 sub）"
            }
          </div>
        </div>

        <div class="lab-explain ${s.tone === "danger" ? "danger" : s.tone === "success" ? "success" : ""}">
          ${s.message}
        </div>
      </div>
    `;

    container.querySelector("#slSubUnsafe").onclick = () => {
      resetSliceState();
      sliceState.subActive = true;
      sliceState.subIsolated = false;
      sliceState.subLen = 2;
      sliceState.subCap = 4;
      sliceState.message =
        "⚠️ 已执行 <code>sub := base[1:3]</code>：注意看 <b>sub 的 Cap=4</b>（从索引 1 一直延续到数组末尾）！此时再点击「3. sub = append(sub, 999)」观察后果。";
      sliceState.tone = "info";
      renderSliceLab(container);
    };

    container.querySelector("#slSubSafe").onclick = () => {
      resetSliceState();
      sliceState.subActive = true;
      sliceState.subIsolated = true;
      sliceState.subLen = 2;
      sliceState.subCap = 2;
      sliceState.message =
        "✅ 已执行三下标全切片 <code>sub := base[1:3:3]</code>：把 <b>sub 的 Cap 限制为 3 - 1 = 2</b>（Len == Cap）。注意已有元素仍与 base 共享；点击「3. sub = append(sub, 999)」后才会分配新数组。";
      sliceState.tone = "success";
      renderSliceLab(container);
    };

    container.querySelector("#slAppendSub").onclick = () => {
      const st = sliceState;
      if (st.subOwnBacking) {
        if (st.subLen >= st.subCap) {
          const newCap = st.subCap * 2;
          const next = [...st.subOwnBacking, ...Array(newCap - st.subCap).fill("_")];
          st.subOwnBacking = next;
          st.subCap = newCap;
        }
        st.subOwnBacking[st.subLen] = 999;
        st.subLen++;
        st.message = `sub 在自己的独立新数组中继续追加（Len=${st.subLen}, Cap=${st.subCap}），base 完全不受影响。`;
        st.tone = "success";
      } else if (st.subLen < st.subCap) {
        const writeIdx = st.subStart + st.subLen;
        st.backing[writeIdx] = 999;
        st.subLen++;
        st.pollutedIndex = writeIdx;
        st.message =
          `🚨 <b>发生底层数组串改污染！</b>因为 sub 的 Len(${st.subLen - 1}) &lt; Cap(${st.subCap})，append 没有触发扩容，直接把 <code>backing[${writeIdx}]</code> 覆写成了 999，导致 base 也被意外篡改！`;
        st.tone = "danger";
      } else {
        // 触发扩容，拷贝到新数组
        const newArr = st.backing.slice(st.subStart, st.subStart + st.subLen);
        const newCap = st.subCap * 2;
        while (newArr.length < newCap) newArr.push("_");
        newArr[st.subLen] = 999;
        st.subOwnBacking = newArr;
        st.subLen++;
        st.subCap = newCap;
        st.pollutedIndex = -1;
        st.message =
          `🛡️ <b>append 扩容成功！</b>因为 Len == Cap，append 分配了新底层数组（Cap 翻倍为 ${newCap}）并拷贝旧元素。原有元素此前仍与 base 共享，扩容后这个新数组才独立。原 base 保持 <code>[1 2 3 4 5]</code>。`;
        st.tone = "success";
      }
      renderSliceLab(container);
    };

    container.querySelector("#slAppendBase").onclick = () => {
      const st = sliceState;
      if (st.baseLen >= st.baseCap) {
        const newCap = st.baseCap * 2;
        while (st.backing.length < newCap) st.backing.push("_");
        st.baseCap = newCap;
      }
      st.backing[st.baseLen] = st.baseLen + 1;
      st.baseLen++;
      st.message = `base 触发 append：当前 Len=${st.baseLen}, Cap=${st.baseCap}（容量满时约 2 倍扩容，空白格子为预留容量）。`;
      st.tone = "info";
      renderSliceLab(container);
    };

    container.querySelector("#slReset").onclick = () => {
      resetSliceState();
      renderSliceLab(container);
    };
  }

  // ---------------- Lab 2: UTF-8 byte vs rune 拆解器 ----------------
  let utf8Sample = "Go语言🚀";
  function renderUtf8Lab(container) {
    const encoder = new TextEncoder();
    const chars = Array.from(utf8Sample);
    let totalBytes = 0;
    const groups = chars.map((ch) => {
      const bytes = Array.from(encoder.encode(ch));
      const startOffset = totalBytes;
      totalBytes += bytes.length;
      const cp = ch.codePointAt(0).toString(16).toUpperCase().padStart(4, "0");
      return { ch, bytes, startOffset, cp };
    });

    const gridHtml = groups
      .map(
        (g) => `
      <div class="rune-group">
        <div class="rune-char">${escapeHtml(g.ch)}</div>
        <div class="rune-meta">rune: U+${g.cp} | 偏移 idx=${g.startOffset}</div>
        <div class="byte-row">
          ${g.bytes
            .map(
              (b, bi) => `
            <div class="byte-box" title="byte[${g.startOffset + bi}]">
              <div>0x${b.toString(16).padStart(2, "0")}</div>
              <div style="font-size:9px;color:var(--muted-foreground)">[${g.startOffset + bi}]</div>
            </div>`
            )
            .join("")}
        </div>
      </div>`
      )
      .join("");

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 2：UTF-8 字符串底层 <code>byte</code> vs <code>rune</code> 实时拆解器</h2>
        <p class="muted">输入任意中文、英文或 Emoji，立刻看到为什么 <code>len(s)</code> 不等于字符数。</p>

        <div class="lab-controls">
          <input type="text" id="utf8Input" class="search-input" style="max-width:340px" value="${escapeHtml(utf8Sample)}" />
          <button class="btn btn-sm btn-outline utf8-preset" data-v="Go语言">Go语言</button>
          <button class="btn btn-sm btn-outline utf8-preset" data-v="Go语言🚀">Go语言🚀</button>
          <button class="btn btn-sm btn-outline utf8-preset" data-v="你好, World!">你好, World!</button>
        </div>

        <div class="header-boxes">
          <div class="header-box"><code>len(s)</code>（UTF-8 字节数 / <code>byte</code> 格子数）: <strong style="color:var(--go-cyan);font-size:16px">${totalBytes}</strong></div>
          <div class="header-box"><code>utf8.RuneCountInString(s)</code>（Unicode 字符数 / <code>rune</code> 卡片数）: <strong style="color:var(--green);font-size:16px">${chars.length}</strong></div>
        </div>

        <div class="utf8-grid">${gridHtml || '<span class="muted">请输入文本...</span>'}</div>

        <div class="lab-explain">
          💡 <b>关键结论</b>：英文占 1 字节，常见中文占 3 字节，Emoji 占 4 字节。使用 <code>for idx, r := range s</code> 遍历时，<code>idx</code> 会按每块第一个字节的偏移跳跃（${groups.map((g) => g.startOffset).join(", ")}），每次完整解码出一个 <code>rune</code>！
        </div>
      </div>
    `;

    const input = container.querySelector("#utf8Input");
    input.oninput = (e) => {
      utf8Sample = e.target.value;
      renderUtf8Lab(container);
      const nextInput = container.querySelector("#utf8Input");
      nextInput.focus();
      nextInput.setSelectionRange(utf8Sample.length, utf8Sample.length);
    };
    container.querySelectorAll(".utf8-preset").forEach((b) => {
      b.onclick = () => {
        utf8Sample = b.dataset.v;
        renderUtf8Lab(container);
      };
    });
  }

  // ---------------- Lab 3: defer LIFO 栈帧步进器 ----------------
  const deferScenarios = {
    eval: {
      name: "参数注册时求值 vs 闭包",
      lines: [
        "func demo() {",
        "    x := 1",
        "    defer fmt.Println(\"直接传参:\", x)",
        "    defer func() { fmt.Println(\"闭包读取:\", x) }()",
        "    x = 99",
        "    // 函数主体结束，开始弹栈执行 defer (LIFO)",
        "}"
      ],
      steps: [
        { line: 1, vars: "x = 1", stack: [], out: [], note: "初始化局部变量 x = 1。" },
        { line: 2, vars: "x = 1", stack: ["fmt.Println(\"直接传参:\", 1)  ← x=1 已拷贝锁死!"], out: [], note: "⚠️ 注册第 1 个 defer：参数 x 在注册瞬间即求值并拷贝为 1 压入栈底！" },
        { line: 3, vars: "x = 1", stack: ["func(){ Println(\"闭包读取:\", &x) }()", "fmt.Println(\"直接传参:\", 1)"], out: [], note: "注册第 2 个 defer：闭包捕获的是变量 x 的引用地址。" },
        { line: 4, vars: "x = 99", stack: ["func(){ Println(\"闭包读取:\", &x) }()", "fmt.Println(\"直接传参:\", 1)"], out: [], note: "x 被修改为 99。" },
        { line: 5, vars: "x = 99", stack: ["fmt.Println(\"直接传参:\", 1)"], out: ["闭包读取: 99"], note: "函数返回前按后进先出(LIFO)弹出栈顶：闭包读取到最新的 x = 99。" },
        { line: 6, vars: "x = 99", stack: [], out: ["闭包读取: 99", "直接传参: 1"], note: "继续弹出栈底第 1 个 defer：打印注册时早已锁死的 1！" }
      ]
    },
    named: {
      name: "匿名返回值 vs 命名返回值",
      lines: [
        "func namedReturn() (res int) {",
        "    res = 10",
        "    defer func() {",
        "        res++ // 直接修改命名返回值槽位!",
        "    }()",
        "    return res // 先保留槽位, 再跑 defer, 再返回",
        "}"
      ],
      steps: [
        { line: 1, vars: "命名返回值槽 res = 10", stack: [], out: [], note: "res 直接作为函数返回值槽位，初值设为 10。" },
        { line: 2, vars: "res = 10", stack: ["func(){ res++ }"], out: [], note: "把修改 res 的匿名函数压入 defer 栈。" },
        { line: 5, vars: "res = 10", stack: ["func(){ res++ }"], out: [], note: "执行到 return res：并不立即退出，而是先触发 defer 栈。" },
        { line: 3, vars: "res = 11", stack: [], out: ["最终返回值 = 11"], note: "✅ defer 弹出执行 res++，直接将返回值槽位改写为 11！如果是匿名返回值 func() int，返回槽早已拷贝 10，最终只返回 10。" }
      ]
    }
  };
  let deferMode = "eval";
  let deferStep = 0;

  function renderDeferLab(container) {
    const sc = deferScenarios[deferMode];
    const st = sc.steps[deferStep];

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 3：<code>defer</code> LIFO 栈帧与求值时机步进器</h2>
        <div class="lab-controls">
          <button class="btn ${deferMode === "eval" ? "btn-primary" : "btn-outline"}" id="dfModeEval">场景 1：参数求值时机</button>
          <button class="btn ${deferMode === "named" ? "btn-primary" : "btn-outline"}" id="dfModeNamed">场景 2：命名返回值改写</button>
          <span style="margin-left:auto"></span>
          <button class="btn btn-outline" id="dfPrev" ${deferStep === 0 ? "disabled" : ""}>← 上一步</button>
          <button class="btn btn-primary" id="dfNext" ${deferStep >= sc.steps.length - 1 ? "disabled" : ""}>下一步 →</button>
          <button class="btn btn-outline" id="dfReset">↺ 重置</button>
        </div>

        <div class="defer-grid">
          <div class="step-lines">
            ${sc.lines
              .map(
                (line, idx) =>
                  `<div class="step-line ${idx === st.line ? "active" : ""}">${escapeHtml(line)}</div>`
              )
              .join("")}
          </div>
          <div class="stack-box">
            <div class="pane-label">变量 / 返回值状态：</div>
            <div style="font-family:var(--font-mono);margin-bottom:10px;color:var(--go-cyan)">${escapeHtml(st.vars)}</div>
            <div class="pane-label">Defer 栈（顶部优先弹出 LIFO）：</div>
            ${
              st.stack.length
                ? st.stack.map((item) => `<div class="stack-item">${escapeHtml(item)}</div>`).join("")
                : '<div class="muted" style="padding:8px 0">（栈空）</div>'
            }
            <div class="pane-label" style="margin-top:10px">控制台输出：</div>
            <div style="font-family:var(--font-mono);color:var(--green)">${st.out.length ? st.out.map(escapeHtml).join("<br/>") : "（暂无输出）"}</div>
          </div>
        </div>

        <div class="lab-explain">步骤 ${deferStep + 1} / ${sc.steps.length}：${st.note}</div>
      </div>
    `;

    container.querySelector("#dfModeEval").onclick = () => {
      deferMode = "eval";
      deferStep = 0;
      renderDeferLab(container);
    };
    container.querySelector("#dfModeNamed").onclick = () => {
      deferMode = "named";
      deferStep = 0;
      renderDeferLab(container);
    };
    container.querySelector("#dfPrev").onclick = () => {
      if (deferStep > 0) deferStep--;
      renderDeferLab(container);
    };
    container.querySelector("#dfNext").onclick = () => {
      if (deferStep < sc.steps.length - 1) deferStep++;
      renderDeferLab(container);
    };
    container.querySelector("#dfReset").onclick = () => {
      deferStep = 0;
      renderDeferLab(container);
    };
  }

  // ---------------- Lab 4: 接口 16B 胖指针 & typed-nil ----------------
  let ifaceBuggy = true;
  function renderIfaceLab(container) {
    const typeLabel = ifaceBuggy ? "*MyError (非 nil!)" : "nil";
    const dataLabel = "nil";
    const isNilResult = !ifaceBuggy;

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 4：接口 16 字节胖指针与 <code>typed-nil</code> 经典大坑</h2>
        <p class="muted">切换两种 return 写法，观察底层双格子 <code>(type, data)</code> 如何决定 <code>err == nil</code>。</p>

        <div class="lab-controls">
          <button class="btn ${ifaceBuggy ? "btn-warn" : "btn-outline"}" id="ifBuggy">❌ 陷阱写法：var err *MyError = nil; return err</button>
          <button class="btn ${!ifaceBuggy ? "btn-primary" : "btn-outline"}" id="ifFixed">✅ 正确写法：直接显式 return nil</button>
        </div>

        <div class="fat-pointer">
          <div class="fat-slot ${ifaceBuggy ? "nonnil" : "isnil"}">
            <div class="muted">格子 1：动态类型 (itab / type)</div>
            <div style="font-size:20px;font-weight:700;margin-top:6px">${typeLabel}</div>
          </div>
          <div class="fat-slot isnil">
            <div class="muted">格子 2：动态值指针 (data)</div>
            <div style="font-size:20px;font-weight:700;margin-top:6px">${dataLabel}</div>
          </div>
        </div>

        <div class="header-box" style="text-align:center;font-size:15px">
          调用方执行 <code>if err == nil</code> 结果：
          <strong style="color:${isNilResult ? "var(--green)" : "var(--red)"};font-size:18px">${isNilResult}</strong>
        </div>

        <div class="lab-explain ${isNilResult ? "success" : "danger"}">
          ${
            ifaceBuggy
              ? "🚨 <b>踩坑原因</b>：虽然指针值 <code>data</code> 是 <code>nil</code>，但把它赋给 <code>error</code> 接口后，格子 1 记录了具体类型 <code>*MyError</code>！Go 规定只有 <code>type</code> 和 <code>data</code> <b>同时为 nil</b> 时接口才等于 nil。"
              : "✅ <b>安全原因</b>：直接 <code>return nil</code> 返回未绑定任何具体类型的空接口，两个格子均为 nil，因此 <code>err == nil</code> 为 true！"
          }
        </div>
      </div>
    `;

    container.querySelector("#ifBuggy").onclick = () => {
      ifaceBuggy = true;
      renderIfaceLab(container);
    };
    container.querySelector("#ifFixed").onclick = () => {
      ifaceBuggy = false;
      renderIfaceLab(container);
    };
  }

  // ---------------- Lab 5: Channel & select 模拟器 ----------------
  let chanState = {
    cap: 2,
    queue: [],
    closed: false,
    senderBlocked: false,
    receiverBlocked: false,
    panicked: false,
    seq: 1,
    note: "当前为有缓冲通道 make(chan int, 2)，点击「发送」或「接收」体验缓冲区与关闭行为。"
  };

  function renderChanLab(container) {
    const ch = chanState;
    const slots =
      ch.cap === 0
        ? `<div class="muted" style="margin-top:8px">无缓冲通道（cap=0）：发送与接收必须同时握手，否则阻塞！</div>`
        : `<div class="chan-slots">${Array.from({ length: ch.cap })
            .map((_, i) => `<div class="chan-slot ${i < ch.queue.length ? "filled" : ""}">${i < ch.queue.length ? ch.queue[i] : ""}</div>`)
            .join("")}</div>`;

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 5：Channel 阻塞 / 缓冲队列与 <code>close(ch)</code> 模拟器</h2>
        <div class="lab-controls">
          <button class="btn ${ch.cap === 0 ? "btn-primary" : "btn-outline"}" id="chMode0">切换：无缓冲 cap=0</button>
          <button class="btn ${ch.cap === 2 ? "btn-primary" : "btn-outline"}" id="chMode2">切换：有缓冲 cap=2</button>
          <span style="margin-left:12px"></span>
          <button class="btn btn-info" id="chSend">📤 Sender: ch &lt;- ${ch.seq}</button>
          <button class="btn btn-info" id="chRecv">📥 Receiver: v, ok := &lt;-ch</button>
          <button class="btn btn-warn" id="chClose">🔒 close(ch)</button>
          <button class="btn btn-outline" id="chReset">↺ 重置</button>
        </div>

        <div class="chan-stage">
          <div class="g-node ${ch.panicked ? "panicked" : ch.senderBlocked ? "blocked" : ""}">
            <div style="font-weight:700">Sender Goroutine</div>
            <div class="muted">${ch.panicked ? "💥 PANIC (向已关闭通道发送)" : ch.senderBlocked ? "⏳ 阻塞等待接收者..." : "🟢 就绪"}</div>
          </div>

          <div class="chan-pipe">
            <div><strong>Channel 状态</strong>（${ch.closed ? '<span style="color:var(--red)">已关闭</span>' : '<span style="color:var(--green)">打开中</span>'} · cap=${ch.cap}）</div>
            ${slots}
          </div>

          <div class="g-node ${ch.receiverBlocked ? "blocked" : ""}">
            <div style="font-weight:700">Receiver Goroutine</div>
            <div class="muted">${ch.receiverBlocked ? "⏳ 阻塞等待数据..." : "🟢 就绪"}</div>
          </div>
        </div>

        <div class="lab-explain ${ch.panicked ? "danger" : ""}">${ch.note}</div>
      </div>
    `;

    const resetMode = (cap) => {
      chanState = {
        cap,
        queue: [],
        closed: false,
        senderBlocked: false,
        receiverBlocked: false,
        panicked: false,
        seq: 1,
        note: cap === 0 ? "已切换为无缓冲通道：无缓冲区，发送/接收若无对方配合会阻塞。" : "已切换为有缓冲通道 cap=2。"
      };
      renderChanLab(container);
    };

    container.querySelector("#chMode0").onclick = () => resetMode(0);
    container.querySelector("#chMode2").onclick = () => resetMode(2);
    container.querySelector("#chReset").onclick = () => resetMode(ch.cap);

    container.querySelector("#chSend").onclick = () => {
      if (ch.closed) {
        ch.panicked = true;
        ch.note = "💥 <b>PANIC: send on closed channel!</b> 记住原则：永远只由发送方关闭通道，切勿向已关闭通道写入！";
        renderChanLab(container);
        return;
      }
      if (ch.receiverBlocked) {
        ch.receiverBlocked = false;
        ch.note = `🤝 正在等待的 Receiver 直接接走了数据 <b>${ch.seq}</b>，双方解除阻塞继续执行！`;
        ch.seq++;
      } else if (ch.queue.length < ch.cap) {
        ch.queue.push(ch.seq);
        ch.note = `✅ 数据 <b>${ch.seq}</b> 写入缓冲区（当前积压 ${ch.queue.length}/${ch.cap}），Sender 未阻塞。`;
        ch.seq++;
      } else {
        ch.senderBlocked = true;
        ch.note = `⏳ ${ch.cap === 0 ? "无缓冲通道无人接收" : "缓冲区已满"}！Sender Goroutine 进入阻塞挂起状态，直到 Receiver 取走数据。`;
      }
      renderChanLab(container);
    };

    container.querySelector("#chRecv").onclick = () => {
      if (ch.senderBlocked) {
        ch.senderBlocked = false;
        if (ch.cap === 0) {
          ch.note = `🤝 接收成功！阻塞的 Sender 把数据 <b>${ch.seq}</b> 握手交给 Receiver，双方同时恢复运行！`;
          ch.seq++;
        } else {
          const got = ch.queue.shift();
          ch.queue.push(ch.seq);
          ch.note = `📥 Receiver 取出 <b>${got}</b>（ok=true），空出 1 个槽位，阻塞的 Sender 顺势把 <b>${ch.seq}</b> 放入缓冲！`;
          ch.seq++;
        }
      } else if (ch.queue.length > 0) {
        const got = ch.queue.shift();
        ch.note = `📥 成功从缓冲区读取 <b>${got}</b>（ok=true）。`;
      } else if (ch.closed) {
        ch.note = `🚪 通道已关闭且已读空：Receiver <b>不会阻塞</b>，立即返回 <code>(0, ok=false)</code>，<code>for range</code> 循环优雅结束！`;
      } else {
        ch.receiverBlocked = true;
        ch.note = `⏳ 通道当前为空且未关闭，Receiver Goroutine 挂起等待数据（或等待 close）。`;
      }
      renderChanLab(container);
    };

    container.querySelector("#chClose").onclick = () => {
      if (ch.closed) {
        ch.panicked = true;
        ch.note = "💥 <b>PANIC: close of closed channel!</b> 不能重复关闭同一个 channel！";
      } else {
        ch.closed = true;
        ch.receiverBlocked = false;
        ch.note = "🔒 通道已关闭！缓冲区剩余数据仍可正常读出；读空后所有接收者立即收到 (零值, false) 不再阻塞。";
      }
      renderChanLab(container);
    };
  }

  // ---------------- Lab 6: 指针传参 & 栈/堆逃逸分析模拟器 ----------------
  let ptrMode = "value"; // "value" | "pointer" | "escape"
  function renderPointerLab(container) {
    const scenarios = {
      value: {
        code: `func addOne(c Counter) { // 值传递：拷贝整个结构体\n    c.Count++\n}\nfunc main() {\n    c := Counter{Count: 10}\n    addOne(c)\n}`,
        stackMain: "c = {Count: 10} (栈帧 main)",
        stackCallee: "c_copy = {Count: 11} (栈帧 addOne · 副本)",
        heap: "（无堆分配 · 0 GC 压力）",
        mainVal: 10,
        tone: "danger",
        note: "⚠️ 值传递只修改了 addOne 栈帧里的副本 c_copy！函数返回后栈帧销毁，main 中的 c.Count 依然是 10。"
      },
      pointer: {
        code: `func addOne(p *Counter) { // 拷贝 8B 指针地址\n    p.Count++\n}\nfunc main() {\n    c := Counter{Count: 10}\n    addOne(&c)\n}`,
        stackMain: "c = {Count: 11} (地址 0xc00010a000)",
        stackCallee: "p = 0xc00010a000 (仅拷贝 8B 地址)",
        heap: "（未逃逸出 main，仍在栈 Stack 上极速回收）",
        mainVal: 11,
        tone: "success",
        note: "✅ 指针传递本质上是“值拷贝了 8 字节内存地址”，通过 p.Count++ 直接改写 main 栈帧里的 c，且未发生堆逃逸！"
      },
      escape: {
        code: `func newCounter() *Counter {\n    c := Counter{Count: 1}\n    return &c // 返回局部变量指针 -> 逃逸到 Heap!\n}`,
        stackMain: "ptr = 0xc000280000 (指向堆区)",
        stackCallee: "newCounter 栈帧已弹出销毁",
        heap: "Counter{Count: 1} @ 0xc000280000 (由 Go GC 托管)",
        mainVal: 1,
        tone: "info",
        note: "🧠 逃逸分析：Go 编译器发现 &c 的生命周期超过了 newCounter 函数栈帧，自动把 c 分配到堆 Heap 上，彻底杜绝 C/C++ 悬垂指针问题。"
      }
    };
    const sc = scenarios[ptrMode];

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 6：指针传递（<code>*T</code>）与编译器栈 / 堆逃逸分析</h2>
        <p class="muted">切换 3 种写法，观察 <code>main</code> 栈帧、被调函数栈帧与 <code>Heap</code> 堆区的真实变化。</p>

        <div class="lab-controls">
          <button class="btn ${ptrMode === "value" ? "btn-warn" : "btn-outline"}" id="ptVal">1. 值传递 func(c Counter)</button>
          <button class="btn ${ptrMode === "pointer" ? "btn-primary" : "btn-outline"}" id="ptPtr">2. 指针传递 func(p *Counter)</button>
          <button class="btn ${ptrMode === "escape" ? "btn-info" : "btn-outline"}" id="ptEsc">3. 返回局部变量地址 &amp;c</button>
        </div>

        <pre class="code-viewer compact" style="margin-bottom:12px">${escapeHtml(sc.code)}</pre>

        <div class="header-boxes">
          <div class="header-box">
            <strong>调用方栈帧 (Stack · main)：</strong><br/>
            <code>${escapeHtml(sc.stackMain)}</code>
          </div>
          <div class="header-box">
            <strong>被调函数栈帧 (Stack · callee)：</strong><br/>
            <code>${escapeHtml(sc.stackCallee)}</code>
          </div>
          <div class="header-box" style="${ptrMode === "escape" ? "border-color:var(--amber);background:var(--amber-soft)" : ""}">
            <strong>堆内存区 (Heap · GC)：</strong><br/>
            <code>${escapeHtml(sc.heap)}</code>
          </div>
        </div>

        <div class="lab-explain ${sc.tone === "danger" ? "danger" : sc.tone === "success" ? "success" : ""}">
          ${sc.note}（当前 main 读取值 = <b>${sc.mainVal}</b>）
        </div>
      </div>
    `;

    container.querySelector("#ptVal").onclick = () => { ptrMode = "value"; renderPointerLab(container); };
    container.querySelector("#ptPtr").onclick = () => { ptrMode = "pointer"; renderPointerLab(container); };
    container.querySelector("#ptEsc").onclick = () => { ptrMode = "escape"; renderPointerLab(container); };
  }

  // ---------------- Lab 7: Context 超时与级联取消传播树 ----------------
  let ctxState = {
    elapsedMs: 0,
    timeoutMs: 100,
    manualCancelled: false,
    childCancelled: false
  };

  function renderContextLab(container) {
    const parentDone = ctxState.manualCancelled || ctxState.elapsedMs >= ctxState.timeoutMs;
    const childDone = parentDone || ctxState.childCancelled;
    const reason = ctxState.manualCancelled
      ? "context.Canceled (主动调用 cancel)"
      : ctxState.elapsedMs >= ctxState.timeoutMs
      ? "context.DeadlineExceeded (超时到期)"
      : "nil (运行中)";

    container.innerHTML = `
      <div class="lab-card">
        <h2>Lab 7：<code>context.WithTimeout</code> 级联取消传播树模拟器</h2>
        <p class="muted">单向树状广播：父 Context 取消会瞬间关闭所有子孙 <code>ctx.Done()</code>；子 Context 取消绝不反噬父节点。</p>

        <div class="lab-controls">
          <button class="btn btn-info" id="ctxStep">+40ms 时间推进 (当前 ${ctxState.elapsedMs}/${ctxState.timeoutMs}ms)</button>
          <button class="btn btn-warn" id="ctxCancelParent">🛑 调用父 cancel()</button>
          <button class="btn btn-outline" id="ctxCancelChild">✂️ 仅取消子 RPC</button>
          <button class="btn btn-outline" id="ctxReset">↺ 重置</button>
        </div>

        <div class="header-boxes">
          <div class="header-box">
            <strong>Root：<code>context.Background()</code></strong><br/>
            状态：<span style="color:var(--green)">🟢 永不取消</span>
          </div>
          <div class="header-box" style="${parentDone ? "border-color:var(--red);background:var(--red-soft)" : "border-color:var(--go-cyan)"}">
            <strong>ReqCtx：<code>WithTimeout(100ms)</code></strong><br/>
            ctx.Done()：${parentDone ? '<strong style="color:var(--red)">🔒 已关闭</strong>' : '<span style="color:var(--green)">阻塞监听中</span>'}<br/>
            ctx.Err()：<code>${reason}</code>
          </div>
        </div>

        <div class="header-boxes">
          <div class="header-box" style="${parentDone ? "border-color:var(--red);background:var(--red-soft)" : ""}">
            <strong>Worker A / DB 查询（继承 ReqCtx）</strong><br/>
            状态：${parentDone ? "🛑 收到 &lt;-ctx.Done()，立即中断释放连接" : "🟢 正常执行查询..."}
          </div>
          <div class="header-box" style="${childDone ? "border-color:var(--red);background:var(--red-soft)" : ""}">
            <strong>ChildRPC（派生子 Context）</strong><br/>
            状态：${childDone ? (parentDone ? "🛑 随父节点级联关闭" : "🛑 子节点独立取消（不影响 DB 查询）") : "🟢 正常请求下游..."}
          </div>
        </div>

        <div class="lab-explain ${parentDone ? "danger" : "success"}">
          ${
            parentDone
              ? `📣 <b>广播完成</b>：<code>ReqCtx</code> 关闭后，其 <code>Done()</code> Channel 变为可读零值，下游所有阻塞在 <code>select { case &lt;-ctx.Done(): }</code> 的 Goroutine 同步优雅退出，避免协程泄漏！`
              : ctxState.childCancelled
              ? `✂️ <b>单向隔离</b>：仅取消了子 <code>ChildRPC</code>，父级 <code>ReqCtx</code> 与同级 <code>Worker A / DB</code> 依然正常运行！`
              : `⏱️ 正在执行请求（已耗时 ${ctxState.elapsedMs}ms / 上限 ${ctxState.timeoutMs}ms）。点击「+40ms」观察超时，或点击「调用父 cancel()」。`
          }
        </div>
      </div>
    `;

    container.querySelector("#ctxStep").onclick = () => {
      ctxState.elapsedMs = Math.min(ctxState.timeoutMs, ctxState.elapsedMs + 40);
      renderContextLab(container);
    };
    container.querySelector("#ctxCancelParent").onclick = () => {
      ctxState.manualCancelled = true;
      renderContextLab(container);
    };
    container.querySelector("#ctxCancelChild").onclick = () => {
      ctxState.childCancelled = true;
      renderContextLab(container);
    };
    container.querySelector("#ctxReset").onclick = () => {
      ctxState = { elapsedMs: 0, timeoutMs: 100, manualCancelled: false, childCancelled: false };
      renderContextLab(container);
    };
  }

  const labSketches = {
    slice: {
      src: "./assets/golang-learning-illustrations/02-slice-shared-pollution.png",
      caption: "小黑手绘隐喻：切片共享底层覆写 vs [1:3:3] 限制 append 容量"
    },
    utf8: {
      src: "./assets/golang-learning-illustrations/01-utf8-byte-vs-rune.png",
      caption: "小黑手绘隐喻：按 byte 硬剪裂开乱码 vs []rune 整块端走"
    },
    defer: {
      src: "./assets/golang-learning-illustrations/03-defer-lifo-stack.png",
      caption: "小黑手绘隐喻：defer 后进先出弹簧井与注册时锁死 x=1"
    },
    iface: {
      src: "./assets/golang-learning-illustrations/04-interface-typed-nil.png",
      caption: "小黑手绘隐喻：接口双格子胖指针与 typed-nil 警报门"
    },
    chan: {
      src: "./assets/golang-learning-illustrations/05-goroutine-channel-sync.png",
      caption: "小黑手绘隐喻：无缓冲死等握手 vs 有缓冲放完就走与发送方 close"
    },
    pointer: {
      src: "./assets/golang-learning-illustrations/06-pointer-stack-escape.png",
      caption: "小黑手绘隐喻：栈上随帧极速回收 vs return &c 逃逸到堆"
    },
    context: {
      src: "./assets/golang-learning-illustrations/08-context-cancel-tree.png",
      caption: "小黑手绘隐喻：超时/cancel() 一拉全停 vs 子断不伤父"
    }
  };

  function appendSketchCard(labName, container) {
    const info = labSketches[labName];
    if (!info) return;
    const card = container.querySelector(".lab-card");
    if (!card) return;
    const details = document.createElement("details");
    details.className = "sketch-details";
    details.open = true;
    details.innerHTML = `
      <summary>🎨 ${escapeHtml(info.caption)}</summary>
      <div class="sketch-frame">
        <img src="${info.src}" alt="${escapeHtml(info.caption)}" loading="lazy" />
      </div>
    `;
    card.appendChild(details);
  }

  return {
    render(labName, container) {
      if (labName === "slice") renderSliceLab(container);
      else if (labName === "utf8") renderUtf8Lab(container);
      else if (labName === "defer") renderDeferLab(container);
      else if (labName === "iface") renderIfaceLab(container);
      else if (labName === "chan") renderChanLab(container);
      else if (labName === "pointer") renderPointerLab(container);
      else if (labName === "context") renderContextLab(container);
      appendSketchCard(labName, container);
    }
  };
})();

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}
