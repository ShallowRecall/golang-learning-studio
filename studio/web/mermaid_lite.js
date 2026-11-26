// 零外部依赖的轻量离线 Mermaid SVG 渲染器（支持 flowchart LR/TD/TB 与 stateDiagram-v2）
window.renderMermaidSvg = (function () {
  function esc(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function displayWidth(s) {
    let w = 0;
    for (const ch of s) {
      w += ch.charCodeAt(0) > 127 ? 13 : 7.5;
    }
    return w;
  }

  function splitLabelLines(raw) {
    return String(raw || "")
      .replace(/\\n/g, "\n")
      .split("\n")
      .map((l) => l.trim())
      .filter(Boolean);
  }

  function parseNodeToken(tok, nodes) {
    tok = tok.trim();
    if (!tok) return null;
    if (tok === "[*]") {
      if (!nodes.has("__start__")) {
        nodes.set("__start__", { id: "__start__", lines: ["[*]"], shape: "circle" });
      }
      return "__start__";
    }

    let m = tok.match(/^([A-Za-z0-9_]+)\s*\["([\s\S]*?)"\]$/);
    if (m) {
      nodes.set(m[1], { id: m[1], lines: splitLabelLines(m[2]), shape: "rect" });
      return m[1];
    }
    m = tok.match(/^([A-Za-z0-9_]+)\s*\{"([\s\S]*?)"\}$/);
    if (m) {
      nodes.set(m[1], { id: m[1], lines: splitLabelLines(m[2]), shape: "decision" });
      return m[1];
    }
    m = tok.match(/^([A-Za-z0-9_]+)\s*\("([\s\S]*?)"\)$/);
    if (m) {
      nodes.set(m[1], { id: m[1], lines: splitLabelLines(m[2]), shape: "round" });
      return m[1];
    }
    m = tok.match(/^([A-Za-z0-9_]+)\s*\[([^\]]+)\]$/);
    if (m) {
      nodes.set(m[1], { id: m[1], lines: splitLabelLines(m[2].replace(/^"|"$/g, "")), shape: "rect" });
      return m[1];
    }
    m = tok.match(/^([A-Za-z0-9_]+)\s*\{([^}]+)\}$/);
    if (m) {
      nodes.set(m[1], { id: m[1], lines: splitLabelLines(m[2].replace(/^"|"$/g, "")), shape: "decision" });
      return m[1];
    }
    m = tok.match(/^([A-Za-z0-9_]+)$/);
    if (m) {
      if (!nodes.has(m[1])) {
        nodes.set(m[1], { id: m[1], lines: [m[1]], shape: "rect" });
      }
      return m[1];
    }
    return null;
  }

  function parseFlow(src) {
    const rawLines = src.replace(/\r\n/g, "\n").split("\n").map((l) => l.trim()).filter(Boolean);
    if (rawLines.length === 0) return null;

    const first = rawLines[0];
    let dir = "LR";
    let isState = false;
    if (/^stateDiagram/i.test(first)) {
      isState = true;
      dir = "TD";
    } else if (/^(flowchart|graph)\s+(TD|TB)/i.test(first)) {
      dir = "TD";
    } else if (/^(flowchart|graph)\s+LR/i.test(first)) {
      dir = "LR";
    }

    const nodes = new Map();
    const edges = [];
    const subgraphs = [];
    let activeSub = null;

    for (let i = 1; i < rawLines.length; i++) {
      const line = rawLines[i];
      if (line.startsWith("%%")) continue;

      if (!isState && /^subgraph\s+/i.test(line)) {
        const sm = line.match(/^subgraph\s+([A-Za-z0-9_]+)(?:\s*\["?([^"\]]+)"?\])?/i);
        activeSub = {
          id: sm ? sm[1] : `sub_${subgraphs.length}`,
          title: sm && sm[2] ? sm[2] : (sm ? sm[1] : ""),
          nodeIds: new Set()
        };
        subgraphs.push(activeSub);
        continue;
      }
      if (!isState && /^end$/i.test(line)) {
        activeSub = null;
        continue;
      }

      if (isState) {
        const stM = line.match(/^(.+?)\s*-->\s*([^:]+?)(?::\s*(.+))?$/);
        if (stM) {
          const fromId = parseNodeToken(stM[1], nodes);
          const toId = parseNodeToken(stM[2], nodes);
          if (fromId && toId) {
            const label = stM[3] ? stM[3].trim().replace(/^"|"$/g, "") : "";
            edges.push({ from: fromId, to: toId, label, dashed: false });
          }
        }
        continue;
      }

      // 拆解链式边：A -->|lbl| B -.-> C
      const arrowRe = /(\-\.\->|\-\->)(?:\|([^|]*)\|)?/g;
      const matches = [...line.matchAll(arrowRe)];
      if (matches.length > 0) {
        const segments = [];
        let cursor = 0;
        for (const m of matches) {
          segments.push(line.slice(cursor, m.index).trim());
          segments.push({ dashed: m[1] === "-.->", label: (m[2] || "").trim() });
          cursor = m.index + m[0].length;
        }
        segments.push(line.slice(cursor).trim());

        for (let sIdx = 0; sIdx < segments.length - 2; sIdx += 2) {
          const leftGroup = segments[sIdx].split("&").map((p) => parseNodeToken(p, nodes)).filter(Boolean);
          const edgeMeta = segments[sIdx + 1];
          const rightGroup = segments[sIdx + 2].split("&").map((p) => parseNodeToken(p, nodes)).filter(Boolean);
          leftGroup.forEach((u) => {
            if (activeSub) activeSub.nodeIds.add(u);
            rightGroup.forEach((v) => {
              if (activeSub) activeSub.nodeIds.add(v);
              edges.push({ from: u, to: v, label: edgeMeta.label, dashed: edgeMeta.dashed });
            });
          });
        }
      } else {
        const nid = parseNodeToken(line, nodes);
        if (nid && activeSub) activeSub.nodeIds.add(nid);
      }
    }

    if (nodes.size === 0) return null;
    return { dir, nodes, edges, subgraphs };
  }

  function layoutAndDraw(parsed) {
    const { dir, nodes, edges, subgraphs } = parsed;

    // 测量每个节点宽高
    for (const node of nodes.values()) {
      if (node.shape === "circle") {
        node.w = 34;
        node.h = 34;
      } else {
        const maxW = Math.max(...node.lines.map(displayWidth), 56);
        node.w = Math.min(Math.max(maxW + 28, 92), 290);
        node.h = Math.max(node.lines.length * 19 + 18, 40);
      }
    }

    // 拓扑分层（处理无边纯 subgraph 场景）
    const indeg = new Map();
    const adj = new Map();
    for (const id of nodes.keys()) {
      indeg.set(id, 0);
      adj.set(id, []);
    }
    for (const e of edges) {
      adj.get(e.from)?.push(e.to);
      indeg.set(e.to, (indeg.get(e.to) || 0) + 1);
    }

    const layer = new Map();
    const queue = [];
    for (const [id, d] of indeg.entries()) {
      if (d === 0) {
        layer.set(id, 0);
        queue.push(id);
      }
    }
    while (queue.length > 0) {
      const u = queue.shift();
      const lu = layer.get(u) || 0;
      for (const v of adj.get(u) || []) {
        layer.set(v, Math.max(layer.get(v) || 0, lu + 1));
        indeg.set(v, indeg.get(v) - 1);
        if (indeg.get(v) === 0) queue.push(v);
      }
    }
    // 兜底任何未赋层节点
    for (const id of nodes.keys()) {
      if (!layer.has(id)) layer.set(id, 0);
    }

    // 若全部无边但存在多个 subgraph（例如 README 生态对比），将每个 subgraph 分到不同层以便整齐排布
    if (edges.length === 0 && subgraphs.length > 1) {
      subgraphs.forEach((sg, idx) => {
        sg.nodeIds.forEach((nid) => layer.set(nid, idx));
      });
    }

    const layers = new Map();
    for (const [id, l] of layer.entries()) {
      if (!layers.has(l)) layers.set(l, []);
      layers.get(l).push(nodes.get(id));
    }

    const sortedLayerKeys = [...layers.keys()].sort((a, b) => a - b);
    const padX = 28;
    const padY = subgraphs.length > 0 ? 44 : 24;
    const gapMain = 56;
    const gapCross = 22;

    if (dir === "LR") {
      let curX = padX;
      let maxTotalH = 0;
      const layerBounds = [];
      for (const lk of sortedLayerKeys) {
        const list = layers.get(lk);
        const colW = Math.max(...list.map((n) => n.w));
        const colH = list.reduce((acc, n) => acc + n.h, 0) + gapCross * (list.length - 1);
        maxTotalH = Math.max(maxTotalH, colH);
        layerBounds.push({ list, colW, colH, x: curX });
        curX += colW + gapMain;
      }
      for (const lb of layerBounds) {
        let curY = padY + (maxTotalH - lb.colH) / 2;
        for (const n of lb.list) {
          n.x = lb.x + (lb.colW - n.w) / 2;
          n.y = curY;
          curY += n.h + gapCross;
        }
      }
    } else {
      let curY = padY;
      let maxTotalW = 0;
      const layerBounds = [];
      for (const lk of sortedLayerKeys) {
        const list = layers.get(lk);
        const rowH = Math.max(...list.map((n) => n.h));
        const rowW = list.reduce((acc, n) => acc + n.w, 0) + gapCross * (list.length - 1);
        maxTotalW = Math.max(maxTotalW, rowW);
        layerBounds.push({ list, rowH, rowW, y: curY });
        curY += rowH + gapMain;
      }
      for (const lb of layerBounds) {
        let curX = padX + (maxTotalW - lb.rowW) / 2;
        for (const n of lb.list) {
          n.x = curX;
          n.y = lb.y + (lb.rowH - n.h) / 2;
          curX += n.w + gapCross;
        }
      }
    }

    // 计算画布边界（包含 subgraph）
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (const n of nodes.values()) {
      minX = Math.min(minX, n.x);
      minY = Math.min(minY, n.y);
      maxX = Math.max(maxX, n.x + n.w);
      maxY = Math.max(maxY, n.y + n.h);
    }

    const subBoxes = [];
    for (const sg of subgraphs) {
      const members = [...sg.nodeIds].map((id) => nodes.get(id)).filter(Boolean);
      if (members.length === 0) continue;
      const sx = Math.min(...members.map((m) => m.x)) - 14;
      const sy = Math.min(...members.map((m) => m.y)) - 30;
      const ex = Math.max(...members.map((m) => m.x + m.w)) + 14;
      const ey = Math.max(...members.map((m) => m.y + m.h)) + 14;
      subBoxes.push({ title: sg.title, x: sx, y: sy, w: ex - sx, h: ey - sy });
      minX = Math.min(minX, sx);
      minY = Math.min(minY, sy);
      maxX = Math.max(maxX, ex);
      maxY = Math.max(maxY, ey);
    }

    const offsetX = 20 - minX;
    const offsetY = 20 - minY;
    const svgW = Math.max(360, Math.round(maxX - minX + 40));
    const svgH = Math.max(120, Math.round(maxY - minY + 40));

    let svg = `<svg class="mermaid-svg" viewBox="0 0 ${svgW} ${svgH}" width="${svgW}" height="${svgH}" xmlns="http://www.w3.org/2000/svg">`;
    svg += `<defs>
      <marker id="mmd-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
        <path d="M 0 1.5 L 10 5 L 0 8.5 z" fill="currentColor" class="mmd-arrow-head"/>
      </marker>
    </defs>`;
    svg += `<g transform="translate(${offsetX}, ${offsetY})">`;

    // 1. Subgraphs
    for (const sb of subBoxes) {
      svg += `<rect x="${sb.x}" y="${sb.y}" width="${sb.w}" height="${sb.h}" rx="10" class="mmd-subgraph"/>`;
      if (sb.title) {
        svg += `<text x="${sb.x + 12}" y="${sb.y + 19}" class="mmd-sub-title">${esc(sb.title)}</text>`;
      }
    }

    // 2. Edges
    for (const e of edges) {
      const u = nodes.get(e.from);
      const v = nodes.get(e.to);
      if (!u || !v) continue;

      let x1, y1, x2, y2, pathD;
      if (dir === "LR") {
        x1 = u.x + u.w;
        y1 = u.y + u.h / 2;
        x2 = v.x - 2;
        y2 = v.y + v.h / 2;
        const mx = (x1 + x2) / 2;
        pathD = `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`;
      } else {
        x1 = u.x + u.w / 2;
        y1 = u.y + u.h;
        x2 = v.x + v.w / 2;
        y2 = v.y - 2;
        const my = (y1 + y2) / 2;
        pathD = `M ${x1} ${y1} C ${x1} ${my}, ${x2} ${my}, ${x2} ${y2}`;
      }

      svg += `<path d="${pathD}" class="mmd-edge ${e.dashed ? "dashed" : ""}" marker-end="url(#mmd-arrow)" fill="none"/>`;
      if (e.label) {
        const lx = (x1 + x2) / 2;
        const ly = (y1 + y2) / 2;
        const lw = Math.min(displayWidth(e.label) + 14, 220);
        svg += `<rect x="${lx - lw / 2}" y="${ly - 11}" width="${lw}" height="20" rx="5" class="mmd-edge-bg"/>`;
        svg += `<text x="${lx}" y="${ly + 3}" text-anchor="middle" class="mmd-edge-label">${esc(e.label)}</text>`;
      }
    }

    // 3. Nodes
    for (const n of nodes.values()) {
      if (n.shape === "circle") {
        const cx = n.x + n.w / 2;
        const cy = n.y + n.h / 2;
        svg += `<circle cx="${cx}" cy="${cy}" r="11" class="mmd-node-start"/>`;
        continue;
      }
      const cls = n.shape === "decision" ? "mmd-node decision" : "mmd-node";
      const rx = n.shape === "decision" ? 16 : 8;
      svg += `<rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="${rx}" class="${cls}"/>`;
      const cx = n.x + n.w / 2;
      const startY = n.y + n.h / 2 - ((n.lines.length - 1) * 18) / 2 + 4;
      n.lines.forEach((line, idx) => {
        svg += `<text x="${cx}" y="${startY + idx * 18}" text-anchor="middle" class="mmd-node-text">${esc(line)}</text>`;
      });
    }

    svg += `</g></svg>`;
    return svg;
  }

  return function renderMermaidSvg(code) {
    try {
      const parsed = parseFlow(code);
      if (!parsed) return null;
      return layoutAndDraw(parsed);
    } catch (_) {
      return null;
    }
  };
})();
