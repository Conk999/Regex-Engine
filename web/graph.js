const $ = (id) => document.getElementById(id);
const svg = $('graph');
const NS = 'http://www.w3.org/2000/svg';
const lime = '#d2fb62',
  green = '#60e4b2',
  red = '#ff736b';
function shape(parent, tag, props, text) {
  const el = document.createElementNS(NS, tag);
  for (const [k, v] of Object.entries(props)) el.setAttribute(k, v);
  if (text !== undefined) el.textContent = text;
  parent.append(el);
  return el;
}
let camera = { x: 0, y: 0, k: 1 },
  bounds,
  canvasGroup,
  positions,
  routeElements,
  nodeElements;
function layout(ids, edges, tree) {
  const xy = new Map();
  if (tree) {
    let leaf = 0;
    function walk(id, level) {
      const kids = edges.filter((e) => e.From === id).map((e) => walk(e.To, level + 1));
      const x = kids.length ? (kids[0] + kids.at(-1)) / 2 : leaf++ * 150;
      xy.set(id, { x, y: level * 104 });
      return x;
    }
    walk(0, 0);
  } else {
    // Thompson fragments are numbered in construction order. Longest
    // forward paths keep both branches of an alternation on separate lanes.
    const rank = new Map([[0, 0]]);
    const dead = ids.find((id) => graph().Nodes[id].Dead);
    if (stage === 'NFA') {
      for (const id of ids)
        for (const e of edges) {
          if (e.From === id && e.To > id)
            rank.set(e.To, Math.max(rank.get(e.To) || 0, (rank.get(id) || 0) + 1));
        }
    } else {
      const q = [0];
      for (const id of q)
        for (const e of edges) {
          if (e.From === id && e.To !== dead && !rank.has(e.To)) {
            rank.set(e.To, rank.get(id) + 1);
            q.push(e.To);
          }
        }
    }
    const layers = [];
    for (const id of ids) if (id !== dead) (layers[rank.get(id) || 0] ??= []).push(id);
    layers.forEach((layer, i) =>
      layer.forEach((id, j) => {
        xy.set(id, { x: i * (ids.length <= 6 ? 198 : 142), y: (j - (layer.length - 1) / 2) * 164 });
      }),
    );
    if (dead !== undefined) {
      const points = [...xy.values()];
      xy.set(dead, {
        x: Math.max(0, ...points.map((p) => p.x)) / 2,
        y: Math.max(0, ...points.map((p) => p.y)) + 305,
        dead: true,
      });
    }
  }
  return xy;
}
function route(a, b, self, opposite) {
  let { x, y } = a,
    { x: u, y: v } = b;
  if (stage === 'AST') {
    return [
      'M' +
        x +
        ' ' +
        (y + 24) +
        ' C' +
        x +
        ' ' +
        (y + 55) +
        ' ' +
        u +
        ' ' +
        (v - 55) +
        ' ' +
        u +
        ' ' +
        (v - 30),
    ];
  }
  if (self) {
    const sign = y > 0 ? 1 : -1;
    return [
      'M' +
        (x - 22) +
        ' ' +
        (y + sign * 28) +
        ' C' +
        (x - 85) +
        ' ' +
        (y + sign * 124) +
        ' ' +
        (x + 85) +
        ' ' +
        (y + sign * 124) +
        ' ' +
        (x + 24) +
        ' ' +
        (y + sign * 33),
      x,
      y + sign * 106,
    ];
  }
  const dx = u - x,
    dy = v - y;
  if (b.dead) {
    const t = Math.sign(dx),
      offset = Math.min(28, Math.abs(dx) * 0.09) * t;
    return [
      'M' +
        x +
        ' ' +
        (y + 36) +
        ' C' +
        x +
        ' ' +
        (y + dy * 0.65) +
        ' ' +
        (u - offset * 2) +
        ' ' +
        (v - 90) +
        ' ' +
        (u - offset) +
        ' ' +
        (v - Math.sqrt(42 * 42 - offset * offset)),
      x + dx * 0.19,
      y + dy * 0.59,
    ];
  }
  if (Math.abs(dy) < 1 && (Math.abs(dx) > 222 || (dx < 0 && opposite))) {
    const sign = dx < 0 ? 1 : -1,
      dist = Math.abs(dx),
      dir = Math.sign(dx);
    if (dx < -540 && stage !== 'NFA') {
      const h = Math.max(218, Math.min(320, dist * 0.39));
      return [
        'M' +
          (x - 6) +
          ' ' +
          (y - 35) +
          ' C' +
          (x - 90) +
          ' ' +
          (y - h) +
          ' ' +
          (u - 180) +
          ' ' +
          (y - h) +
          ' ' +
          (u - 37) +
          ' ' +
          (y - 19),
        (x + u) / 2 - 100,
        y - (0.75 * h + 8),
      ];
    }
    const h = dist < 230 ? 93 : dist < 500 ? 158 : 222;
    const offset = dist < 230 ? 27 : dist < 500 ? 12 : 6;
    const sy = y + sign * Math.sqrt(36 * 36 - offset * offset);
    const tx = x + dir * offset,
      ex = u - dir * offset;
    return [
      'M' +
        tx +
        ' ' +
        sy +
        ' C' +
        (tx + dx * 0.22) +
        ' ' +
        (y + sign * h) +
        ' ' +
        (ex - dx * 0.22) +
        ' ' +
        (y + sign * h) +
        ' ' +
        ex +
        ' ' +
        (sy + sign * 6),
      (x + u) / 2,
      y + sign * (0.75 * h + 0.25 * Math.abs(y - sy)),
    ];
  }
  const len = Math.hypot(dx, dy),
    cx = dx / len,
    cy = dy / len;
  let bend = opposite && dy !== 0 ? 48 : 0;
  if (Math.abs(dx) > 230) bend = (dy < 0 ? 1 : -1) * Math.min(len * 0.48, 220);
  const mx = (x + u) / 2 - cy * bend,
    my = (y + v) / 2 + cx * bend;
  const l = Math.hypot(mx - x, my - y);
  return [
    'M' +
      (x + (36 * (mx - x)) / l) +
      ' ' +
      (y + (36 * (my - y)) / l) +
      ' Q' +
      mx +
      ' ' +
      my +
      ' ' +
      (u + (42 * (mx - u)) / l) +
      ' ' +
      (v + (42 * (my - v)) / l),
    (x + mx * 2 + u) / 4,
    (y + my * 2 + v) / 4,
  ];
}

function draw() {
  svg.replaceChildren();
  const defs = shape(svg, 'defs', {});
  for (const [id, col] of [
    ['arrow', '#a2a9b6'],
    ['lit', lime],
    ['good', green],
    ['bad', red],
  ]) {
    const m = shape(defs, 'marker', {
      id,
      markerWidth: 11,
      markerHeight: 10,
      refX: 8,
      refY: 5,
      orient: 'auto',
      markerUnits: 'userSpaceOnUse',
    });
    shape(m, 'path', { d: 'M0 0 L10 5 L0 10 Z', fill: col });
  }
  canvasGroup = shape(svg, 'g', { 'font-family': 'Consolas, monospace', 'text-anchor': 'middle' });
  nodeElements = new Map();
  routeElements = [];
  const { ids, edges } = visible();
  $('stats').textContent =
    ids.length +
    (stage === 'AST' ? ' nodes' : ' states') +
    '  ·  ' +
    edges.length +
    (stage === 'AST' ? ' branches' : ' transitions');
  const large = ids.length > 55 || edges.length > 170;
  $('notice').hidden = !large;
  $('notice').textContent = large
    ? 'This graph is too large to draw clearly. Use the table or try a smaller pattern.'
    : '';
  $('download').disabled = large;
  $('legend').style.visibility = stage === 'AST' || large ? 'hidden' : 'visible';
  if (large) {
    bounds = null;
    return;
  }
  positions = layout(ids, edges, stage === 'AST');
  const bundled = new Map();
  for (const e of edges) {
    const key = e.From + '-' + e.To;
    if (!bundled.has(key)) bundled.set(key, []);
    bundled.get(key).push(e);
  }
  const paths = shape(canvasGroup, 'g', {}),
    labels = shape(canvasGroup, 'g', {});
  if (stage !== 'AST') {
    const { x, y } = positions.get(0);
    shape(paths, 'path', {
      d: 'M' + (x - 101) + ' ' + y + ' h58',
      stroke: '#a2a9b6',
      'stroke-width': 2.4,
      'marker-end': 'url(#arrow)',
    });
    shape(labels, 'text', { x: x - 79, y: y - 14, fill: '#bcc2ca', 'font-size': 14 }, 'start');
  }
  for (const group of bundled.values()) {
    const { From, To } = group[0];
    const [d, x, y] = route(
      positions.get(From),
      positions.get(To),
      From === To,
      bundled.has(To + '-' + From),
    );
    const line = shape(paths, 'path', {
      class: 'edge',
      d,
      fill: 'none',
      stroke: '#a2a9b6',
      'stroke-width': 2.25,
      'marker-end': 'url(#arrow)',
    });
    if (graph().Nodes[To].Dead) line.setAttribute('stroke-dasharray', '6 4');
    if (stage === 'AST') continue;
    const label = group.map((e) => (e.Label === ',' ? "','" : e.Label)).join(', ');
    const w = Math.max(30, Array.from(label).length * 11 + 14);
    const rect = shape(labels, 'rect', {
      class: 'edge-pill',
      x: x - w / 2,
      y: y - 14,
      width: w,
      height: 28,
      rx: 7,
      fill: '#25292e',
      stroke: '#41464d',
    });
    const text = shape(labels, 'text', { x, y: y + 6, fill: '#e2e6eb', 'font-size': 18 }, label);
    routeElements.push({ group, line, rect, text });
  }
  for (const id of ids) {
    const n = graph().Nodes[id],
      { x, y } = positions.get(id);
    const g = shape(canvasGroup, 'g', {
      transform: 'translate(' + x + ' ' + y + ')',
      role: 'button',
      tabindex: 0,
      'aria-label': 'Inspect ' + n.Label + (n.Accept ? ', accepting' : ''),
    });
    const tree = stage === 'AST';
    const halo = tree
      ? null
      : shape(g, 'circle', { class: 'halo', r: 44, fill: 'none', stroke: lime, 'stroke-width': 1.5, opacity: 0 });
    const w = Math.max(110, Array.from(n.Label).length * 11 + 24);
    const body = shape(g, tree ? 'rect' : 'circle', {
      class: 'body',
      ...(tree ? { x: -w / 2, y: -24, width: w, height: 48, rx: 12 } : { r: 35 }),
      'stroke-width': 2.4,
    });
    const ring = n.Accept ? shape(g, 'circle', { r: 28, fill: 'none', 'stroke-width': 2 }) : null;
    const txt = shape(
      g,
      'text',
      { y: tree ? 6 : 7, 'font-size': tree ? 17 : 22, 'font-weight': 600 },
      n.Label,
    );
    nodeElements.set(id, { g, halo, body, ring, txt, n });
    g.onclick = () => {
      if (!dragged) inspect(id);
    };
    g.onkeydown = (e) => {
      if (['Enter', ' '].includes(e.key)) {
        e.preventDefault();
        inspect(id);
      }
    };
    g.onfocus = () => {
      if (g.matches(':focus-visible')) reveal(id);
    };
  }
  bounds = canvasGroup.getBBox();
  resetView();
}
function paint() {
  const g = graph(),
    set = g.Trace?.[index] || [],
    moves = g.Moves?.[index - 1] || [];
  const outcome =
    stage === 'AST'
      ? 'live'
      : index === input.length
        ? view.Match
          ? 'accepted'
          : 'rejected'
        : !set.length || g.Nodes[set[0]]?.Dead
          ? 'dead'
          : 'live';
  const bad = outcome === 'rejected' || outcome === 'dead';
  const good = outcome === 'accepted';
  const accent = bad ? red : good ? green : lime;
  const activeInk = bad ? '#280a08' : good ? '#062118' : '#162009';
  const haloFill = bad ? '#ff736b28' : good ? '#60e4b228' : '#d2fb6222';
  const marker = bad ? 'url(#bad)' : good ? 'url(#good)' : 'url(#lit)';
  const pillFill = bad ? '#321515' : good ? '#0f2a22' : '#222d0f';
  for (const [id, el] of nodeElements) {
    const { g: nodeGroup, n, body, txt, ring, halo } = el,
      active = set.includes(id),
      picked = selection === id;
    nodeGroup.classList.toggle('is-active', active);
    nodeGroup.classList.toggle('is-bad', active && bad);
    nodeGroup.classList.toggle('is-good', active && good);
    nodeGroup.classList.toggle('is-accept', !!n.Accept);
    nodeGroup.classList.toggle('is-picked', picked);
    const ink = active ? activeInk : n.Accept ? green : '#edf0f4';
    body.setAttribute('fill', active ? accent : n.Accept ? '#14312c' : '#23272e');
    body.setAttribute('stroke', picked ? '#fff' : active ? accent : n.Accept ? green : '#959daa');
    if (halo) {
      halo.setAttribute('opacity', active || picked ? 1 : 0);
      halo.setAttribute('stroke', picked ? '#fff' : accent);
      halo.setAttribute('fill', active ? haloFill : 'none');
    }
    if (ring) ring.setAttribute('stroke', ink);
    txt.setAttribute('fill', ink);
  }
  for (const { group, line, rect, text } of routeElements) {
    const hit = group.some((e) => moves.includes(e.id));
    line.classList.toggle('is-hit', hit);
    line.classList.toggle('is-bad', hit && bad);
    line.classList.toggle('is-good', hit && good);
    line.setAttribute('stroke', hit ? accent : '#a2a9b6');
    line.setAttribute('stroke-width', hit ? 2.6 : 2.25);
    line.setAttribute('marker-end', hit ? marker : 'url(#arrow)');
    rect.setAttribute('fill', hit ? pillFill : '#25292e');
    rect.setAttribute('stroke', hit ? accent : '#41464d');
    text.setAttribute('fill', hit ? accent : '#e2e6eb');
  }
}
function transform() {
  if (!bounds) return;
  const w = svg.clientWidth,
    h = svg.clientHeight;
  const fit = Math.min((w - 42) / (bounds.width + 30), (h - 125) / (bounds.height + 24), 1.45);
  const k = fit * camera.k;
  canvasGroup.setAttribute(
    'transform',
    'translate(' +
      (w / 2 + camera.x) +
      ' ' +
      (h / 2 + camera.y - (w < 650 ? 25 : 6)) +
      ') scale(' +
      k +
      ') translate(' +
      (-bounds.x - bounds.width / 2) +
      ' ' +
      (-bounds.y - bounds.height / 2) +
      ')',
  );
  $('scale').textContent = Math.round(camera.k * 100) + '%';
}
function resetView() {
  camera = { x: 0, y: 0, k: 1 };
  transform();
}
function zoom(ratio) {
  camera.k = Math.max(0.4, Math.min(30, camera.k * ratio));
  transform();
}
function reveal(id) {
  if (!bounds || !nodeElements.has(id)) return;
  const a = nodeElements.get(id).body.getBoundingClientRect(),
    b = svg.getBoundingClientRect();
  if (a.left < b.left || a.right > b.right || a.top < b.top + 30 || a.bottom > b.bottom - 70) {
    camera.x += b.left + b.width / 2 - a.left - a.width / 2;
    camera.y += b.top + b.height / 2 - a.top - a.height / 2;
    transform();
  }
}
new ResizeObserver(transform).observe(svg);
let drag,
  dragged = false;
svg.onpointerdown = (e) => {
  dragged = false;
  drag = { x: e.clientX, y: e.clientY };
};
svg.onpointermove = (e) => {
  if (!drag) return;
  const dx = e.clientX - drag.x,
    dy = e.clientY - drag.y;
  if (!dragged && Math.hypot(dx, dy) < 4) return;
  dragged = true;
  svg.setPointerCapture(e.pointerId);
  camera.x += dx;
  camera.y += dy;
  transform();
  drag = { x: e.clientX, y: e.clientY };
};
window.addEventListener('pointerup', () => (drag = null));
svg.onpointercancel = () => (drag = null);
svg.onwheel = (e) => {
  if (e.ctrlKey || e.metaKey) return;
  e.preventDefault();
  zoom(e.deltaY < 0 ? 1.1 : 1 / 1.1);
};
svg.onkeydown = (e) => {
  const delta = { ArrowLeft: [40, 0], ArrowRight: [-40, 0], ArrowUp: [0, 40], ArrowDown: [0, -40] }[
    e.key
  ];
  if (delta) {
    e.preventDefault();
    camera.x += delta[0];
    camera.y += delta[1];
    transform();
  }
};
$('plus').onclick = () => zoom(1.25);
$('minus').onclick = () => zoom(0.8);
$('scale').onclick = $('fit').onclick = resetView;
$('download').onclick = () => {
  if (!bounds) return;
  const copy = svg.cloneNode(true);
  copy.querySelector('g').removeAttribute('transform');
  copy.setAttribute(
    'viewBox',
    [bounds.x - 30, bounds.y - 30, bounds.width + 60, bounds.height + 60].join(' '),
  );
  copy.setAttribute('width', Math.ceil(bounds.width + 60));
  copy.setAttribute('height', Math.ceil(bounds.height + 60));
  const bg = shape(copy, 'rect', {
    x: bounds.x - 30,
    y: bounds.y - 30,
    width: bounds.width + 60,
    height: bounds.height + 60,
    fill: '#141619',
  });
  copy.prepend(bg);
  const link = document.createElement('a');
  link.href = URL.createObjectURL(
    new Blob([new XMLSerializer().serializeToString(copy)], { type: 'image/svg+xml' }),
  );
  link.download = 'rex-' + stage + '.svg';
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 2000);
};
