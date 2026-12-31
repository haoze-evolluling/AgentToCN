/* Capy 中文界面补丁 — 复制自开源项目 NJjojoj/capy-zh (https://github.com/NJjojoj/capy-zh)，MIT License。
   AgentToCN 在原文基础上补充了少量缺失词条与动态规则。 */
/* Capy 中文界面补丁 v1.12(2026-12-26 全面汉化：补设置/探索/组织/模型错误等约 150 词，加复数规则)— 运行时翻译层（不改动业务代码，可随时关闭） */
(function () {
  'use strict';
  var STORAGE_KEY = 'capy:zh:enabled';
  try { if (localStorage.getItem(STORAGE_KEY) === '0') return; } catch (e) {}

  var DICT = /*__CAPY_DICT__*/{};
  var RULES = /*__CAPY_RULES__*/[].map(function (rule) {
    return [new RegExp(rule[0]), rule[1], rule[2]];
  });

  var SKIP_SELECTOR = [
    'code', 'pre', 'textarea', 'input', 'kbd', 'samp', 'var', 'svg', 'math', 'canvas',
    '[contenteditable="true"]', '[contenteditable=""]', '[data-capy-zh-skip]',
    '[data-slot="bubble-body"]', '[data-slot="markdown-editor"]', '[data-slot="user-message"]', '[data-slot="captain-message"]',
    '[data-slot="preview-card-content"]',
    '.xterm', '.cm-editor', '.monaco-editor', '.font-mono'
  ].join(',');

  var ATTRS = ['placeholder', 'data-placeholder', 'title', 'aria-label', 'alt'];

  function translateText(s) {
    var t = s.trim();
    if (!t) return null;
    if (Object.prototype.hasOwnProperty.call(DICT, t)) return DICT[t];
    for (var i = 0; i < RULES.length; i++) {
      var R = RULES[i];
      if (R[0].test(t)) {
        var m = t.match(R[0]);
        var rep = R[1];
        if (R[2]) {
          for (var g = m.length - 1; g >= 1; g--) {
            var frag = m[g];
            if (frag && Object.prototype.hasOwnProperty.call(DICT, frag)) rep = rep.split('$' + g).join(DICT[frag]);
          }
        }
        return t.replace(R[0], rep);
      }
    }
    return null;
  }

  function translateTextNode(node) {
    var v = node.nodeValue;
    if (!v) return;
    var t = v.trim();
    if (!t || t.length > 400) return;
    var r = translateText(t);
    if (r === null || r === t) return;
    var lead = v.match(/^\s*/)[0];
    var trail = v.match(/\s*$/)[0];
    node.nodeValue = lead + r + trail;
  }

  function translateAttrs(el) {
    if (!el || el.nodeType !== 1 || !el.getAttribute) return;
    for (var i = 0; i < ATTRS.length; i++) {
      var a = ATTRS[i];
      var v = el.getAttribute(a);
      if (!v) continue;
      var t = v.trim();
      if (!t || t.length > 400) continue;
      var r = translateText(t);
      if (r !== null && r !== t) el.setAttribute(a, r);
    }
  }

  function walk(root) {
    if (!root) return;
    if (root.nodeType === 3) { translateTextNode(root); return; }
    if (root.nodeType !== 1 && root.nodeType !== 9 && root.nodeType !== 11) return;
    if (root.nodeType === 1) {
      if (root.matches && root.matches(SKIP_SELECTOR)) {
        translateAttrs(root);
        return;
      }
      translateAttrs(root);
    }
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT, {
      acceptNode: function (n) {
        if (n.nodeType === 1) {
          if (n.matches && n.matches(SKIP_SELECTOR)) {
            translateAttrs(n);
            return NodeFilter.FILTER_REJECT;
          }
          translateAttrs(n);
          return NodeFilter.FILTER_SKIP;
        }
        return NodeFilter.FILTER_ACCEPT;
      }
    });
    var n;
    while ((n = walker.nextNode())) translateTextNode(n);
  }

  var mo = new MutationObserver(function (muts) {
    for (var i = 0; i < muts.length; i++) {
      var m = muts[i];
      if (m.type === 'characterData') {
        translateTextNode(m.target);
      } else if (m.type === 'childList') {
        for (var j = 0; j < m.addedNodes.length; j++) walk(m.addedNodes[j]);
      } else if (m.type === 'attributes') {
        translateAttrs(m.target);
      }
    }
  });

  var ZH_HAY_CACHE = {};
  var ZH_HAY_PAIRS = null;
  function zhHaystack(text) {
    if (!text) return '';
    var key = String(text);
    if (Object.prototype.hasOwnProperty.call(ZH_HAY_CACHE, key)) return ZH_HAY_CACHE[key];
    if (!ZH_HAY_PAIRS) {
      ZH_HAY_PAIRS = [];
      for (var k in DICT) {
        if (!Object.prototype.hasOwnProperty.call(DICT, k)) continue;
        var v = DICT[k];
        if (!v) continue;
        ZH_HAY_PAIRS.push([k.toLowerCase(), v]);
      }
    }
    var lower = key.toLowerCase();
    var out = [];
    for (var i = 0; i < ZH_HAY_PAIRS.length; i++) {
      if (lower.indexOf(ZH_HAY_PAIRS[i][0]) !== -1) out.push(ZH_HAY_PAIRS[i][1]);
    }
    var res = out.join(' ');
    ZH_HAY_CACHE[key] = res;
    return res;
  }
  window.__capyZhHaystack = zhHaystack;

  function start() {
    walk(document.body || document.documentElement);
    mo.observe(document.documentElement, {
      childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ATTRS
    });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', start, { once: true });
  } else {
    start();
  }
})();
