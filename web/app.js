const icons = {
  layers: 'M12 3 2 8l10 5 10-5z M2 12l10 5 10-5M2 16l10 5 10-5',
  down: 'm6 9 6 6 6-6',
  book: 'M12 6Q7 3 2 5v14q5-2 10 1 5-3 10-1V5q-5-2-10 1v14',
  github:
    'M9 22v-3c-4 1-4-2-6-2m12 5v-4a3 3 0 0 0-1-2c3-.4 6-1.5 6-7 0-1.5-.5-2.5-1.3-3.5.3-1 .3-2 0-3.5-2 0-3.7 1.4-4 1.6a13 13 0 0 0-6 0C8.3 3.4 6.5 2 5 2c-.5 1.5-.5 2.5-.1 3.5A5.5 5.5 0 0 0 3.5 9c0 5.5 3 6.6 6.1 7-.6.5-.8 1.1-.8 2v4',
  network: 'M3 9h6v6H3z M15 3h6v6h-6z M15 15h6v6h-6z M9 12h3V6h3 M12 12v6h3',
  tree: 'M9 3h6v5H9zM2 16h6v5H2zM16 16h6v5h-6zM12 8v4M5 16v-4h14v4',
  branch:
    'M6 8v8M6 16c0-5 12 0 12-8 M3 5a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M3 19a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M15 5a3 3 0 1 0 6 0 3 3 0 1 0-6 0',
  nodes: 'M2 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M16 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M8 12h8M11 9l3 3-3 3',
  min: 'M2 8a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M2 17a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M16 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M8 8c5 0 3 4 8 4M8 17c5 0 3-5 8-5',
  download: 'M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5',
  expand: 'M3 9V3h6m6 0h6v6m0 6v6h-6m-6 0H3v-6',
  fit: 'M3 8V3h5m8 0h5v5m0 8v5h-5m-8 0H3v-5M8 8h8v8H8z',
  minus: 'M5 12h14',
  plus: 'M5 12h14M12 5v14',
  info: 'M3 12a9 9 0 1 0 18 0 9 9 0 1 0-18 0M12 11v5m0-9v.5',
  activity: 'M2 12h5l3-9 4 18 3-9h5',
  prev: 'M5 5v14m14-14L9 12l10 7z',
  next: 'M19 5v14M5 5l10 7-10 7z',
  reset: 'M4 10a8.5 8.5 0 1 1 2 8M4 4v6h6',
  play: 'M6 4l13 8-13 8z',
  pause: 'M6 5h4v14H6zM14 5h4v14h-4z',
  table: 'M3 4h18v16H3zM3 10h18M3 15h18M10 10v10',
  x: 'M6 6l12 12M6 18 18 6',
  check: 'M3 12a9 9 0 1 0 18 0 9 9 0 1 0-18 0M8 12l3 3 5-6',
  cpu: 'M5 5h14v14H5zM9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3M19 9h3m-3 6h3',
  volume: 'M11 5 6 9H2v6h4l5 4zM15.5 8.5a5 5 0 0 1 0 7M19 5a10 10 0 0 1 0 14',
  mute: 'M11 5 6 9H2v6h4l5 4zM23 9l-6 6M17 9l6 6',
};
function icon(name) {
  const s = document.createElementNS(NS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('class', 'icon');
  s.setAttribute('aria-hidden', 'true');
  shape(s, 'path', { d: icons[name], fill: ['play', 'pause'].includes(name) ? 'currentColor' : 'none' });
  return s;
}
document.querySelectorAll('[data-icon]').forEach((el) => el.prepend(icon(el.dataset.icon)));
document
  .querySelectorAll('button[aria-label],a[aria-label]')
  .forEach((el) => (el.title = el.ariaLabel || el.getAttribute('aria-label')));
const presets = [
  ['Ends with abb', '(a|b)*abb', 'aababb'],
  ['Binary pairs', '(01|10)+', '011001'],
  ['Optional letter', 'colou?r', 'colour'],
  ['One or more', 'a+b', 'aaab'],
  ['Wildcard', 'c.t', 'c🐱t'],
  ['Nested loops', '(a*)*', 'aaa'],
  ['Dead state', '(a|b)*abb', 'abbc'],
  ['Literal dot', 'a\\.b', 'a.b'],
];
const explain = {
  AST: 'The syntax tree groups operators by precedence. Select a node to inspect its children.',
  NFA: 'An ε transition consumes no input. Several states can be active at once.',
  DFA: 'Each DFA state represents a set of NFA states. Select a state to see its members.',
  Min: 'Equivalent DFA states are merged. Select a state to see which ones.',
};
let view,
  stage = 'Min',
  index = 0,
  input = [],
  showDead = false,
  selection = null,
  timer,
  worker,
  timeout,
  dirty = false,
  soundOn = true,
  audioCtx,
  audioOut;
try {
  if (localStorage.getItem('rex-sound') === '0') soundOn = false;
} catch {}
function makeAudio() {
  const Ctx = window.AudioContext || window.webkitAudioContext;
  if (!Ctx) return null;
  const ctx = new Ctx();
  if (ctx.createDynamicsCompressor) {
    const comp = ctx.createDynamicsCompressor();
    comp.threshold.value = -10;
    comp.knee.value = 12;
    comp.ratio.value = 6;
    comp.attack.value = 0.003;
    comp.release.value = 0.08;
    comp.connect(ctx.destination);
    audioOut = comp;
  } else {
    audioOut = ctx.destination;
  }
  return ctx;
}
function ensureAudio() {
  if (!soundOn) return null;
  try {
    if (!audioCtx || audioCtx.state === 'closed') audioCtx = makeAudio();
    if (!audioCtx) return null;
    if (audioCtx.state !== 'running' && audioCtx.resume) audioCtx.resume().catch(() => {});
    return audioCtx;
  } catch {
    return null;
  }
}
function recoverAudio(fromGesture = false) {
  if (!soundOn || !audioCtx) return;
  try {
    if (audioCtx.state === 'closed' || (fromGesture && audioCtx.state === 'interrupted')) {
      try {
        audioCtx.close?.();
      } catch {}
      audioCtx = makeAudio();
    }
    if (audioCtx && audioCtx.state !== 'running' && audioCtx.resume) {
      audioCtx.resume().catch(() => {
        try {
          audioCtx.close?.();
        } catch {}
        audioCtx = null;
        audioOut = null;
      });
    }
  } catch {
    audioCtx = null;
    audioOut = null;
  }
}
document.addEventListener('visibilitychange', () => {
  if (document.visibilityState === 'visible') recoverAudio(false);
});
window.addEventListener('pageshow', () => recoverAudio(false));
window.addEventListener('focus', () => recoverAudio(false));
for (const ev of ['pointerdown', 'keydown']) {
  window.addEventListener(ev, () => {
    if (soundOn && audioCtx && audioCtx.state !== 'running') recoverAudio(true);
  }, { passive: true });
}
function tone(freq, dur, type, vol, endFreq, delay = 0) {
  const ctx = ensureAudio();
  if (!ctx) return;
  const playNow = () => {
    try {
      const now = ctx.currentTime + delay;
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = type;
      osc.frequency.setValueAtTime(freq, now);
      if (endFreq) osc.frequency.exponentialRampToValueAtTime(endFreq, now + dur);
      gain.gain.setValueAtTime(0.0001, now);
      gain.gain.linearRampToValueAtTime(vol, now + 0.006);
      gain.gain.exponentialRampToValueAtTime(0.0001, now + dur);
      osc.connect(gain);
      gain.connect(audioOut || ctx.destination);
      osc.start(now);
      osc.stop(now + dur + 0.025);
    } catch {}
  };
  if (ctx.state === 'running') playNow();
  else if (ctx.resume) ctx.resume().then(playNow, () => {});
  else playNow();
}
function playStepSound() {
  if (!soundOn || !view) return;
  if (index === input.length) {
    if (view.Match) {
      tone(523.25, 0.17, 'triangle', 0.34, 0, 0);
      tone(783.99, 0.28, 'triangle', 0.32, 0, 0.085);
      tone(1046.5, 0.24, 'sine', 0.22, 0, 0.15);
    } else {
      tone(329.63, 0.18, 'triangle', 0.32, 293.66, 0);
      tone(220, 0.28, 'triangle', 0.32, 185, 0.095);
    }
    return;
  }
  const g = stage === 'AST' ? view.Min : graph();
  const states = g.Trace?.[index] || [];
  if (!states.length || g.Nodes[states[0]]?.Dead) {
    tone(240, 0.13, 'triangle', 0.32, 145);
  } else if (states.some((id) => g.Nodes[id].Accept)) {
    tone(660, 0.09, 'triangle', 0.28, 740);
  } else {
    const ratio = input.length ? index / input.length : 0;
    tone(440 + ratio * 140, 0.065, 'triangle', 0.24);
  }
}
function syncSoundBtn() {
  const btn = $('sound');
  btn.setAttribute('aria-pressed', String(soundOn));
  btn.title = btn.ariaLabel = soundOn ? 'Mute simulation sound' : 'Unmute simulation sound';
  btn.setAttribute('aria-label', btn.title);
  btn.replaceChildren(icon(soundOn ? 'volume' : 'mute'));
}
syncSoundBtn();
$('sound').onclick = () => {
  soundOn = !soundOn;
  try {
    localStorage.setItem('rex-sound', soundOn ? '1' : '0');
  } catch {}
  syncSoundBtn();
  if (soundOn) tone(560, 0.06, 'triangle', 0.24);
};
const graph = () => view[stage];
const isDFA = () => stage === 'Min' || stage === 'DFA';
function visible() {
  const g = graph(),
    ids = g.Nodes.map((_, i) => i).filter(
      (i) => !g.Nodes[i].Dead || showDead || g.Trace?.[index].includes(i),
    );
  const keep = new Set(ids);
  return { ids, edges: g.Edges.filter((e) => keep.has(e.To) && keep.has(e.From)) };
}
function el(tag, text) {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}
function inspect(id) {
  if (!view) return;
  stop();
  selection = selection === id ? null : id;
  render();
  if (selection !== null) reveal(id);
}
$('clear').onclick = () => inspect(selection);
function caption() {
  $('clear').hidden = selection === null;
  if (selection === null) {
    $('explain').textContent = explain[stage];
    return;
  }
  const g = graph(),
    n = g.Nodes[selection];
  let desc =
    n.Label +
    (n.Dead
      ? ' · Dead state'
      : n.Accept
        ? ' · Accepting'
        : selection === 0 && stage !== 'AST'
          ? ' · Start'
          : '');
  const next = g.Edges.filter((e) => e.From === selection);
  if (isDFA())
    desc +=
      ' · ' +
      (stage === 'Min' ? 'Original DFA' : 'NFA subset') +
      ' ' +
      (n.Members?.length ? '{' + n.Members.map((i) => 'q' + i).join(', ') + '}' : '∅');
  else if (stage === 'AST')
    desc += ' · ' + (next.length ? next.map((e) => g.Nodes[e.To].Label).join(' → ') : 'Leaf node');
  else
    desc +=
      ' · ' + (next.map((e) => e.Label + ' → q' + e.To).join('  /  ') || 'No outgoing transitions');
  $('explain').textContent = desc;
}
function table() {
  const g = graph(),
    { ids, edges } = visible(),
    tree = stage === 'AST';
  const grid = $('table');
  grid.replaceChildren();
  const symbols = [...new Set(edges.map((e) => e.Label))];
  const head = grid.createTHead().insertRow();
  for (const str of tree ? ['Node', 'Children'] : ['State', ...symbols]) head.append(el('th', str));
  const body = grid.createTBody();
  const rows = new Map();
  for (const e of edges) {
    if (!rows.has(e.From)) rows.set(e.From, new Map());
    const row = rows.get(e.From);
    if (!row.has(e.Label)) row.set(e.Label, []);
    row.get(e.Label).push(e);
  }
  const moved = g.Moves?.[index - 1] || [];
  for (const id of ids) {
    const n = g.Nodes[id],
      tr = body.insertRow();
    tr.dataset.id = id;
    const btn = el('button', n.Label);
    if (!tree) {
      if (id === 0) btn.prepend('→ ');
      if (n.Accept) btn.prepend(el('b', '* '));
      if (n.Dead) btn.append(' ∅');
    }
    btn.onclick = () => inspect(id);
    tr.insertCell().append(btn);
    for (const s of tree ? [''] : symbols) {
      const items = rows.get(id)?.get(s) || [];
      const cell = tr.insertCell();
      cell.textContent = items.map((e) => g.Nodes[e.To].Label).join(', ') || '–';
      cell.classList.toggle(
        'used',
        items.some((e) => moved.includes(e.id)),
      );
    }
  }
}
function simOutcome() {
  const g = stage === 'AST' ? view.Min : graph();
  const states = g.Trace?.[index] || [];
  if (index === input.length) return view.Match ? 'accepted' : 'rejected';
  if (!states.length || g.Nodes[states[0]]?.Dead) return 'dead';
  return 'live';
}
function status() {
  const g = stage === 'AST' ? view.Min : graph();
  const states = g.Trace[index];
  const outcome = simOutcome();
  $('workspace').dataset.outcome = outcome;
  $('position').textContent = 'Step ' + index + ' of ' + input.length;
  $('current').textContent = states.length ? states.map((id) => 'q' + id).join(', ') : '∅';
  $('bar').style.width = (input.length ? (100 * index) / input.length : 100) + '%';
  for (const [i, b] of [...$('tape').children].entries()) {
    b.classList.toggle('past', i < index);
    b.classList.toggle('cursor', i === index);
    b.setAttribute('aria-current', i === index ? 'step' : 'false');
  }
  const tape = $('tape'),
    here = tape.children[index] || tape.lastElementChild;
  if (
    here &&
    (here.offsetLeft + here.offsetWidth > tape.scrollLeft + tape.clientWidth ||
      here.offsetLeft < tape.scrollLeft)
  )
    tape.scrollLeft = here.offsetLeft - 60;
  $('prev').disabled = $('reset').disabled = index === 0 && !timer;
  $('next').disabled = index >= input.length;
  $('play').disabled = !input.length;
  const msg =
    outcome === 'accepted'
      ? 'Accepted · Full string matched'
      : outcome === 'rejected'
        ? 'Rejected · No full match'
        : stage === 'AST'
          ? 'Playback follows the minimized DFA.'
          : !states.length
            ? 'No active states remain.'
            : g.Nodes[states[0]]?.Dead
              ? 'Dead state · No path to acceptance.'
              : states.some((id) => g.Nodes[id].Accept)
                ? 'Accepting state · Input remains.'
                : !index
                  ? 'Ready to read the first character.'
                  : 'Read ' + JSON.stringify(input[index - 1]) + ' · Next ' + JSON.stringify(input[index]);
  const st = $('status');
  st.className = outcome === 'accepted' ? 'ok' : outcome === 'rejected' || outcome === 'dead' ? 'bad' : '';
  if (outcome === 'accepted') st.replaceChildren(icon('check'), msg);
  else if (outcome === 'rejected' || outcome === 'dead') st.replaceChildren(icon('x'), msg);
  else st.textContent = msg;
  const badge = $('result');
  if (index === input.length) {
    badge.className = view.Match ? '' : 'bad';
    badge.replaceChildren(
      icon(view.Match ? 'check' : 'x'),
      view.Match ? 'Full match' : 'No match',
    );
  } else {
    badge.className = 'pending';
    badge.textContent = index === 0 ? 'Ready' : 'Step ' + index + '/' + input.length;
  }
}
function render(redraw = false) {
  if (!view) return;
  if (redraw) {
    document
      .querySelectorAll('[data-stage]')
      .forEach((b) => b.setAttribute('aria-pressed', b.dataset.stage === stage));
    $('tableTitle').replaceChildren(icon('table'), stage === 'AST' ? 'Syntax tree' : 'Transition table');
    $('dead').hidden = !isDFA() || !graph().Nodes.some((n) => n.Dead);
    draw();
    table();
  }
  paint();
  caption();
  status();
  const g = graph();
  if (isDFA()) {
    const atDead = g.Nodes[g.Trace[index][0]].Dead;
    $('dead').setAttribute('aria-pressed', String(showDead || atDead));
    $('dead').disabled = atDead;
    $('dead').title = atDead
      ? 'The current state stays visible'
      : 'Show dead state and hidden transitions';
  }
  const moves = g.Moves?.[index - 1] || [];
  const cols = [...$('table').tHead.rows[0].cells].map((th) => th.textContent);
  for (const tr of $('table').tBodies[0].rows) {
    const id = Number(tr.dataset.id);
    tr.classList.toggle('chosen', selection === id);
    tr.classList.toggle('active', !!g.Trace?.[index].includes(id));
    for (const cell of tr.cells)
      cell.classList.toggle(
        'used',
        cell.cellIndex > 0 &&
          moves.some((i) => g.Edges[i].From === id && g.Edges[i].Label === cols[cell.cellIndex]),
      );
  }
}
function step(value, silent = false) {
  if (!view || dirty) return;
  const prev = index;
  const ids = visible().ids;
  selection = null;
  index = Math.max(0, Math.min(value, input.length));
  render(ids.length !== visible().ids.length);
  if (!silent && index !== prev) playStepSound();
  const active = graph().Trace?.[index];
  if (active?.length === 1) {
    reveal(active[0]);
    const row = $('table').querySelector('tr.active'),
      box = $('table').parentElement;
    if (
      row &&
      (row.offsetTop < box.scrollTop + 38 ||
        row.offsetTop + row.clientHeight > box.scrollTop + box.clientHeight)
    )
      box.scrollTop = row.offsetTop - 38;
  }
  if (index === input.length) stop();
}
function stop() {
  clearInterval(timer);
  timer = null;
  $('play').replaceChildren(icon('play'), 'Play');
}
function play() {
  if (!view || dirty || !input.length) return;
  if (timer) {
    stop();
    status();
    return;
  }
  ensureAudio();
  if (index === input.length) step(0, true);
  $('play').replaceChildren(icon('pause'), 'Pause');
  timer = setInterval(() => step(index + 1), 900 / parseFloat($('speed').value));
  status();
}
$('play').onclick = play;
$('speed').onchange = () => {
  if (timer) {
    stop();
    play();
  }
};
for (const [name, delta] of [
  ['prev', -1],
  ['next', 1],
  ['reset', -Infinity],
])
  $(name).onclick = () => {
    stop();
    step(index + delta);
  };
$('dead').onclick = () => {
  showDead = !showDead;
  selection = null;
  render(true);
};
document.querySelectorAll('[data-stage]').forEach(
  (b) =>
    (b.onclick = () => {
      if (!view) return;
      stop();
      stage = b.dataset.stage;
      selection = null;
      render(true);
    }),
);
$('full').onclick = () => {
  const on = $('canvas').classList.toggle('expanded');
  $('full').title = on ? 'Exit expanded view' : 'Expand diagram';
  $('full').setAttribute('aria-label', $('full').title);
};
window.addEventListener('keydown', (e) => {
  if ($('modal').open || e.ctrlKey || e.altKey || e.metaKey || e.defaultPrevented) return;
  if (e.key === 'Escape' && $('canvas').classList.contains('expanded')) {
    $('full').click();
    return;
  }
  if (e.target.closest('input,textarea,select,button,a,[role=button]')) return;
  const name = { ' ': 'play', ArrowLeft: 'prev', ArrowRight: 'next' }[e.key];
  if (name) {
    e.preventDefault();
    $(name).click();
  }
});
function dialog(title) {
  stop();
  $('modalTitle').textContent = title;
  $('content').replaceChildren();
  $('modal').showModal();
}
$('examples').onclick = () => {
  dialog('Try an example');
  for (const [name, pattern, str] of presets) {
    const button = el('button', name);
    button.append(el('code', pattern));
    button.onclick = () => {
      $('modal').close();
      $('pattern').value = pattern;
      $('input').value = str;
      stage = 'Min';
      showDead = false;
      compile();
    };
    $('content').append(button);
  }
};
const guides = {
  en: {
    title: 'How rex works',
    sections: [
      [
        '1. Enter a pattern',
        'Use | for alternatives, () for groups, * for zero or more, + for one or more (Kleene plus) and ? for optional. Unlike textbooks that write + for union, rex always requires | for OR—so (0+1) matches one or more 0s followed by 1, and (0*+1) is a syntax error. A dot matches one rune except newline. Use a backslash to escape punctuation such as a literal dot.',
      ],
      [
        '2. Compare stages',
        'AST shows the parse tree. NFA follows all paths, including ε transitions that consume nothing. DFA turns each set into a state. Minimization merges states that accept the same continuations.',
      ],
      [
        '3. Follow the input',
        'Press Play or step with the arrow keys. Select a character to jump to that step. A double ring marks an accepting state. The match badge checks the entire string.',
      ],
      [
        '4. Inspect the graph',
        'Select a state or table row to inspect its origin. Drag to pan, scroll to zoom or focus the graph and use the arrow keys. OTHER excludes literal symbols and newline. Internally the DFA is fully defined (including newline, OTHER, and the dead state), though dead states stay hidden until reached or toggled with Dead state.',
      ],
      [
        'Local execution',
        'Your browser runs rex in a WebAssembly worker. The demo accepts 64 pattern and 128 input runes. Large graphs switch to a table. No inputs are uploaded.',
      ],
    ],
  },
  id: {
    title: 'Cara kerja rex',
    sections: [
      [
        '1. Masukkan pola',
        'Gunakan | untuk alternatif, () untuk pengelompokan, * untuk nol atau lebih, + untuk satu atau lebih (Kleene plus), dan ? untuk opsional. Berbeda dari beberapa slide/buku yang memakai + sebagai Union (ATAU), di rex Union wajib memakai |—jadi (0+1) berarti satu atau lebih 0 diikuti 1, sedangkan (0*+1) adalah syntax error. Titik (.) cocok dengan satu karakter (rune) selain baris baru. Gunakan backslash (\\) untuk men-escape tanda baca, misalnya titik literal.',
      ],
      [
        '2. Bandingkan tahap',
        'AST menampilkan pohon parse. NFA menelusuri semua jalur, termasuk transisi ε yang tidak membaca karakter. DFA mengubah tiap himpunan state menjadi satu state. Minimisasi menggabungkan state yang menerima kelanjutan yang sama.',
      ],
      [
        '3. Ikuti input',
        'Tekan Play atau geser langkah dengan tombol panah. Pilih karakter pada pita input untuk melompat ke langkah tersebut. Lingkaran ganda menandai state penerima. Lencana hasil memeriksa seluruh string.',
      ],
      [
        '4. Periksa graf',
        'Pilih state atau baris tabel untuk melihat asalnya. Seret untuk menggeser, scroll untuk zoom, atau fokuskan graf lalu pakai tombol panah. OTHER mencakup semua karakter selain simbol literal dalam pola dan baris baru. Secara internal DFA bersifat fully defined (termasuk baris baru, OTHER, dan dead state), tetapi dead state disembunyikan sampai dicapai atau toggle Dead state dinyalakan.',
      ],
      [
        'Eksekusi lokal',
        'Browser menjalankan rex di dalam worker WebAssembly. Demo ini menerima hingga 64 rune untuk pola dan 128 rune untuk input. Graf besar otomatis beralih ke tabel. Tidak ada input yang diunggah.',
      ],
    ],
  },
};
let guideLang = 'en';
try {
  const saved = localStorage.getItem('rex-guide-lang');
  if (saved && guides[saved]) guideLang = saved;
} catch {}
$('guide').onclick = () => {
  dialog(guides[guideLang].title);
  const switcher = document.createElement('div');
  switcher.className = 'lang-switch';
  switcher.setAttribute('role', 'group');
  switcher.setAttribute('aria-label', 'Guide language');
  const body = document.createElement('div');
  body.className = 'guide-body';
  const buttons = {};
  const setLang = (lang) => {
    guideLang = guides[lang] ? lang : 'en';
    try {
      localStorage.setItem('rex-guide-lang', guideLang);
    } catch {}
    const g = guides[guideLang];
    $('modalTitle').textContent = g.title;
    for (const code in buttons) buttons[code].setAttribute('aria-pressed', String(guideLang === code));
    body.lang = guideLang;
    body.replaceChildren();
    for (const [title, text] of g.sections) body.append(el('strong', title), el('p', text));
  };
  for (const [code, label] of [
    ['en', 'EN · English'],
    ['id', 'ID · Indonesia'],
  ]) {
    const btn = el('button', label);
    btn.type = 'button';
    btn.onclick = () => setLang(code);
    buttons[code] = btn;
    switcher.append(btn);
  }
  $('content').replaceChildren(switcher, body);
  setLang(guideLang);
};
$('close').onclick = () => $('modal').close();
$('modal').onclick = (e) => {
  if (e.target === $('modal')) $('modal').close();
};
const url = URL.createObjectURL(new Blob([workerSource], { type: 'text/javascript' }));
let workerReady = false,
  workerBusy = false,
  reqSeq = 0,
  activeReqId = 0,
  pendingReq = null;
function killEngine() {
  clearTimeout(timeout);
  worker?.terminate();
  worker = null;
  workerReady = false;
  workerBusy = false;
  pendingReq = null;
}
function sampleChar(label, otherChar) {
  if (label === 'OTHER') return otherChar;
  if (label === '␣') return ' ';
  if (label === '\\n') return '\n';
  if (label === '\\t') return '\t';
  if (label === '\\r') return '\r';
  const m = /^U\+([0-9A-F]+)$/.exec(label);
  if (m) return String.fromCodePoint(parseInt(m[1], 16));
  return label;
}
function suggestSamples(g, current) {
  const used = new Set(g.Edges.map((e) => e.Label));
  const candidates = ['x', 'z', 'c', 'k', 'a', 'b', '1', '9', 'q', 'm', 'p', '@'];
  const otherChar = candidates.find((ch) => !used.has(ch)) || '#';
  const adj = g.Nodes.map(() => []);
  for (const e of g.Edges) {
    const ch = sampleChar(e.Label, otherChar);
    const isCtrl = e.Label === '\\n' || e.Label === '\\r' || e.Label === '\\t' || e.Label.startsWith('U+');
    const isOther = e.Label === 'OTHER';
    const isDead = !!g.Nodes[e.To]?.Dead;
    const rank = (isCtrl ? 8 : 0) + (isDead ? 4 : 0) + (isOther ? 2 : 0);
    adj[e.From].push({ to: e.To, ch, rank });
  }
  for (const list of adj) list.sort((a, b) => a.rank - b.rank);
  const accept = [],
    rejectLive = [],
    rejectDead = [];
  const seen = new Set();
  const queue = [{ s: 0, str: '' }];
  let qi = 0;
  while (qi < queue.length && qi < 700) {
    const { s, str } = queue[qi++];
    if (accept.length >= 3 && rejectLive.length >= 1 && rejectDead.length >= 1) break;
    if (str !== current && !seen.has(str)) {
      seen.add(str);
      if (g.Nodes[s].Accept) {
        if (accept.length < 3) accept.push({ str, ok: true });
      } else if (g.Nodes[s].Dead) {
        if (rejectDead.length < 2 && str.length > 0) rejectDead.push({ str, ok: false });
      } else {
        if (rejectLive.length < 2 && str.length > 0) rejectLive.push({ str, ok: false });
      }
    }
    if (str.length >= 10 || g.Nodes[s].Dead) continue;
    for (const edge of adj[s]) {
      queue.push({ s: edge.to, str: str + edge.ch });
    }
  }
  const rejects = [...rejectLive.slice(0, 1), ...rejectDead.slice(0, 1)];
  if (rejects.length < 2) {
    for (const r of [...rejectLive.slice(1), ...rejectDead.slice(1)]) {
      if (rejects.length < 2) rejects.push(r);
    }
  }
  return [...accept, ...rejects];
}
function renderSamples() {
  const box = $('samples');
  if (!view?.Min?.Nodes?.length) {
    box.hidden = true;
    return;
  }
  const items = suggestSamples(view.Min, $('input').value);
  box.replaceChildren();
  if (!items.length) {
    box.hidden = true;
    return;
  }
  const lbl = el('span', 'Try:');
  lbl.className = 'label';
  box.append(lbl);
  for (const item of items) {
    const pretty = item.str === '' ? 'ε' : item.str.replace(/ /g, '␣').replace(/\n/g, '↵');
    const b = el('button', pretty);
    b.type = 'button';
    b.className = item.ok ? 'ok' : 'bad';
    b.title = (item.ok ? 'Matching sample: ' : 'Rejected sample: ') + (item.str === '' ? 'empty string' : JSON.stringify(item.str));
    b.prepend(icon(item.ok ? 'check' : 'x'));
    b.onclick = () => {
      $('input').value = item.str;
      compile();
    };
    box.append(b);
  }
  box.hidden = false;
}
function fail(message, fatal = false) {
  if (fatal || workerReady) clearTimeout(timeout);
  if (workerReady) workerBusy = false;
  pendingReq = null;
  if (fatal) killEngine();
  $('error').hidden = false;
  $('error').textContent = message;
  $('result').textContent = 'Error';
  $('result').className = 'bad';
  $('workspace').hidden = true;
  $('samples').hidden = true;
  $('run').disabled = false;
}
function dispatch(req) {
  clearTimeout(timeout);
  workerBusy = true;
  timeout = setTimeout(
    () => fail('Compilation timed out. Try a smaller pattern.', true),
    8000,
  );
  worker.postMessage(req);
}
function startEngine() {
  const w = (worker = new Worker(url));
  workerReady = false;
  workerBusy = false;
  timeout = setTimeout(
    () => fail('Engine startup timed out. Reload the page to try again.', true),
    15000,
  );
  w.onerror = () => {
    if (worker === w)
      fail('The local WebAssembly worker could not start. Try a current browser.', true);
  };
  w.onmessage = ({ data }) => {
    if (worker !== w) return;
    if (data === 'ready') {
      clearTimeout(timeout);
      workerReady = true;
      if (pendingReq) {
        const req = pendingReq;
        pendingReq = null;
        if (req.id === activeReqId) dispatch(req);
      }
      return;
    }
    clearTimeout(timeout);
    workerBusy = false;
    if (data.id && data.id !== activeReqId) return;
    if (data.error) {
      fail(data.error, true);
      return;
    }
    const res = data.res;
    if (!res || res.error) {
      fail(res?.error || 'Unexpected engine response.', false);
      return;
    }
    view = res;
    for (const g of [view.AST, view.NFA, view.DFA, view.Min]) {
      g.Edges ??= [];
      g.Edges.forEach((e, i) => (e.id = i));
    }
    input = Array.from(pendingInput);
    index = 0;
    selection = null;
    dirty = false;
    $('workspace').hidden = false;
    $('workspace').inert = false;
    $('run').disabled = false;
    $('tape').replaceChildren();
    if (!input.length) $('tape').append(el('span', 'ε · Empty string'));
    input.forEach((ch, i) => {
      const b = el('button', ch === ' ' ? '␣' : ch === '\n' ? '↵' : ch);
      b.title =
        'Step ' + (i + 1) + ' · U+' + ch.codePointAt(0).toString(16).padStart(4, '0').toUpperCase();
      b.setAttribute('aria-label', b.title);
      b.onclick = () => {
        stop();
        step(i + 1);
      };
      $('tape').append(b);
    });
    render(true);
    renderSamples();
  };
  w.postMessage($('binary').textContent);
}
let pendingInput = '';
function compile() {
  stop();
  const pattern = $('pattern').value,
    str = $('input').value;
  if (Array.from(pattern).length > 64 || Array.from(str).length > 128) {
    fail('Use up to 64 characters in the pattern and 128 in the test string.', false);
    return;
  }
  $('error').hidden = true;
  $('workspace').inert = true;
  dirty = true;
  $('result').textContent = workerReady ? 'Building…' : 'Loading…';
  $('result').className = 'pending';
  $('run').disabled = true;
  const req = { id: ++reqSeq, pattern, input: str };
  activeReqId = req.id;
  pendingInput = str;
  if (!worker) {
    pendingReq = req;
    startEngine();
  } else if (!workerReady) {
    pendingReq = req;
  } else if (workerBusy) {
    killEngine();
    pendingReq = req;
    startEngine();
  } else {
    dispatch(req);
  }
}
$('editor').onsubmit = (e) => {
  e.preventDefault();
  compile();
};
for (const id of ['pattern', 'input']) {
  $(id).oninput = () => {
    stop();
    activeReqId = ++reqSeq;
    pendingReq = null;
    dirty = true;
    if (id === 'pattern') $('samples').hidden = true;
    $('error').hidden = true;
    $('run').disabled = false;
    $('workspace').inert = true;
    $('result').className = 'pending';
    $('result').textContent = 'Edited';
  };
  $(id).onkeydown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      compile();
    }
  };
}
compile();
