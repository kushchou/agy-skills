/* A port of internal/discover, internal/budget and internal/lint from
   github.com/kushchou/agy-skills, reduced to what the sample set needs.
   Sample inputs (names, byte lengths) are made up. Every token count is computed. */
(function (root) {
  'use strict';
  var LIMIT = 20000, RULE_CAP = 24000, BODY_LIMIT = 24000;

  // discover.EstimateTokens: (len(text) + 3) / 4, integer division, length in bytes
  function est(bytes) { return bytes ? Math.floor((bytes + 3) / 4) : 0; }

  function pairs(s) {
    return s ? s.split(' ').map(function (p) { p = p.split(':'); return { name: p[0], desc: +p[1] }; }) : [];
  }
  function P(id, skills, agents, x) {
    x = x || {};
    return { id: id, name: x.name || id, skills: pairs(skills), agents: pairs(agents), rules: x.rules || [] };
  }

  var PLUGINS = [
  P('sample-cloud', 'access-policies:365 api-gateway:548 audit-logs:369 autoscaling:513 backup-restore:895 blob-storage:1009 build-cache:682 canary-release:794 container-images:363 cost-report:896 custom-domains:968 deploy-preview:992 dns-records:519 edge-functions:375 email-delivery:748 env-variables:384 feature-flags:429 health-checks:477 image-resize:610 key-rotation:878 log-search:436 managed-postgres:397 message-queues:885 network-rules:841 object-lifecycle:781 private-links:955 rate-limits:421 request-tracing:943 rollback:373 secrets-store:486 serverless-cache:487 static-hosting:370 usage-quotas:376 web-sockets:977', 'cost-reviewer:215 deploy-checker:287 log-reader:274'),
  P('sample-data', 'anomaly-check:800 chart-choice:966 column-lineage:861 csv-cleanup:649 dashboard-layout:585 data-contracts:493 dbt-models:441 duplicate-rows:420 event-schema:744 feature-store:522 joins-explained:515 metric-definitions:672 null-handling:446 partitioning:735 query-plans:410 sampling:664 schema-migrations:837 slow-queries:541 table-docs:563 timezones:671', '', {rules:[{name:'query-safety.md',body:3900}]}),
  P('sample-docs', 'api-reference:417 changelog-entry:517 code-samples:571 diagram-captions:992 error-messages:595 glossary:758 how-to-guide:778 link-check:690 migration-guide:779 readme-review:457 release-post:674 screenshots:434 style-check:981 tutorial:867', ''),
  P('sample-docs-old', 'api-pages:398 changelog:433 code-blocks:395 faq-page:945 install-page:784 link-audit:739 page-titles:485 quick-start:730 release-page:420 search-terms:408 sidebar-order:808 version-banner:411', '', {name:'sample-docs'}),
  P('sample-mobile', 'accessibility-labels:493 app-icons:832 app-store-listing:635 background-sync:868 battery-use:471 camera-capture:694 crash-reports:853 deep-links:983 device-testing:983 gesture-handling:716 in-app-purchase:821 keyboard-insets:575 launch-screen:711 layout-preview:513 local-database:752 location-access:576 navigation-stack:612 offline-mode:984 permissions-flow:476 push-messages:446 release-signing:512 screen-sizes:625 share-sheet:468 widget-refresh:987', ''),
  P('sample-review', 'commit-history:381 dead-code:640 dependency-diff:627 error-paths:443 naming:474 race-conditions:496 test-gaps:450 type-safety:479', 'bug-reviewer:296 security-reviewer:399 style-reviewer:227 test-reviewer:411')
  ];
  // scope decides the folder, and the path is part of what is counted
  var SKILLS = [
    { name: 'pr-summary', desc: 512, body: 6200, scope: 'workspace' },
    { name: 'sql-review', desc: 806, body: 26480, scope: 'workspace' },
    { name: 'release-notes', desc: 340, body: 4100, scope: 'global', manual: true }
  ];
  var RULES = [
    { name: 'AGENTS.md', body: 15900, scope: 'workspace', standalone: true },
    { name: 'api-style.md', body: 17900, scope: 'workspace', trigger: 'always_on' },
    { name: 'testing.md', body: 9300, desc: 96, scope: 'workspace', trigger: 'glob', globs: '*_test.go' },
    { name: 'GEMINI.md', body: 21400, scope: 'global', standalone: true },
    { name: 'house-style.md', body: 27350, scope: 'global', trigger: 'always_on' },
    { name: 'release.md', body: 5200, scope: 'global', trigger: 'manual' }
  ];

  // discover.parseRuleFile: what a rule costs for each trigger
  function ruleTokens(trigger, body, pathLen, descLen) {
    if (trigger === 'manual') return 0;
    if (trigger === 'model_decision' || trigger === 'glob') return est(pathLen + 2 + descLen);
    return est(Math.min(body, RULE_CAP));
  }

  function build(home, ws) {
    var cfg = home + '/.gemini/config';
    function leaf(o, name, path, desc, sep) {
      o.path = path; o.nameLen = name.length; o.pathLen = path.length; o.descLen = desc;
      o.tokens = est(name.length + 1 + path.length + 1 + desc);
      return o;
    }
    function rule(r, path) {
      var trig = r.trigger || 'always_on';
      return { kind: 'rule', name: r.name, path: path, scope: r.scope, trigger: trig, standalone: !!r.standalone,
        body: r.body, descLen: r.desc || 0, pathLen: path.length, tokens: ruleTokens(trig, r.body, path.length, r.desc || 0) };
    }
    return {
      ws: ws,
      skills: SKILLS.map(function (s) {
        var path = (s.scope === 'workspace' ? ws + '/.agents' : cfg) + '/skills/' + s.name + '/SKILL.md';
        var o = leaf({ kind: 'skill', name: s.name, label: s.name, scope: s.scope, manual: !!s.manual, body: s.body }, s.name, path, s.desc);
        if (s.manual) o.tokens = 0;
        return o;
      }),
      plugins: PLUGINS.map(function (p) {
        var dir = cfg + '/plugins/' + p.id;
        return {
          kind: 'plugin', id: p.id, manifest: p.name, scope: 'global', path: dir,
          skills: p.skills.map(function (s) {
            return leaf({ kind: 'skill', plugin: p.id, name: s.name, label: p.id + ':' + s.name }, s.name, dir + '/skills/' + s.name + '/SKILL.md', s.desc);
          }),
          agents: p.agents.map(function (a) {
            return leaf({ kind: 'subagent', plugin: p.id, name: a.name, label: p.id + ':' + a.name }, a.name, dir + '/agents/' + a.name + '.md', a.desc);
          }),
          rules: p.rules.map(function (r) {
            var o = rule(r, dir + '/rules/' + r.name); o.plugin = p.id; o.label = p.id + '/' + r.name; return o;
          })
        };
      }),
      rules: RULES.map(function (r) {
        var base = r.scope === 'workspace' ? (r.standalone ? ws : ws + '/.agents/rules') : (r.standalone ? cfg : cfg + '/rules');
        var o = rule(r, base + '/' + r.name); o.label = r.name; return o;
      })
    };
  }

  // state = { plugins:{id:false}, skills:{name:false}, rules:{name:false} }; anything missing is on
  function on(sec, name) { return !(sec && sec[name] === false); }

  // budget.topN order: most tokens first, then name
  function rank(a, b) { return b.tokens - a.tokens || (a.label < b.label ? -1 : a.label > b.label ? 1 : 0); }

  function summarize(reg, st) {
    var s = { skillsActive: 0, skillsDisabled: 0, manual: 0, skillsTok: 0, plugActive: 0, plugDisabled: 0, plugSkills: 0, plugTok: 0,
      agentsActive: 0, agentsDisabled: 0, agentsTok: 0, rulesActive: 0, rulesDisabled: 0, rulesUsed: 0, custom: [], rules: [] };
    reg.skills.forEach(function (k) {
      if (k.manual) s.manual++;
      if (on(st.skills, k.name)) { s.skillsActive++; s.skillsTok += k.tokens; if (k.tokens) s.custom.push(k); } else s.skillsDisabled++;
    });
    reg.plugins.forEach(function (p) {
      var en = on(st.plugins, p.id);
      en ? s.plugActive++ : s.plugDisabled++;
      p.skills.forEach(function (k) {
        if (en && on(st.skills, k.name)) { s.plugSkills++; s.plugTok += k.tokens; if (k.tokens) s.custom.push(k); }
      });
      p.rules.forEach(function (r) { if (en) { s.rulesActive++; s.rulesUsed += r.tokens; if (r.tokens) s.rules.push(r); } else s.rulesDisabled++; });
      p.agents.forEach(function (a) { if (en) { s.agentsActive++; s.agentsTok += a.tokens; if (a.tokens) s.custom.push(a); } else s.agentsDisabled++; });
    });
    reg.rules.forEach(function (r) {
      if (on(st.rules, r.name)) { s.rulesActive++; s.rulesUsed += r.tokens; if (r.tokens) s.rules.push(r); } else s.rulesDisabled++;
    });
    s.customUsed = s.skillsTok + s.plugTok + s.agentsTok;
    s.custom.sort(rank); s.rules.sort(rank);
    return s;
  }

  function lint(reg, s) {
    var out = [];
    function add(sev, kind, name, msg, path) { out.push({ sev: sev, kind: kind, name: name, msg: msg, path: path }); }
    reg.skills.forEach(function (k) {
      if (k.body > BODY_LIMIT) add('WARN ', 'skill', k.name, 'markdown body ' + k.body + ' bytes exceeds ' + BODY_LIMIT + ' byte preloaded body limit', k.path);
    });
    var seen = {};
    reg.plugins.forEach(function (p) {
      if (seen[p.manifest]) add('ERROR', 'plugin', p.id, 'plugin manifest name "' + p.manifest + '" collides with "' + seen[p.manifest] + '" (Antigravity silently drops one)', p.path);
      else seen[p.manifest] = p.id;
    });
    reg.rules.forEach(function (r) {
      if (r.body > RULE_CAP) add('ERROR', 'rule', r.name, 'expanded rule size ' + r.body + ' bytes exceeds ' + RULE_CAP + ' byte Antigravity cap', r.path);
    });
    if (s.customUsed > LIMIT) add('WARN ', 'skill', 'customizations-budget', 'active customizations (~' + s.customUsed + ' tokens) exceed ' + LIMIT + ' token budget; largest eviction candidate: ' + s.custom[0].label + ' (~' + s.custom[0].tokens + ' tok)');
    if (s.rulesUsed > LIMIT) add('WARN ', 'rule', 'rules-budget', 'active rules (~' + s.rulesUsed + ' tokens) exceed ' + LIMIT + ' token budget; largest demotion candidate: ' + s.rules[0].label + ' (~' + s.rules[0].tokens + ' tok)');
    out.errors = out.filter(function (i) { return i.sev === 'ERROR'; }).length;
    out.warnings = out.length - out.errors;
    return out;
  }

  // Go's %.1f rounds an exact tie to the even digit, toFixed rounds it up. used/200 ties exactly only at .25 and .75,
  // and they differ only at .25.
  function pct(used) { var v = used * 100 / LIMIT; return v % 1 === .25 ? Math.floor(v) + '.2' : v.toFixed(1); }
  function gauge(used) { var f = Math.max(0, Math.min(20, Math.floor(used * 20 / LIMIT))); return '[' + '█'.repeat(f) + '░'.repeat(20 - f) + ']'; }
  function top3(a) { return a.slice(0, 3).map(function (c) { return c.label + ' (~' + c.tokens + ' tok)'; }).join(', '); }

  function status(reg, st) {
    var s = summarize(reg, st), l = lint(reg, s);
    var o = ['Antigravity Customizations Status', 'Workspace:       ' + reg.ws,
      'Customizations:  ' + gauge(s.customUsed) + ' ' + s.customUsed + ' / ' + LIMIT + ' tokens (' + pct(s.customUsed) + '%)',
      'Rules:           ' + gauge(s.rulesUsed) + ' ' + s.rulesUsed + ' / ' + LIMIT + ' tokens (' + pct(s.rulesUsed) + '%)', '',
      '  Skills:     ' + s.skillsActive + ' active, ' + s.skillsDisabled + ' disabled (' + s.manual + ' manual/0-tok)',
      '  Plugins:    ' + s.plugActive + ' active (' + s.plugSkills + ' skills, ~' + s.plugTok + ' tok), ' + s.plugDisabled + ' disabled',
      '  Rules:      ' + s.rulesActive + ' active (~' + s.rulesUsed + ' tok), ' + s.rulesDisabled + ' disabled',
      '  Subagents:  ' + s.agentsActive + ' active (~' + s.agentsTok + ' tok), ' + s.agentsDisabled + ' disabled',
      '  Lint:       ' + l.errors + ' error(s), ' + l.warnings + ' warning(s)'];
    if (s.custom.length) o.push('  Top eviction risk: ' + top3(s.custom));
    if (s.rules.length) o.push('  Top rule load:     ' + top3(s.rules));
    return o.join('\n');
  }
  function lintText(reg, st) {
    var l = lint(reg, summarize(reg, st)), o = [];
    if (!l.length) return '✔ All skills, rules, plugins, and budgets passed lint.';
    ['ERROR', 'WARN '].forEach(function (sev) {
      l.forEach(function (i) { if (i.sev === sev) { o.push('[' + sev + '] (' + i.kind + ') ' + i.name + ': ' + i.msg); if (i.path) o.push('        ' + i.path); } });
    });
    o.push('', 'Summary: ' + l.errors + ' error(s), ' + l.warnings + ' warning(s)');
    return o.join('\n');
  }
  function list(reg, st, kind) {
    var rows = [['KIND', 'NAME', 'STATE', 'SCOPE/PLUGIN', 'MODE', 'IDLE TOK']];
    function lab(b) { return b ? 'active' : 'disabled'; }
    if (kind === 'skills') reg.skills.forEach(function (k) { rows.push(['skill', k.name, lab(on(st.skills, k.name)), k.scope, k.manual ? 'manual' : 'auto', k.tokens]); });
    if (kind === 'plugins') reg.plugins.forEach(function (p) {
      var en = on(st.plugins, p.id), t = 0;
      if (en) { p.skills.forEach(function (k) { if (on(st.skills, k.name)) t += k.tokens; }); p.agents.forEach(function (a) { t += a.tokens; }); }
      rows.push(['plugin', p.id, lab(en), p.scope + ' (' + p.skills.length + 's' + (p.agents.length ? '/' + p.agents.length + 'a' : '') + (p.rules.length ? '/' + p.rules.length + 'r' : '') + ')', 'plugin', t]);
    });
    if (kind === 'rules') {
      reg.rules.forEach(function (r) { rows.push(['rule', r.name, lab(on(st.rules, r.name)), r.scope + (r.standalone ? ' (standalone)' : ''), r.trigger, r.tokens]); });
      reg.plugins.forEach(function (p) { p.rules.forEach(function (r) { rows.push(['rule', r.name, lab(on(st.plugins, p.id)), 'plugin:' + p.id, r.trigger, r.tokens]); }); });
    }
    if (kind === 'subagents') reg.plugins.forEach(function (p) { p.agents.forEach(function (a) { rows.push(['subagent', a.name, lab(on(st.plugins, p.id)), 'plugin:' + p.id, 'agent', a.tokens]); }); });
    var w = [0, 1, 2, 3, 4].map(function (c) { return Math.max.apply(null, rows.map(function (r) { return r[c].length; })) + 2; });
    return rows.map(function (r) { return r.map(function (v, c) { return c < 5 ? v.padEnd(w[c]) : v; }).join(''); }).join('\n');
  }

  var api = { LIMIT: LIMIT, RULE_CAP: RULE_CAP, est: est, build: build, on: on, rank: rank, summarize: summarize, lint: lint, pct: pct,
    ruleTokens: ruleTokens, status: status, lintText: lintText, list: list };
  if (typeof module !== 'undefined' && module.exports) module.exports = api; else root.AGY = api;
})(typeof window === 'undefined' ? this : window);
