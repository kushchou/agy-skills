(function () {
  'use strict';
  var A = window.AGY, LIMIT = A.LIMIT, FULL = 25000;
  var $ = function (id) { return document.getElementById(id); };
  var reg = A.build('/home/sample', '/home/sample/project');
  var calm = matchMedia('(prefers-reduced-motion: reduce)');
  var num = function (n) { return n.toLocaleString('en-US'); };
  var start = function () { return { plugins: { 'sample-mobile': false }, skills: {}, rules: { 'house-style.md': false } }; };
  var state = start();

  /* ---------- modules and blocks ---------- */
  var mods = [], blocks = [];
  function addMod(group, key, sec, label, note, leaves) {
    var m = { group: group, key: key, sec: sec, label: label, leaves: leaves, blocks: [], cap: 0 };
    leaves.forEach(function (l) {
      m.cap += l.tokens; if (l.kind !== 'rule' || !l.plugin) m.own = (m.own || 0) + l.tokens;
      if (l.tokens) { var b = { l: l, m: m, ch: l.kind === 'rule' ? 1 : 0, w: l.tokens, x: 0, y: 0, h: 0, in: false }; m.blocks.push(b); blocks.push(b); }
    });
    var el = document.createElement('div');
    el.className = 'mod';
    el.innerHTML = '<button type="button" role="switch"><span class="nm"></span><span class="slot"></span><span class="m"><span class="sw"></span><span class="t"></span><span class="n"></span></span></button><button type="button" class="back" hidden></button>';
    m.el = el; m.btn = el.firstChild; m.slot = el.querySelector('.slot'); m.back = el.lastChild;
    el.querySelector('.nm').textContent = label;
    m.note = note; m.tEl = el.querySelector('.t'); m.nEl = el.querySelector('.n');
    if (!m.cap) m.slot.classList.add('zero');
    m.btn.addEventListener('click', function () { set(sec, key, !A.on(state[sec], key)); });
    m.back.addEventListener('click', function () { leaves.forEach(function (l) { delete state.skills[l.name]; }); update(); m.btn.focus(); });
    m.btn.addEventListener('pointerenter', function (e) { if (e.pointerType === 'mouse') { focusMod = m; kick(); } });
    m.btn.addEventListener('pointerleave', function () { focusMod = null; kick(); });
    document.querySelector('[data-g=' + group + '] .mods').appendChild(el);
    m.fin = mods.length % 6; mods.push(m);
  }
  reg.plugins.forEach(function (p) {
    var note = p.id === 'sample-review' ? '12 items' : p.skills.length + ' skills' + (p.agents.length ? ', ' + p.agents.length + ' subagents' : '');
    p.rules.forEach(function (r) { note += ', 1 rule'; });
    addMod('plugins', p.id, 'plugins', p.id, note, p.skills.concat(p.agents, p.rules));
  });
  reg.rules.slice().sort(function (a, b) { return !a.tokens - !b.tokens; }).forEach(function (r) { addMod('rules', r.name, 'rules', r.name, r.trigger.replace('always_on', r.body > A.RULE_CAP ? 'always on, capped' : 'always on'), [r]); });
  reg.skills.forEach(function (k) { addMod('skills', k.name, 'skills', k.name, k.manual ? 'manual' : 'tokens', [k]); });

  function loaded(b) {
    var l = b.l;
    if (b.m.sec === 'plugins') return A.on(state.plugins, b.m.key) && (l.kind !== 'skill' || A.on(state.skills, l.name));
    return A.on(state[b.m.sec], b.m.key);
  }
  function set(sec, key, v) { if (v) delete state[sec][key]; else state[sec][key] = false; update(); }
  function eject(l) {
    // the program cannot switch off a subagent or rule on its own when a plugin owns it
    if (l.plugin && l.kind !== 'skill') set('plugins', l.plugin, false);
    else set(l.kind === 'rule' ? 'rules' : 'skills', l.name, false);
  }

  /* ---------- geometry ---------- */
  var gauge = $('gauge'), rack = $('rack'), chC = $('chC'), chR = $('chR'), scale = $('scale'), inst = $('inst');
  var G = $('cvG'), R = $('cvR'), gx = G.getContext('2d'), rx = R.getContext('2d');
  var W, k, gh, chY = [0, 0], chH, dpr, small, padT, order = [[], []];

  function size(c, w, h) { c.width = Math.round(w * dpr); c.height = Math.round(h * dpr); c.style.width = w + 'px'; c.style.height = h + 'px'; }
  function layout() {
    small = innerWidth <= 620;
    dpr = Math.min(2, devicePixelRatio || 1);
    W = chC.offsetWidth; k = W / FULL; chH = chC.offsetHeight;
    padT = small ? 8 : 0;
    
    mods.forEach(function (m) {
      var s = m.cap * k;
      m.el.style.setProperty('--s', Math.ceil(s) + 'px');
      m.el.style.setProperty('--w', Math.max(m.sec === 'plugins' ? (innerWidth > 1429 ? 139 : 118) : m.sec === 'skills' ? 118 : 88, Math.ceil(s)) + 'px');
      m.el.classList.toggle('tight', innerWidth > 1240 && innerWidth < 1430 && m.sec === 'plugins' && s < 137);
    });
    gh = rack.offsetTop - gauge.offsetTop - padT; if (small) gh = gauge.offsetHeight - padT;
    chY = [chC.offsetTop - padT, chR.offsetTop - padT];
    size(G, W, gh); size(R, W, rack.offsetHeight);
    var rr = rack.getBoundingClientRect();
    mods.forEach(function (m) {
      var q = m.slot.getBoundingClientRect(), x = q.left - rr.left;
      m.y = q.top - rr.top; m.h = q.height;
      m.blocks.slice().sort(function (a, b) { return A.rank(b.l, a.l); }).forEach(function (b) { b.sx = x; x += b.w * k; });
    });
    ticks(); target(true); draw();
  }

  /* scale: drawn once per layout on its own canvas */
  var tk = document.createElement('canvas'); tk.style.cssText = 'position:absolute;inset:0';
  scale.appendChild(tk);
  [0, 5000, 10000, 15000, 20000, 25000].forEach(function (v) { var s = document.createElement('span'); s.textContent = num(v); s.style.left = v / FULL * 100 + '%'; if (v === LIMIT) s.className = 'at'; else if (v === 5000 || v === 15000) s.className = 'odd'; scale.appendChild(s); });
  scale.appendChild(tk); // keeps span:first-child and the last label where the stylesheet expects them
  scale.querySelector('span:last-of-type').style.transform = 'translateX(-100%)';
  function ticks() {
    var h = scale.offsetHeight, c; size(tk, W, h); c = tk.getContext('2d'); c.scale(dpr, dpr);
    var step = small ? 1000 : 200;
    for (var v = 0; v <= FULL; v += step) {
      var big = v % 5000 === 0, mid = v % 1000 === 0, l = big ? (small ? 6 : 10) : mid ? (small ? 4 : 7) : 4;
      var x = Math.min(W - 1, Math.round(v * k));
      c.fillStyle = v > LIMIT ? '#ff6a4d' : big || mid ? '#ece6cf' : '#8d8974';
      c.fillRect(x, 2, 1, l); c.fillRect(x, h - 2 - l, 1, l);
    }
  }

  /* ---------- motion ---------- */
  function target(jump) {
    order = [[], []];
    blocks.forEach(function (b) { b.in = loaded(b); if (b.in) order[b.ch].push(b); });
    order.forEach(function (list) {
      list.sort(function (a, b) { return A.rank(b.l, a.l); }); // smallest first, so the first named sits last
      var t = 0;
      list.forEach(function (b, i) { b.tx = t * k; t += b.w; b.end = t; b.over = t > LIMIT; b.i = i; });
    });
    var now = performance.now();
    mods.forEach(function (m) { m.blocks.forEach(function (b, i) { b.mi = i; }); });
    blocks.forEach(function (b) {
      var x = b.in ? b.tx : b.sx, y = b.in ? chY[b.ch] + 3 : gh + b.m.y + 3, h = (b.in ? chH : b.m.h) - 6;
      if (!b.in) b.over = false;
      if (jump || calm.matches) { b.x = b.x1 = x; b.y = b.y1 = y; b.h = b.h1 = h; b.t0 = 0; return; }
      if (b.x1 === x && b.y1 === y) return;
      var fly = b.y1 !== y;
      b.x0 = b.x; b.y0 = b.y; b.h0 = b.h; b.x1 = x; b.y1 = y; b.h1 = h;
      b.t0 = now + (fly ? Math.min(150, b.mi * 5) : 0); b.d = fly ? 330 : 260; b.fly = fly;
    });
  }
  function ease(t) { return 1 - Math.pow(1 - t, 3); }
  var raf = 0, focusMod = null, pick = null, onG = true, onR = true, frames = 0;
  function kick() { if (!raf) raf = requestAnimationFrame(frame); }
  function frame(now) {
    raf = 0; var live = false; frames++;
    blocks.forEach(function (b) {
      if (!b.t0) return;
      var t = (now - b.t0) / b.d;
      if (t < 0) { live = true; return; }
      if (t >= 1) { b.x = b.x1; b.y = b.y1; b.h = b.h1; b.t0 = 0; b.fly = false; return; }
      var e = ease(t); live = true;
      b.x = b.x0 + (b.x1 - b.x0) * e; b.y = b.y0 + (b.y1 - b.y0) * e; b.h = b.h0 + (b.h1 - b.h0) * e;
    });
    draw(); if (live) kick();
  }

  /* ---------- drawing ---------- */
  var FIN = [['#f1f1e8', '#cfd0c5', '#96988b'], ['#ebece6', '#c3c6bf', '#898c84'], ['#f3efe2', '#d3cebc', '#9c9784'], ['#e4e6df', '#b8bab1', '#7f8278'], ['#eef0ea', '#cacdc6', '#8f938b'], ['#f0ece2', '#c9c4b4', '#928d7b']];
  var RED = ['#ff9a80', '#ee5a3e', '#a93220'];
  function grad(c, h, s) { var g = c.createLinearGradient(0, 0, 0, h); g.addColorStop(0, s[0]); g.addColorStop(.16, s[1]); g.addColorStop(.72, s[1]); g.addColorStop(1, s[2]); return g; }
  function paint(c, oy, H) {
    c.setTransform(dpr, 0, 0, dpr, 0, 0); c.clearRect(0, 0, W, H);
    var cache = {}, lit = [0, 0]; if (focusMod) focusMod.blocks.forEach(function (b) { if (b.in) lit[b.ch] = 1; });
    function one(b) {
      var y = b.y - oy, w = b.w * k, h = b.h;
      if (y > H || y + h < 0) return;
      // whole device pixels keep the joins between blocks crisp
      var x0 = Math.round(b.x * dpr) / dpr, x1 = Math.max(x0 + 1 / dpr, Math.round((b.x + w) * dpr) / dpr); w = x1 - x0;
      var fi = b.over ? 'r' : b.m.fin, key = fi + '|' + Math.round(h);
      var dim = b.in && !b.fly && ((focusMod && focusMod !== b.m && lit[b.ch]) || (pick && pick !== b && pick.ch === b.ch));
      c.globalAlpha = dim ? .4 : 1;
      c.setTransform(dpr, 0, 0, dpr, x0 * dpr, y * dpr);
      c.fillStyle = cache[key] || (cache[key] = grad(c, h, b.over ? RED : FIN[fi]));
      var gap = w > 4 ? 1 : w > 1.6 ? .5 : 0;
      c.fillRect(0, 0, w - gap, h);
      if (w > 4) { c.fillStyle = '#ffffff66'; c.fillRect(0, 1, 1, h - 2); c.fillStyle = '#00000030'; c.fillRect(w - gap - 1, 1, 1, h - 2); }
      if (w > 70 && h > 26) {
        c.globalAlpha = 1; c.fillStyle = dim ? '#ece6cf' : b.over ? '#200803' : '#22231a'; c.font = (small ? 11 : 13) + 'px "Red Hat Mono", Menlo, monospace'; c.textBaseline = 'middle';
        var name = b.l.plugin ? b.l.name : b.l.label, tw = c.measureText(name).width;
        if (tw < w - 14) c.fillText(name, 8, h / 2 + 1);
      }
    }
    // in the rack, an empty slot keeps the outline of every block that belongs in it
    if (oy) blocks.forEach(function (b) {
      var x0 = Math.round(b.sx * dpr) / dpr, x1 = Math.round((b.sx + b.w * k) * dpr) / dpr, w = Math.max(1 / dpr, x1 - x0 - (b.w * k > 4 ? 1 : .5));
      c.fillStyle = '#ece6cf16'; c.fillRect(x0, b.m.y + 3, w, b.m.h - 6);
    });
    blocks.forEach(function (b) { if (!b.fly) one(b); });
    blocks.forEach(function (b) { if (b.fly) one(b); });
    c.globalAlpha = 1;
  }
  function draw() { if (onG) paint(gx, 0, gh); if (onR) paint(rx, gh, R.height / dpr); }

  /* ---------- readings ---------- */
  function reading(box, mini, first, used, ranked, list) {
    var over = used > LIMIT, n = list.filter(function (b) { return b.over; }).length;
    box.classList.toggle('over', over); mini.classList.toggle('over', over);
    box.querySelector('.big').textContent = num(used);
    var text = over ? num(used - LIMIT) + ' over 20,000' : used === LIMIT ? 'exactly at 20,000' : num(LIMIT - used) + ' left of 20,000';
    box.querySelector('.state').textContent = text;
    mini.textContent = num(used) + ' used, ' + text.replace(' of 20,000', '').replace(' 20,000', '');
    var isR = box.id === 'readR';
    box.querySelector('.hd').textContent = !ranked.length ? 'Nothing loaded' : over ? (n === 1 ? '1 does not fit' : n + ' do not fit, largest first') : isR ? 'Largest rules' : 'Most at risk of eviction';
    first.classList.toggle('over', over);
    first.textContent = !ranked.length ? 'Nothing loaded' : (over ? n + (n === 1 ? ' does' : ' do') + ' not fit: ' : isR ? 'Largest: ' : 'At risk first: ') + ranked[0].label;
    var ol = box.querySelector('ol'); ol.textContent = '';
    ranked.slice(0, 3).forEach(function (l, i) {
      var li = document.createElement('li'), bt = document.createElement('button'), a = document.createElement('span'), z = document.createElement('span');
      if (over && i < n) li.className = 'out1'; bt.type = 'button'; a.textContent = l.label; z.textContent = num(l.tokens); bt.append(a, z);
      var whole = l.plugin && l.kind !== 'skill';
      bt.title = whole ? 'Switch off the plugin ' + l.plugin : 'Switch off ' + l.label;
      bt.setAttribute('aria-label', bt.title + ', ' + num(l.tokens) + ' tokens');
      bt.addEventListener('click', function () { eject(l); var q = ol.children[Math.min(i, ol.children.length - 1)]; if (q) q.firstChild.focus({ preventScroll: true }); });
      li.appendChild(bt); ol.appendChild(li);
    });
    return text;
  }
  function aria(el, list, i) {
    el.setAttribute('aria-valuemin', list.length ? 1 : 0);
    el.setAttribute('aria-valuemax', list.length); el.setAttribute('aria-valuenow', i === undefined ? list.length : i + 1);
    var b = list[i === undefined ? list.length - 1 : i];
    el.setAttribute('aria-valuetext', b ? b.l.label + ', ' + num(b.w) + ' tokens' + (b.over ? ', does not fit' : '') : 'Empty');
  }
  function update() {
    hide(); target(false);
    var s = A.summarize(reg, state);
    var a = reading($('readC'), $('miniC'), $('firstC'), s.customUsed, s.custom, order[0]), b = reading($('readR'), $('miniR'), $('firstR'), s.rulesUsed, s.rules, order[1]);
    $('live').textContent = 'Customizations ' + num(s.customUsed) + ', ' + a + '. Rules ' + num(s.rulesUsed) + ', ' + b + '.';
    aria(chC, order[0]); aria(chR, order[1]);
    mods.forEach(function (m) {
      var on = A.on(state[m.sec], m.key), off = m.sec === 'plugins' ? m.leaves.filter(function (l) { return l.kind === 'skill' && !A.on(state.skills, l.name); }).length : 0;
      m.btn.setAttribute('aria-checked', on);
      var own = m.own, nt = m.note.split(', ');
      if (off) {
        own = 0; m.leaves.forEach(function (l) { if (l.kind === 'subagent' || l.kind === 'skill' && A.on(state.skills, l.name)) own += l.tokens; });
        var all = m.leaves.filter(function (l) { return l.kind === 'skill'; }).length; nt = [all - off + ' of ' + all + ' skills on'];
      }
      m.tEl.textContent = num(own); m.nEl.textContent = nt[0];
      if (nt[1]) { var ex = document.createElement('span'); ex.className = 'ex'; ex.textContent = ', ' + nt.slice(1).join(', '); m.nEl.append(ex); }
      m.btn.setAttribute('aria-label', m.label + ', ' + num(own) + ' tokens' + (nt[0] === 'tokens' ? '' : ', ' + nt.join(', ')));
      m.back.hidden = !off; m.nEl.hidden = !!off;
      m.back.textContent = 'Restore'; m.back.setAttribute('aria-label', 'Restore ' + off + (off === 1 ? ' skill' : ' skills') + ' in ' + m.label);
      if (off) m.back.style.left = m.tEl.offsetLeft + m.tEl.offsetWidth + 7 + 'px';
    });
    print();
    kick();
  }

  /* ---------- printout ---------- */
  var cmd = 'status', out = $('out');
  var NOTE = {
    status: 'The program shows two budgets because Antigravity keeps them apart: a large rule does not use up room meant for skills.',
    lint: 'lint reports files that Antigravity would cut short, drop or ignore without telling you, and warns when a budget is over.',
    plugins: 'A plugin’s figure adds up its skills and subagents. Its rules count towards the other budget, so they are listed with the rules.',
    skills: 'This lists skills installed on their own, not the ones inside plugins. A manual skill costs nothing while idle.',
    rules: 'An always-on rule costs its whole body. A glob rule costs only its path and description, and a manual one costs nothing.',
    subagents: 'A subagent costs its name, path and description. One that belongs to a plugin goes on and off with that plugin.'
  };
  function print() {
    var t = cmd === 'status' ? A.status(reg, state) : cmd === 'lint' ? A.lintText(reg, state) : A.list(reg, state, cmd);
    out.className = 'out' + (cmd === 'status' || cmd === 'lint' ? '' : ' tbl'); out.textContent = '';
    t.split('\n').forEach(function (l) {
      var d = document.createElement('div'), m = l.match(/^(.*?)\[([█░]{20})\](.*)$/);
      var h = l.match(/^(\s*[A-Z][\w ]*:\s+)/); d.style.setProperty('--h', (cmd === 'status' && h ? innerWidth > 620 ? h[1].length : /^  Top/.test(l) ? 3 : /^  /.test(l) ? h[1].length : 4 : cmd === 'lint' ? 8 : 0) + 'ch');
      if (m) {
        var bar = document.createElement('span'), f = m[2].replace(/░/g, '').length; bar.className = 'bar'; bar.style.setProperty('--f', f * 5 + '%');
        bar.setAttribute('role', 'img'); bar.setAttribute('aria-label', f + ' of 20 segments filled');
        var p = m[3], q = document.createElement('span'); q.textContent = p.trim(); if (parseInt(p, 10) > LIMIT) q.className = 'warn';
        d.append(m[1], bar, ' ', q);
      } else if (/^  Top /.test(l)) {
        var c = l.indexOf(':'), pad = l.slice(c + 1).match(/^ +/)[0].length + c + 1;
        d.append(l.slice(0, pad));
        l.slice(pad).split(', ').forEach(function (p, i, a) { var z = document.createElement('span'); z.className = 'nb'; var cut = p.indexOf(' ('), tk1 = document.createElement('span'); tk1.className = 'nw'; tk1.textContent = p.slice(cut + 1) + (i < a.length - 1 ? ',' : ''); z.append(p.slice(0, cut + 1), tk1); d.append(z, ' '); });
      } else if (cmd === 'status' && /^  .*\(/.test(l)) {
        l.split(/(\([^)]*\),?)/).forEach(function (p) { if (p.charAt(0) !== '(') return d.append(p); var z = document.createElement('span'); z.className = 'nw'; z.textContent = p; d.append(z); });
      } else d.textContent = l || '\u00a0';
      out.appendChild(d);
    });
  }
  $('keys').addEventListener('click', function (e) {
    var b = e.target.closest('button'); if (!b) return;
    cmd = b.dataset.c;
    [].forEach.call(this.children, function (x) { x.setAttribute('aria-pressed', x === b); });
    $('cmdLine').textContent = 'agy-skills ' + b.textContent; $('cmdNote').textContent = NOTE[cmd]; out.scrollLeft = 0; print();
  });

  /* ---------- looking at one block ---------- */
  var tag = $('tag');
  function hide() { pick = null; tag.hidden = true; }
  function why(l) {
    if (l.kind === 'rule') {
      if (l.trigger === 'glob') return 'Path ' + l.pathLen + ' + description ' + l.descLen + ' + 2 = ' + (l.pathLen + l.descLen + 2) + ' bytes, 4 bytes a token, rounded up';
      return l.body > A.RULE_CAP ? 'Body ' + num(l.body) + ' bytes, counted up to the 24,000-byte cap' : 'Body ' + num(l.body) + ' bytes, 4 bytes a token, rounded up';
    }
    return 'Name ' + l.nameLen + ' + path ' + l.pathLen + ' + description ' + l.descLen + ' + 2 spaces = ' + num(l.nameLen + l.pathLen + l.descLen + 2) + ' bytes, 4 bytes a token, rounded up';
  }
  var byKey = false;
  function show(b, how) {
    byKey = how === 'key';
    if (!b) { hide(); kick(); return; }
    if (pick !== b) {
      pick = b; tag.textContent = '';
      var h = document.createElement('b'); h.textContent = b.l.label + ', ' + num(b.w) + ' tokens' + (b.over ? ', past the limit' : '');
      tag.append(h, why(b.l) + '.');
      var whole = b.l.plugin && b.l.kind !== 'skill', act = whole ? 'switch off ' + b.l.plugin : 'switch it off';
      if (how === 'touch') { var bt = document.createElement('button'); bt.type = 'button'; bt.textContent = act.charAt(0).toUpperCase() + act.slice(1); bt.onclick = function () { eject(b.l); }; tag.append(bt); }
      else tag.append(how === 'key' ? ' Press Enter to ' + act + '.' : ' Click to ' + act + '.');
      tag.hidden = false;
      var gw = gauge.offsetWidth, off = small ? parseFloat(getComputedStyle(gauge).paddingLeft) : 0;
      var x = off + b.x1 + b.w * k / 2 - tag.offsetWidth / 2;
      tag.style.left = Math.max(small ? 8 : 0, Math.min(gw - tag.offsetWidth - (small ? 8 : 0), x)) + 'px';
      // below both channels, so it never covers the names on the display
      tag.style.top = (small ? gauge.offsetHeight + 4 : chR.offsetTop + chR.offsetHeight + 8) + 'px';
      kick();
    }
  }
  function at(ch, e) {
    var x = (e.clientX - (ch ? chR : chC).getBoundingClientRect().left) / k, l = order[ch];
    for (var i = 0; i < l.length; i++) if (x < l[i].end) return l[i];
    return null;
  }
  [chC, chR].forEach(function (el, c) {
    var cur = null, down = false;
    el.addEventListener('pointermove', function (e) { if (e.pointerType === 'mouse') show(at(c, e)); else if (down) show(at(c, e), 'touch'); });
    el.addEventListener('pointerdown', function (e) { if (e.pointerType !== 'mouse') { down = true; show(at(c, e), 'touch'); } });
    el.addEventListener('pointerup', function () { down = false; });
    el.addEventListener('pointercancel', function () { down = false; });
    el.addEventListener('pointerleave', function (e) { if (e.pointerType === 'mouse') { hide(); kick(); } });
    el.addEventListener('click', function (e) { if (e.pointerType === 'mouse' || e.pointerType === undefined) { var b = at(c, e); if (b) eject(b.l); } });
    function go(i) { var l = order[c]; if (!l.length) { cur = null; return; } cur = Math.max(0, Math.min(l.length - 1, i)); aria(el, l, cur); show(l[cur], 'key'); }
    el.addEventListener('focus', function () { if (el.matches(':focus-visible')) go(order[c].length - 1); });
    el.addEventListener('blur', function () { cur = null; if (pick && byKey) { hide(); kick(); } });
    el.addEventListener('keydown', function (e) {
      var l = order[c], i = cur === null || cur >= l.length ? l.length - 1 : cur, d = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1, PageDown: -10, PageUp: 10 }[e.key];
      if (d) go(i + d); else if (e.key === 'Home') go(0); else if (e.key === 'End') go(l.length - 1);
      else if (e.key === 'Enter' || e.key === ' ') { if (l[i]) { eject(l[i].l); go(i); } }
      else if (e.key === 'Escape') { hide(); kick(); return; } else return;
      e.preventDefault();
    });
  });
  document.addEventListener('pointerdown', function (e) { if (pick && !gauge.contains(e.target)) { hide(); kick(); } });

  $('all').addEventListener('click', function () { state = { plugins: {}, skills: {}, rules: {} }; update(); });
  $('reset').addEventListener('click', function () { state = start(); update(); });

  /* ---------- trigger dial ---------- */
  (function () {
    var knob = $('knob'), dial = $('dial'), labels = [].slice.call(dial.querySelectorAll('label'));
    var angs = labels.map(function (l) { return +l.dataset.a; }), cur = angs[0], NS = 'http://www.w3.org/2000/svg';
    function pol(r, a) { a = a * Math.PI / 180; return [r * Math.sin(a), -r * Math.cos(a)]; }
    // knurled rim: 72 ridges, each a dark groove with a lit edge, turning over a rim whose light stays put
    var ridge = '', i;
    for (i = 0; i < 72; i++) { var g0 = pol(130, i * 5), g1 = pol(149.5, i * 5), h0 = pol(130, i * 5 + 1.5), h1 = pol(149.5, i * 5 + 1.5); ridge += '<path d="M' + g0 + 'L' + g1 + '" stroke="#0f0f0a" stroke-width="4.5"/><path d="M' + h0 + 'L' + h1 + '" stroke="#a5a38c" stroke-opacity=".45" stroke-width="1.2"/>'; }
    var lines = angs.map(function (a) { var u = pol(163, a), v = pol(181, a); return '<path d="M' + u + 'L' + v + '"/>'; }).join('');
    var arc = pol(163, -108), arc2 = pol(163, 108);
    var sweep = ''; for (i = -108; i <= 108; i += 6) { var u = pol(163, i), v = pol(167, i); sweep += '<path d="M' + u + 'L' + v + '"/>'; }
    knob.innerHTML = '<defs><linearGradient id="kr" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#7d7b67"/><stop offset=".45" stop-color="#4a493b"/><stop offset="1" stop-color="#191912"/></linearGradient>' +
      '<linearGradient id="kt" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#474639"/><stop offset="1" stop-color="#2b2a20"/></linearGradient>' +
      '<linearGradient id="kb" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#7b7a68"/><stop offset=".5" stop-color="#3a392e"/><stop offset="1" stop-color="#14140e"/></linearGradient><radialGradient id="ks"><stop offset=".78" stop-color="#0a0a06" stop-opacity=".8"/><stop offset="1" stop-color="#0a0a06" stop-opacity="0"/></radialGradient></defs>' +
      '<g stroke="#8d8974" stroke-width="1.5">' + sweep + '</g><g stroke="#ece6cf" stroke-width="3" stroke-linecap="round">' + lines + '</g>' +
      '<circle cy="20" r="178" fill="url(#ks)"/><circle r="152" fill="#0f0f0a"/><circle r="150" fill="url(#kr)"/><g id="turn">' + ridge + '</g><circle r="126" fill="url(#kb)"/><circle r="122" fill="url(#kt)"/>' +
      '<g id="turn2"><path d="M0 -113V-52" stroke="#11110b" stroke-width="13" stroke-linecap="round"/><path d="M0 -113V-52" stroke="#ece6cf" stroke-width="7" stroke-linecap="round"/></g>';
    var t1 = knob.querySelector('#turn'), t2 = knob.querySelector('#turn2'), an = 0, shown = cur;
    function rot(a) { shown = a; var s = 'rotate(' + a + ')'; t1.setAttribute('transform', s); t2.setAttribute('transform', s); }
    function turn(to) {
      cancelAnimationFrame(an); if (calm.matches) return rot(to);
      var from = shown, t0 = performance.now();
      (function f(now) { var t = Math.min(1, (now - t0) / 190); rot(from + (to - from) * Math.max(0, ease(t))); if (t < 1) an = requestAnimationFrame(f); })(t0);
    }
    function place() {
      var b = dial.getBoundingClientRect(), s = knob.getBoundingClientRect(), cx = s.left - b.left + s.width / 2, cy = s.top - b.top + s.height / 2, r = s.width / 400 * 194;
      labels.forEach(function (l, i) {
        var p = pol(r, angs[i]), a = angs[i], w = l.offsetWidth, h = l.offsetHeight;
        l.style.left = cx + p[0] + (a < 0 ? -w : a > 0 ? 0 : -w / 2) + 'px';
        l.style.top = cy + p[1] - (a === 0 ? h - 6 : h / 2) + 'px';
      });
    }
    addEventListener('resize', place); if (document.fonts) document.fonts.ready.then(place); place();
    var PATH = '/home/sample/project/.agents/rules/docs-tone.md', BODY = 14200, MAX = A.est(BODY);
    var TXT = {
      always_on: 'The whole body is counted, up to a cap of 24,000 bytes.',
      model_decision: 'Only the path and description are counted. The body stays out of the idle total.',
      glob: 'Only the path and description are counted. The body stays out of the idle total.',
      manual: 'Nothing is counted while idle.',
      '': 'The count stays the same, but Antigravity ignores the file. lint reports it:'
    };
    function read(v) {
      var t = A.ruleTokens(v || 'always_on', BODY, PATH.length, 96), none = v === '';
      $('tTok').textContent = num(t); $('tWhy').textContent = TXT[v];
      var bar = $('tBar'); bar.style.transform = 'scaleX(' + t / MAX + ')'; bar.style.visibility = t ? '' : 'hidden';
      $('fmTrig').textContent = none ? '(no trigger line)' : 'trigger: ' + v; $('fmTrig').className = none ? 'bad' : '';
      $('fmGlob').textContent = v === 'glob' ? 'globs: "docs/*.md"\n' : '';
      $('tLint').hidden = !none;
      $('tLint').textContent = none ? '[ERROR] (rule) docs-tone.md: missing required frontmatter trigger (always_on | model_decision | glob | manual); silently discarded by Antigravity' : '';
    }
    function choose(i, snap) { cur = angs[i]; if (snap !== false) turn(cur); read(labels[i].firstElementChild.value); }
    labels.forEach(function (l, i) { l.firstElementChild.addEventListener('change', function () { choose(i); }); });
    function near(a) { var b = 0; angs.forEach(function (x, i) { if (Math.abs(x - a) < Math.abs(angs[b] - a)) b = i; }); return b; }
    var grab = null;
    function ang(e) { var s = knob.getBoundingClientRect(); return Math.atan2(e.clientX - s.left - s.width / 2, -(e.clientY - s.top - s.height / 2)) * 180 / Math.PI; }
    knob.addEventListener('pointerdown', function (e) { grab = { last: ang(e), a: shown, moved: 0 }; cancelAnimationFrame(an); knob.setPointerCapture(e.pointerId); e.preventDefault(); });
    knob.addEventListener('pointermove', function (e) {
      if (!grab) return; var n = ang(e), dd = n - grab.last; if (dd > 180) dd -= 360; if (dd < -180) dd += 360;
      grab.last = n; grab.moved += Math.abs(dd); grab.a += dd; rot(Math.max(-118, Math.min(118, grab.a)));
      var i = near(shown); if (!labels[i].firstElementChild.checked) { labels[i].firstElementChild.checked = true; choose(i, false); }
    });
    function let_go(e) {
      if (!grab) return; var i = grab.moved < 3 && e.type === 'pointerup' ? near(ang(e)) : near(shown); grab = null;
      labels[i].firstElementChild.checked = true; choose(i);
    }
    knob.addEventListener('pointerup', let_go); knob.addEventListener('pointercancel', let_go);
    var c0 = labels.findIndex(function (l) { return l.firstElementChild.checked; }); rot(angs[c0]); choose(c0);
  })();

  /* ---------- copying ---------- */
  [].forEach.call(document.querySelectorAll('.copy'), function (b) {
    var code = b.previousElementSibling, t; b.setAttribute('aria-label', 'Copy: ' + code.textContent);
    b.addEventListener('click', function () {
      function done(ok) { b.textContent = ok ? 'Copied' : 'Selected'; clearTimeout(t); t = setTimeout(function () { b.textContent = 'Copy'; }, 1600); }
      function old() {
        var r = document.createRange(), s = getSelection(); r.selectNodeContents(code); s.removeAllRanges(); s.addRange(r);
        var ok = false; try { ok = document.execCommand('copy'); } catch (e) { /* left selected so it can be copied by hand */ } done(ok); if (ok) s.removeAllRanges();
      }
      if (navigator.clipboard) navigator.clipboard.writeText(code.textContent).then(function () { done(true); }, old); else old();
    });
  });

  /* ---------- drawer ---------- */
  var drawer = $('drawer'), pull = $('pull');
  function open(o) { drawer.classList.toggle('shut', !o); pull.setAttribute('aria-expanded', o); $('pullTxt').textContent = o ? 'Close the drawer' : 'Open the drawer to read the install script'; }
  open(false); requestAnimationFrame(function () { requestAnimationFrame(function () { drawer.classList.add('ready'); }); });
  pull.addEventListener('click', function () { if (!src.scrollTop) step(steps[4], true, true); open(pull.getAttribute('aria-expanded') !== 'true'); });
  var src = $('src'), rowsEl = src.children, steps = [].slice.call($('steps').querySelectorAll('button'));
  function step(b, scroll, now) {
    var r = b.dataset.l.split('-').map(Number);
    steps.forEach(function (x) { x.setAttribute('aria-pressed', x === b); });
    [].forEach.call(rowsEl, function (l, i) { l.classList.toggle('hot', i + 1 >= r[0] && i + 1 <= r[1]); });
    if (scroll) src.scrollTo({ top: rowsEl[r[0] - 1].offsetTop - 44, left: 0, behavior: now || calm.matches ? 'instant' : 'smooth' });
  }
  steps.forEach(function (b) { b.addEventListener('click', function () { step(b, true); }); b.setAttribute('aria-pressed', 'false'); });

  /* SHA-256 (FIPS 180-4), so the test also works from a file:// page */
  function sha256(str) {
    var K = [], H = [], n = 2, i, j;
    function fr(x) { return (x - Math.floor(x)) * 4294967296 | 0; }
    for (; K.length < 64; n++) { for (i = 2; i * i <= n; i++) if (n % i === 0) break; if (i * i > n) { if (H.length < 8) H.push(fr(Math.sqrt(n))); K.push(fr(Math.cbrt(n))); } }
    var by = Array.from(new TextEncoder().encode(str)), L = by.length * 8; by.push(128); while (by.length % 64 !== 56) by.push(0);
    for (i = 7; i >= 0; i--) by.push(Math.floor(L / Math.pow(2, i * 8)) & 255);
    var ro = function (x, s) { return x >>> s | x << 32 - s; };
    for (i = 0; i < by.length; i += 64) {
      var w = [], v = H.slice();
      for (j = 0; j < 64; j++) {
        if (j < 16) w[j] = by[i + j * 4] << 24 | by[i + j * 4 + 1] << 16 | by[i + j * 4 + 2] << 8 | by[i + j * 4 + 3];
        else { var a = w[j - 15], b = w[j - 2]; w[j] = w[j - 16] + (ro(a, 7) ^ ro(a, 18) ^ a >>> 3) + w[j - 7] + (ro(b, 17) ^ ro(b, 19) ^ b >>> 10) | 0; }
        var t1 = v[7] + (ro(v[4], 6) ^ ro(v[4], 11) ^ ro(v[4], 25)) + (v[4] & v[5] ^ ~v[4] & v[6]) + K[j] + w[j] | 0;
        var t2 = (ro(v[0], 2) ^ ro(v[0], 13) ^ ro(v[0], 22)) + (v[0] & v[1] ^ v[0] & v[2] ^ v[1] & v[2]) | 0;
        v = [t1 + t2 | 0, v[0], v[1], v[2], v[3] + t1 | 0, v[4], v[5], v[6]];
      }
      H = H.map(function (h, q) { return h + v[q] | 0; });
    }
    return H.map(function (h) { return (h >>> 0).toString(16).padStart(8, '0'); }).join('');
  }
  var want = $('shaE').textContent, arch = $('arch');
  function check() {
    var got = sha256(arch.value), ok = got === want, box = $('shaA'); box.textContent = '';
    got.split('').forEach(function (c, i) { if (c === want[i]) box.append(c); else { var e = document.createElement('i'); e.textContent = c; box.append(e); } });
    box.normalize();
    $('shaV').className = 'verdict' + (ok ? '' : ' bad');
    $('shaV').textContent = ok ? 'Verified SHA-256. The script goes on to unpack the archive.' : 'SHA-256 mismatch. The script stops here and installs nothing.';
  }
  arch.value = arch.defaultValue; arch.addEventListener('input', check);

  /* ---------- start ---------- */
  if ('IntersectionObserver' in window) new IntersectionObserver(function (es) { es.forEach(function (e) { if (e.target === gauge) onG = e.isIntersecting; else onR = e.isIntersecting; }); draw(); }, { rootMargin: '80px' }).observe(gauge);
  update(); layout();
  var rs; new ResizeObserver(function () { cancelAnimationFrame(rs); rs = requestAnimationFrame(function () { if (chC.offsetWidth !== W || innerWidth <= 620 !== small || rack.offsetHeight - Math.round(R.height / dpr) > 1) layout(); }); }).observe(inst);
  if (document.fonts) document.fonts.ready.then(layout);
  window.__agy = { get frames() { return frames; }, get order() { return order; }, get state() { return state; } };
})();
