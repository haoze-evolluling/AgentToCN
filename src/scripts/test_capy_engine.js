const fs = require('fs');
const path = require('path');
const vm = require('vm');
const assert = require('assert');

console.log('================================================================');
console.log(' Capy 汉化引擎自动化测试 (capy-zh + 主进程补丁)');
console.log('================================================================\n');

const readCapy = name => fs.readFileSync(path.resolve(__dirname, '../patches/capy', name), 'utf8');
// 使用回调，保留规则中的 $$、$1 等替换文本。
const capyZhSource = readCapy('capy-zh.js')
  .replace('/*__CAPY_DICT__*/{}', () => readCapy('renderer-zh-CN.json').trim())
  .replace('/*__CAPY_RULES__*/[]', () => readCapy('rules-zh-CN.json').trim());
let code = capyZhSource.replace(
  "if (document.readyState === 'loading') {",
  "globalThis.__capyZhTest = { DICT, RULES, translateText, translateTextNode, translateAttrs, SKIP_SELECTOR }; if (false) {"
);

class MockElement {
  constructor(tagName, { attributes = {}, parentElement = null, text = null } = {}) {
    this.nodeType = 1;
    this.tagName = tagName.toUpperCase();
    this.attributes = { ...attributes };
    this.parentElement = parentElement;
    this.childNodes = [];
    if (text !== null) this.appendChild(new MockText(text));
  }
  getAttribute(name) { return this.attributes[name] !== undefined ? this.attributes[name] : null; }
  hasAttribute(name) { return this.attributes[name] !== undefined; }
  setAttribute(name, val) { this.attributes[name] = String(val); }
  appendChild(child) { child.parentElement = this; this.childNodes.push(child); return child; }
}

class MockText {
  constructor(text, parentElement = null) {
    this.nodeType = 3;
    this.nodeValue = text;
    this.parentElement = parentElement;
  }
}

const sandbox = {
  window: {},
  document: { readyState: 'complete', body: null, documentElement: null, addEventListener: () => {} },
  localStorage: { getItem: () => null },
  MutationObserver: class { observe() {} disconnect() {} },
  NodeFilter: {},
  console,
};
vm.createContext(sandbox);
vm.runInContext(code, sandbox);

const { DICT, RULES, translateText, translateTextNode, translateAttrs, SKIP_SELECTOR } = sandbox.__capyZhTest;
if (!translateText || !translateTextNode || !translateAttrs) {
  throw new Error('未能从 capy-zh 引擎中提取测试函数');
}

let passed = 0;
let total = 0;
function test(name, fn) {
  total++;
  try {
    fn();
    console.log(`[PASS ${total}] ${name}`);
    passed++;
  } catch (err) {
    console.error(`[FAIL ${total}] ${name}`);
    console.error(`       错误: ${err.message}`);
  }
}

console.log('\n--- 测试组 1: 词典精确翻译（截图与核心界面） ---');
const exactCases = {
  'Import': '导入',
  'Experiments': '实验功能',
  'Referrals': '推荐',
  'Projects & setup': '项目与设置',
  'MCP & plugins': 'MCP 与插件',
  'Git & pull requests': 'Git 与 PR',
  'Captains': '队长',
  'New Captain': '新建队长',
  'Explore': '探索',
  'Allow': '允许',
  'Sidebar layout': '侧边栏布局',
  'Hybrid': '混合',
  'Switch to existing tab': '切换到已有标签页',
  'Pages at top': '页面置顶',
  'Open PR links in': 'PR 链接打开方式',
  'Open preview links in': '预览链接打开方式',
  'Open external links in': '外部链接打开方式',
  'Open files in': '文件打开方式',
  'Thread pane': '会话面板',
  'System browser': '系统浏览器',
  'Import history': '导入历史',
  'Available to you': '你可用的功能',
  'Review telemetry': '审核遥测',
  'Bring sessions from other coding agents into Capy': '把其他编程代理的会话导入 Capy',
  'Try features before they ship': '在功能正式发布前抢先试用',
  'Runs a crew of threads for you': '为你管理一组会话',
  'Search settings': '搜索设置',
  'Main': '主分支',
  'Main branch': '主分支',
  'Ask anything': '问点什么',
  ', / for commands, @ for context': '，/ 查看命令，@ 引用上下文',
  'Session access on this PC': '本机上的会话访问权限',
  'Session access on this Mac': '本机上的会话访问权限',
  'Find sessions on this PC, then choose which become threads': '在本机上查找会话，然后选择要转为会话的项目',
  'Finds Claude Code and Codex sessions on this PC': '在本机上查找 Claude Code 与 Codex 会话',
  'Allow access above to find sessions': '允许访问以上内容以查找会话',
  'What Capy reads and sends to find sessions': 'Capy 查找会话时读取和发送的内容',
  'Sends IDs, dates, repos, and folders to suggest projects, but no titles or messages': '只发送 ID、日期、仓库和文件夹用于建议项目，不含标题或消息',
  'Uploads only the sessions you pick': '只上传你选中的会话',
  'With their messages, for Capy to store and a model provider to summarize': '连同其消息一起，由 Capy 存储并由模型供应商做摘要',
  'No session file is read until you allow it': '在你允许之前不会读取任何会话文件',
  'Each one is off until you turn it on': '每个功能默认关闭，开启后生效',
  "Capy's review checks the endpoints and services a pull request touches against live telemetry and notes whether production degrades when it merges.": 'Capy 的审核会对照实时遥测检查 PR 涉及的端点和服务，并记录合并后生产环境是否出现退化。',
  'Choose which pages show in the sidebar': '选择侧边栏中显示的页面',
  'Hybrid shows Captains above threads, Split shows one at a time': '混合模式在会话上方显示队长，分屏模式一次只显示一个',
  'List pages like Issues and Pull requests above Captains and threads': '将问题、PR 等页面列在队长和会话上方',
  'Where pull request references in chats and issues open': '聊天和问题中的 PR 引用在哪里打开',
  'Focus the existing tab of a thread, issue, or pull request when you open it again': '再次打开会话、问题或 PR 时，聚焦其已存在的标签页',
  'Where a preview link opens on a plain click; modifier clicks always use the system browser': '普通点击时预览链接的打开位置；按住修饰键点击始终使用系统浏览器',
  'Capy links like pull requests stay in the app; outside a thread, the system browser opens': 'PR 等 Capy 链接留在应用内打开；在会话之外则使用系统浏览器',
  'Editor for threads on this PC, cloud machine files open in the pane': '本机上的会话用编辑器打开，云机器上的文件在面板中打开',
};
for (const [en, zh] of Object.entries(exactCases)) {
  test(`${en} -> ${zh}`, () => assert.strictEqual(translateText(en), zh));
}

console.log('\n--- 测试组 2: 动态规则 ---');
const ruleCases = {
  'Sessions in ~/.claude': '会话位于 ~/.claude',
  'Sessions in ~/.codex': '会话位于 ~/.codex',
  '3 warnings': '3 个警告',
  '5 PRs': '5 个 PR',
  '2 messages': '2 条消息',
  'Queued since 6:07': '自 6:07 起排队',
  '3 folders': '3 个文件夹',
  'Earn up to $500 per referral plus a 20% (2×) monthly kickback': '每推荐一位最多可赚 $500，外加每月 20% (2×) 返利',
  'Remove Save filter': '移除 保存 筛选',
  'Find sessions on this Mac, then choose which become threads': '在本机上查找会话，然后选择要转为会话的项目',
};
for (const [en, zh] of Object.entries(ruleCases)) {
  test(`${en} -> ${zh}`, () => assert.strictEqual(translateText(en), zh));
}

console.log('\n--- 测试组 3: 非 UI 内容与未收录文本保护 ---');
test('URL 保持不变', () => assert.strictEqual(translateText('https://capy.ai/settings'), null));
test('文件名保持不变', () => assert.strictEqual(translateText('main.js'), null));
test('代码片段保持不变', () => assert.strictEqual(translateText('const x = 1;'), null));
test('未收录英文保持不变', () => assert.strictEqual(translateText('Some random sentence not in dict'), null));
test('已含中文的文本保持不变', () => assert.strictEqual(translateText('保存 Save'), null));

console.log('\n--- 测试组 4: 属性与文本节点翻译 ---');
test('translateAttrs 翻译 placeholder/title/aria-label', () => {
  const el = new MockElement('button', { attributes: { placeholder: 'Search settings', title: 'Close', 'aria-label': 'Allow', value: 'Save' } });
  translateAttrs(el);
  assert.strictEqual(el.getAttribute('placeholder'), '搜索设置');
  assert.strictEqual(el.getAttribute('title'), '关闭');
  assert.strictEqual(el.getAttribute('aria-label'), '允许');
  assert.strictEqual(el.getAttribute('value'), 'Save');
});
test('translateTextNode 保留前后空白', () => {
  const node = new MockText('  Save  ');
  translateTextNode(node);
  assert.strictEqual(node.nodeValue, '  保存  ');
});
test('translateTextNode 跳过未收录文本', () => {
  const node = new MockText('Some random sentence');
  translateTextNode(node);
  assert.strictEqual(node.nodeValue, 'Some random sentence');
});
test('SKIP_SELECTOR 保护代码、输入与消息正文', () => {
  for (const sel of ['code', 'pre', 'textarea', 'input', '[data-slot="user-message"]', '[data-slot="captain-message"]', '.xterm', '.cm-editor', '.monaco-editor']) {
    assert.ok(SKIP_SELECTOR.includes(sel), `SKIP_SELECTOR missing ${sel}`);
  }
});

console.log('\n--- 测试组 5: 主进程原生菜单与弹窗补丁 ---');
const mainPatchSource = readCapy('main_patch.js')
  .replace('/*__CAPY_NATIVE__*/{}', () => readCapy('native-zh-CN.json').trim());
let capturedDialog = null;
const nativeSandbox = {
  Vu: {
    buildFromTemplate(template) { return template; },
  },
  ua: {
    showMessageBox(options) { capturedDialog = options; return Promise.resolve({ response: 0 }); },
    showOpenDialog(options) { capturedDialog = options; return Promise.resolve({ canceled: true }); },
    showErrorBox(title, content) { capturedDialog = { title, content }; },
  },
  console,
};
vm.createContext(nativeSandbox);
vm.runInContext(mainPatchSource, nativeSandbox);

test('原生菜单标签翻译与 editMenu 展开', () => {
  const template = [
    { label: 'File', submenu: [{ label: 'New Thread' }, { label: 'Check for Updates' }] },
    { role: 'editMenu' },
    { label: 'View', submenu: [{ role: 'reload' }, { label: 'Zoom In' }] },
  ];
  const out = nativeSandbox.Vu.buildFromTemplate(template);
  assert.strictEqual(out[0].label, '文件');
  assert.strictEqual(out[0].submenu[0].label, '新建对话');
  assert.strictEqual(out[0].submenu[1].label, '检查更新');
  assert.strictEqual(out[1].label, '编辑');
  assert.ok(Array.isArray(out[1].submenu));
  assert.strictEqual(out[1].submenu[0].label, '撤销');
  assert.strictEqual(out[2].label, '视图');
  assert.strictEqual(out[2].submenu[0].label, '重新加载');
  assert.strictEqual(out[2].submenu[1].label, '放大');
});

test('原生弹窗 message/detail/buttons 翻译', () => {
  nativeSandbox.ua.showMessageBox({
    type: 'warning',
    message: 'Capy is not responding',
    detail: 'The window stopped answering. You can keep waiting or reload it.',
    buttons: ['Keep waiting', 'Reload window'],
  });
  assert.strictEqual(capturedDialog.message, 'Capy 未响应');
  assert.strictEqual(capturedDialog.detail, '窗口停止响应。您可以继续等待或重新加载。');
  assert.deepStrictEqual(capturedDialog.buttons, ['继续等待', '重新加载窗口']);
});

test('原生打开对话框标题翻译', () => {
  nativeSandbox.ua.showOpenDialog({ title: 'Choose where Capy creates worktrees' });
  assert.strictEqual(capturedDialog.title, '选择 Capy 创建工作树的位置');
});

test('原生动态标签翻译', () => {
  const out = nativeSandbox.Vu.buildFromTemplate([
    { label: 'Tab 3' },
    { label: 'Quit Capy' },
    { label: 'Stop · Computer use' },
    { label: 'Keeping awake · 2 workspaces running' },
    { label: 'Keeping awake · recent activity' },
    { label: 'Open $&' },
  ]);
  assert.strictEqual(out[0].label, '标签页 3');
  assert.strictEqual(out[1].label, '退出 Capy');
  assert.strictEqual(out[2].label, '停止 · 计算机使用');
  assert.strictEqual(out[3].label, '保持唤醒 · 2 个工作区运行中');
  assert.strictEqual(out[4].label, '保持唤醒 · 最近活动');
  assert.strictEqual(out[5].label, '打开 $&');
});

console.log(`\n============================================================`);
console.log(` 测试完成: ${passed}/${total} 通过`);
console.log(`============================================================`);
if (passed !== total) process.exit(1);
