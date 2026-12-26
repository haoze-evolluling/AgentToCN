// Capy Chinese Localization Engine - Native Main Process Patch
(function() {
    if (typeof Vu === 'undefined' || typeof ua === 'undefined') return;

    const capyNativeDictionary = {
        'File': '文件',
        'Edit': '编辑',
        'View': '视图',
        'History': '历史',
        'Window': '窗口',
        'Help': '帮助',
        'Preferences': '偏好设置',
        'Check for Updates': '检查更新',
        'New Thread': '新建对话',
        'Add a Computer…': '添加电脑…',
        'Pair with Your Other Computer…': '与您的另一台电脑配对…',
        'New Window': '新建窗口',
        'New Tab': '新建标签页',
        'Pin Tab': '固定标签页',
        'Unpin Tab': '取消固定标签页',
        'Copy URL': '复制 URL',
        'Reopen Closed Tab': '重新打开已关闭的标签页',
        'Close Tab': '关闭标签页',
        'Close Other Tabs': '关闭其他标签页',
        'Close Window': '关闭窗口',
        'Quit': '退出',
        'Actual Size': '实际大小',
        'Zoom In': '放大',
        'Zoom Out': '缩小',
        'Back': '后退',
        'Forward': '前进',
        'Next Tab': '下一个标签页',
        'Previous Tab': '上一个标签页',
        'Computer Use': '计算机使用',
        'Computer use': '计算机使用',
        'Command': '命令',
        'Config': '配置',
        'Service': '服务',
        'Permissions granted': '已授予权限',
        'Two permissions needed': '需要两项权限',
        'Permission needed': '需要权限',
        'Needs you': '需要您处理',
        'Unread': '未读',
        'View all threads…': '查看所有对话…',
        'Stop computer use': '停止计算机使用',
        'Keeping awake · recent activity': '保持唤醒 · 最近活动',
        'No Guesses Found': '未找到拼写建议',
        'Copy Link': '复制链接',
        'Open in Capy browser': '在 Capy 浏览器中打开',
        'Cut': '剪切',
        'Copy': '复制',
        'Paste': '粘贴',
        'Select All': '全选',
        'Undo': '撤销',
        'Redo': '重做',
        'Delete': '删除',
        'Rename': '重命名',
        'Pin': '置顶',
        'Unpin': '取消置顶',
        'Close': '关闭',
        'Close Others': '关闭其他',
        'Close All': '全部关闭',
        'Copy Path': '复制路径',
        'Copy Relative Path': '复制相对路径',
        'Reveal in File Explorer': '在文件资源管理器中显示',
        'Reveal in Finder': '在访达中显示',
        'Open in Terminal': '在终端中打开',
        'Open Link': '打开链接',
        'Open Link in New Tab': '在新标签页中打开链接',
        'Open Link in New Window': '在新窗口中打开链接',
        'Copy Link Address': '复制链接地址',
        'Copy Image': '复制图片',
        'Copy Image Address': '复制图片地址',
        'Save Image As...': '图片另存为...',
        'Save Link As...': '链接另存为...',
        'Open in New Tab': '在新标签页中打开',
        'Open in New Window': '在新窗口中打开',
        'Open in Side Panel': '在侧边面板中打开',
        'Search with Google': '使用 Google 搜索',
        'Add to Dictionary': '添加到词典',
        'Look Up': '查询',
        'Inspect': '检查元素',
        'Reload': '重新加载',
        'View Page Source': '查看网页源代码',
        'A new update is ready to install': '新更新已准备好安装',
        'Choose where Capy creates worktrees': '选择 Capy 创建工作树的位置',
        'Drive': 'Drive',
        'Plugin bundle': '插件包',
        'Capy keeps running in the tray': 'Capy 将继续在托盘中运行',
        'Move to Applications': '移动到应用程序',
        'Not Now': '暂不',
        'Remove Pairing': '移除配对',
        'Cancel': '取消',
        'Restart Now': '立即重启',
        'Later': '稍后',
        'Keep waiting': '继续等待',
        'Relaunch Capy': '重新启动 Capy',
        'Reload window': '重新加载窗口',
        'Show logs': '显示日志',
        'Continue': '继续',
        'An update check is already running': '已有更新检查正在运行',
        'Capy changed on disk': 'Capy 在磁盘上已更改',
        'Capy hit an internal error': 'Capy 遇到内部错误',
        'Capy is not responding': 'Capy 未响应',
        "Capy's window failed to start": "Capy 窗口启动失败",
        'Could not check for updates': '无法检查更新',
        'Sign in again to add a passkey': '请重新登录以添加通行密钥',
        'Sign in before adding a passkey': '添加通行密钥前请先登录',
        'Sign in before changing two-step verification': '更改两步验证前请先登录',
        'Sign in before verifying': '验证前请先登录',
        'Sign-in is not configured': '登录未配置',
        'Start again from your email': '请从邮箱重新开始',
        "You're already signed in": '您已登录',
        'Folder linking is not available on this machine': '此机器不支持文件夹链接',
        'Local pull reads are not available on this machine': '此机器不支持本地拉取读取',
        'This device has no worktree folder': '此设备没有工作树文件夹',
        'GitHub CLI (gh) is not installed on this computer': '此电脑未安装 GitHub CLI（gh）',
        'Git folder inspection timed out after 15 seconds, check the folder and try again': 'Git 文件夹检查在 15 秒后超时，请检查文件夹后重试',
        'Linked folder limit reached, unlink a folder first: 64': '已达到链接文件夹上限，请先取消链接一个文件夹：64',
        'A new version of Capy is downloading': '正在下载新版本的 Capy',
        'A new version of Capy is ready to install': '新版本的 Capy 已准备好安装',
        'Capy does not update itself in this install': '此安装中的 Capy 不会自动更新',
        'Free up space, then check for updates again': '请释放空间，然后再次检查更新',
        'Check your connection and try again': '请检查您的连接并重试',
        'The window stopped answering. You can keep waiting or reload it.': '窗口停止响应。您可以继续等待或重新加载。',
        "Capy's files were replaced or removed while it was running, so some pages can't load. Relaunch Capy to continue.": 'Capy 的文件在运行期间被替换或移除，因此部分页面无法加载。请重新启动 Capy 以继续。',
        'Capy works best from your Applications folder. Move it there and Capy will reopen.': 'Capy 在“应用程序”文件夹中运行效果最佳。将其移动到那里后 Capy 将重新打开。',
        'The preload script failed': '预加载脚本失败',
        'Sign in to pair this computer': '登录以配对此电脑',
        'Sign in and pair this computer before using its device key': '使用此电脑的设备密钥前，请先登录并配对此电脑',
        'No browser is waiting to sign in. Start in the browser first.': '没有浏览器正在等待登录。请先在浏览器中开始。',
        'The digits did not match. Start again in the browser.': '数字不匹配。请在浏览器中重新开始。',
        'The digits did not match. Start again on both computers.': '数字不匹配。请在两台电脑上重新开始。',
        'The pairing expired: start it again': '配对已过期：请重新开始',
        'Pair is unknown or expired, or the code is wrong: start a new pair': '配对未知或已过期，或代码错误：请开始新的配对',
        'Pair is unknown, expired or already joined': '配对未知、已过期或已加入',
        'No new computer asked to pair within 5 minutes': '5 分钟内没有新电脑请求配对',
        "The new computer's key list does not start with the key whose code was typed": '新电脑的密钥列表不是以输入代码对应的密钥开头',
        'Your other computer did not accept the digits': '您的另一台电脑未接受这些数字',
        "This computer's trust state changed while you confirmed: try again": '在您确认期间此电脑的信任状态已更改：请重试',
        "This computer's trust state needs no reset": '此电脑的信任状态无需重置',
        'Trust state was removed outside Capy: reset trust on this computer first': '信任状态已在 Capy 之外被移除：请先重置此电脑的信任',
        "This computer is waiting for the server's record of its trust state": '此电脑正在等待服务器记录其信任状态',
        'Lowering protection needs this computer connected to Capy: try again when it is online': '降低保护需要此电脑连接到 Capy：请在其在线时重试',
        'Capy did not record the lower setting for this computer: check that it is online and its key list is stored, then try again': 'Capy 未记录此电脑的较低设置：请检查其是否在线且密钥列表已存储，然后重试',
        'No Capy API origin configured': '未配置 Capy API 源',
        'No identity provider configured': '未配置身份提供商',
        'No web origin configured': '未配置 Web 源',
        'No session token available': '没有可用的会话令牌',
        'Invalid device trust call': '无效的设备信任调用',
        'Invalid snapshot id': '无效的快照 ID',
        'Key is not a P-256 public key': '密钥不是 P-256 公钥',
        "Key list started with this computer's key": '密钥列表以此电脑的密钥开头',
        'Secure Enclave helper returned no key': 'Secure Enclave 辅助程序未返回密钥',
        'Secure Enclave key is stored but the helper is absent': 'Secure Enclave 密钥已存储但辅助程序缺失',
        'Secure Enclave signature is not 64 bytes': 'Secure Enclave 签名不是 64 字节',
        'Stored key is not base64url': '存储的密钥不是 base64url',
        'The device that answered is not a browser': '响应的设备不是浏览器',
        'The device that answered is not a computer': '响应的设备不是电脑',
        'The page window did not load': '页面窗口未加载',
        'This build has no pin for its tunnel host': '此版本没有为其隧道主机固定证书',
        'This build pins no environment for its tunnel host': '此版本没有为其隧道主机固定环境',
        'This build pins no platform key for its tunnel host': '此版本没有为其隧道主机固定平台密钥',
        'This build pins no platform key for its tunnel host, so the switch stays off': '此版本没有为其隧道主机固定平台密钥，因此开关保持关闭',
        'Update names a key list this computer does not hold': '更新指定了此电脑未持有的密钥列表',
        'Update refused: trust state was removed outside Capy and is not reset': '更新被拒绝：信任状态已在 Capy 之外被移除且未重置',
        'The drive folder holds files and no sidecar that names this drive': 'Drive 文件夹包含文件但没有标识此 Drive 的附属文件',
        'The drive folder is not a folder Capy can adopt': 'Drive 文件夹不是 Capy 可以接管的文件夹',
        'The staged folder holds files and no sidecar that names this drive': '暂存文件夹包含文件但没有标识此 Drive 的附属文件',
        'The staged folder is not a folder Capy made': '暂存文件夹不是 Capy 创建的文件夹',
        'The engine journal holds unsent work': '引擎日志包含未发送的工作',
        'File store stayed unavailable after retries': '文件存储在重试后仍不可用',
        'Files arrived in the drive folder during the cutover': '切换期间有文件到达 Drive 文件夹',
        'Files arrived in the staging folder during the cutover': '切换期间有文件到达暂存文件夹',
        'Device enrollment timed out': '设备注册超时',
        'Clerk frontend API request timed out': 'Clerk 前端 API 请求超时',
        'Update feed read timed out': '更新源读取超时',
        'Unreadable ShipIt job': '无法读取 ShipIt 任务',
        'Malformed response frame': '响应帧格式错误',
        'Method not found': '未找到方法',
        'Unknown invocation id': '未知调用 ID',
        'Invalid bearer token': '无效的 Bearer 令牌',
        'Expected a string': '应为字符串',
        'Expected a record': '应为记录',
        'Expected a Uint8Array': '应为 Uint8Array',
        'Expected a Stream payload': '应为 Stream 负载',
        'Payload must be a FormData': '负载必须是 FormData',
        'Request names a different binding': '请求指定了不同的绑定',
        'No response frame matched the request': '没有响应帧匹配该请求',
        'The connection dropped after the request was sent; the call may have taken effect': '请求发送后连接断开；调用可能已生效',
        'The server exited after receiving the request; its effect is unknown': '服务器收到请求后退出；其效果未知',
        'Action failed': '操作失败',
        'Action required': '需要操作',
        'Approval expired': '批准已过期',
        'Cancellation failed': '取消失败',
        'Handoff failed': '移交失败',
        'Move failed': '移动失败',
        'Request declined': '请求已拒绝',
        'Timed out': '已超时',
        'Try again': '重试',
        'Try again in a moment': '请稍后重试',
        "Couldn't connect": '无法连接',
        'Upload failed': '上传失败',
        'Upload aborted': '上传已中止',
        'Could not save file': '无法保存文件',
        'Could not copy': '无法复制',
        'Could not copy link': '无法复制链接',
        'Could not open the folder picker': '无法打开文件夹选择器',
        'Could not change the status': '无法更改状态',
        'Could not change the owner': '无法更改所有者',
        'Could not change the priority': '无法更改优先级',
        'Could not load issue states': '无法加载议题状态',
        'Could not load skills': '无法加载技能',
        'Could not open artifact': '无法打开产物',
        'Could not restore the project': '无法恢复项目',
        'Could not save the setup': '无法保存设置',
        'Could not start the Slack connection': '无法启动 Slack 连接',
        'Could not subscribe': '无法订阅',
        'Could not unsubscribe': '无法取消订阅',
        'Could not test Modal credentials': '无法测试 Modal 凭据',
        'Could not disable': '无法禁用',
        'Could not enable': '无法启用',
        'Could not read the value': '无法读取该值',
        "Couldn't load machines": '无法加载机器',
        'Store client unavailable': '存储客户端不可用',
        'Store client disposed': '存储客户端已释放',
        'Store session changed': '存储会话已更改',
        'Device offline': '设备离线',
        'Machine asleep': '机器休眠中',
        'Not connected': '未连接',
        'Not supported!': '不支持！',
        'Version unavailable': '版本不可用',
        'Preview unavailable': '预览不可用',
        'File unavailable': '文件不可用',
        'File not found': '未找到文件',
        'Loading file': '正在加载文件',
        'Loading more': '正在加载更多',
        'Retry loading': '重试加载',
        'No results': '没有结果',
        'No matches': '没有匹配项',
        'No project': '无项目',
        'No limit': '无限制',
        'No grouping': '不分组',
        'No thread': '无对话',
        'No owner': '无所有者',
        'No assignee': '无负责人',
        'No charge': '不收费',
        'No skills': '没有技能',
        'No skills match': '没有匹配的技能',
        'No pull requests yet': '尚无拉取请求',
        'No pull requests merged in selected period': '所选时间段内没有合并的拉取请求',
        'No matching pull requests': '没有匹配的拉取请求',
        'No open issues': '没有开放的议题',
        'No issues need you': '没有需要您处理的议题',
        'No transcript': '无转录',
        'No devices online': '没有在线设备',
        'No docks ready': '没有就绪的停靠点',
        'No other docks ready': '没有其他就绪的停靠点',
        'No machine yet': '尚无机器',
        'No machine cap': '无机器上限',
        'No repository yet': '尚无仓库',
        'No refill': '无补充',
        'No budget limit': '无预算限制',
        'No active goals': '没有活跃目标',
        'No instructions yet': '尚无指令',
        'No crew rules yet': '尚无团队规则',
        'No automations run here yet': '此处尚未运行任何自动化',
        'No side threads yet': '尚无侧边对话',
        'No running memory available': '没有可用的运行记忆',
        'No supported MCP servers found': '未找到支持的 MCP 服务器',
        'No wallpapers yet, save the current one or add one from Explore': '尚无壁纸，保存当前壁纸或从探索中添加',
        'No free models enabled': '未启用免费模型',
        'No free models in list': '列表中没有免费模型',
        'No plan, BYOK, or free models enabled': '未启用套餐、BYOK 或免费模型',
        'No plan, BYOK, or free models in list': '列表中没有套餐、BYOK 或免费模型',
        'No organization machine capacity': '没有组织机器容量',
        'No one to hand it to': '没有可移交的对象',
        'No one to share with': '没有可共享的对象',
        'No one to subscribe': '没有可订阅的对象',
        'No folders inside': '内部没有文件夹',
        'No folders match': '没有匹配的文件夹',
        'No Capy callbacks until GitHub connects': '在 GitHub 连接之前没有 Capy 回调',
        'No change yet': '尚无变化',
        'No checkpoint saved yet': '尚未保存检查点',
        'Nothing changed': '没有变化',
        'Nothing changes until you approve': '在您批准之前不会发生任何变化',
        'Nothing is spent until you launch': '在启动之前不会产生任何费用',
        'Not now': '暂不',
        'Not ready': '未就绪',
        'Not set': '未设置',
        'Not linked': '未关联',
        'Not allowed': '不允许',
        'Not covered': '未覆盖',
        'Not measured yet': '尚未计量',
        'Not in organization catalog': '不在组织目录中',
        'Not read yet': '尚未阅读',
        'Not working': '不工作',
        'Not supported': '不支持',
        'Not found': '未找到',
        'Not available': '不可用',
        'Not saved': '未保存',
        'Not started': '未开始',
        'Not finished': '未完成',
        'Not signed in': '未登录',
        'Not enabled': '未启用',
        'Not installed': '未安装',
        'Not configured': '未配置',
        'Not verified': '未验证',
        'Not approved': '未批准',
        'Not merged': '未合并',
        'Not closed': '未关闭',
        'Not archived': '未归档',
        'Not pinned': '未置顶',
        'Not muted': '未静音',
        'Not subscribed': '未订阅',
        'Not shared': '未共享',
        'Not public': '未公开',
        'Not private': '未设为私有',
        'Not draft': '非草稿',
        'Not active': '未激活',
        'Not idle': '非空闲',
        'Not paused': '未暂停',
        'Not stopped': '未停止',
        'Not failed': '未失败',
        'Not completed': '未完成',
        'Not cancelled': '未取消',
        'Not queued': '未排队',
        'Not pending': '未待处理',
        'Not in progress': '未进行中',
        'Not blocked': '未阻止',
        'Not running': '未运行',
        'Not online': '不在线',
        'Not offline': '不在离线',
        'Not asleep': '未休眠',
        'Not waking': '未唤醒'
    };

    const roleLabels = {
        about: '关于',
        services: '服务',
        hide: '隐藏',
        hideOthers: '隐藏其他',
        unhide: '显示全部',
        quit: '退出',
        close: '关闭',
        undo: '撤销',
        redo: '重做',
        cut: '剪切',
        copy: '复制',
        paste: '粘贴',
        pasteAndMatchStyle: '粘贴并匹配样式',
        delete: '删除',
        selectAll: '全选',
        reload: '重新加载',
        forceReload: '强制重新加载',
        toggleDevTools: '开发者工具',
        resetZoom: '实际大小',
        zoomIn: '放大',
        zoomOut: '缩小',
        togglefullscreen: '切换全屏',
        minimize: '最小化',
        zoom: '缩放',
        front: '前置全部窗口',
        help: '帮助',
        window: '窗口',
        editMenu: '编辑',
        fileMenu: '文件',
        viewMenu: '视图',
        appMenu: '应用',
        toggleSpellChecker: '拼写检查',
        toggleTabBar: '标签栏',
        startSpeaking: '开始朗读',
        stopSpeaking: '停止朗读'
    };

    function translateNativeLabel(label) {
        if (typeof label !== 'string' || !label) return label;
        if (capyNativeDictionary[label]) return capyNativeDictionary[label];
        let m;
        if ((m = label.match(/^Tab\s+(\d+)$/))) return `标签页 ${m[1]}`;
        if ((m = label.match(/^Quit\s+(.+)$/))) return `退出 ${m[1]}`;
        if ((m = label.match(/^Stop\s+·\s*(.+)$/))) return `停止 · ${translateNativeLabel(m[1])}`;
        if ((m = label.match(/^Keeping awake\s+·\s*(.+)$/))) {
            const rest = m[1];
            const rm = rest.match(/^(\d+)\s+workspaces?\s+running$/);
            if (rm) return `保持唤醒 · ${rm[1]} 个工作区运行中`;
            if (/^recent activity$/i.test(rest)) return '保持唤醒 · 最近活动';
            return `保持唤醒 · ${translateNativeLabel(rest)}`;
        }
        if ((m = label.match(/^Grant\s+(.+?)…$/))) return `授予 ${m[1]}…`;
        if ((m = label.match(/^(\d+)\s+workspaces?\s+running$/))) return `${m[1]} 个工作区运行中`;
        if ((m = label.match(/^(\d+)\s+agents?\s+running$/))) return `${m[1]} 个智能体运行中`;
        if ((m = label.match(/^Open\s+(.+)$/)) && !/^Open (?:in|a|the|your|settings|thread|project|now|full|pane|desktop|installer)/i.test(label)) {
            return `打开 ${m[1]}`;
        }
        return label;
    }

    function translateTemplateItem(item) {
        if (!item || typeof item !== 'object') return item;
        if (Array.isArray(item)) return item.map(translateTemplateItem);
        const out = { ...item };
        if (typeof out.label === 'string') {
            out.label = translateNativeLabel(out.label);
        } else if (typeof out.role === 'string' && roleLabels[out.role]) {
            out.label = roleLabels[out.role];
        }
        if (out.role === 'editMenu' && !out.submenu) {
            out.label = out.label || '编辑';
            out.submenu = [
                { role: 'undo', label: '撤销' },
                { role: 'redo', label: '重做' },
                { type: 'separator' },
                { role: 'cut', label: '剪切' },
                { role: 'copy', label: '复制' },
                { role: 'paste', label: '粘贴' },
                { role: 'pasteAndMatchStyle', label: '粘贴并匹配样式' },
                { role: 'delete', label: '删除' },
                { role: 'selectAll', label: '全选' }
            ];
        }
        if (out.submenu) {
            out.submenu = translateTemplateItem(out.submenu);
        }
        return out;
    }

    if (Vu && typeof Vu.buildFromTemplate === 'function' && !Vu.__capyLocalized) {
        const originalBuildFromTemplate = Vu.buildFromTemplate.bind(Vu);
        Vu.buildFromTemplate = function(template) {
            try {
                return originalBuildFromTemplate(translateTemplateItem(template));
            } catch (e) {
                return originalBuildFromTemplate(template);
            }
        };
        Vu.__capyLocalized = true;
    }

    function translateDialogOptions(options) {
        if (!options || typeof options !== 'object') return options;
        const out = { ...options };
        if (typeof out.title === 'string') out.title = translateNativeLabel(out.title);
        if (typeof out.message === 'string') out.message = translateNativeLabel(out.message);
        if (typeof out.detail === 'string') out.detail = translateNativeLabel(out.detail);
        if (typeof out.buttonLabel === 'string') out.buttonLabel = translateNativeLabel(out.buttonLabel);
        if (typeof out.checkboxLabel === 'string') out.checkboxLabel = translateNativeLabel(out.checkboxLabel);
        if (Array.isArray(out.buttons)) out.buttons = out.buttons.map(translateNativeLabel);
        return out;
    }

    if (ua && !ua.__capyLocalized) {
        const originalShowMessageBox = ua.showMessageBox.bind(ua);
        ua.showMessageBox = function(a, b) {
            if (typeof a === 'object' && a !== null && b === undefined) {
                return originalShowMessageBox(translateDialogOptions(a));
            }
            if (typeof b === 'object' && b !== null) {
                return originalShowMessageBox(a, translateDialogOptions(b));
            }
            return originalShowMessageBox(a, b);
        };
        if (typeof ua.showMessageBoxSync === 'function') {
            const originalShowMessageBoxSync = ua.showMessageBoxSync.bind(ua);
            ua.showMessageBoxSync = function(a, b) {
                if (typeof a === 'object' && a !== null && b === undefined) {
                    return originalShowMessageBoxSync(translateDialogOptions(a));
                }
                if (typeof b === 'object' && b !== null) {
                    return originalShowMessageBoxSync(a, translateDialogOptions(b));
                }
                return originalShowMessageBoxSync(a, b);
            };
        }
        if (typeof ua.showOpenDialog === 'function') {
            const originalShowOpenDialog = ua.showOpenDialog.bind(ua);
            ua.showOpenDialog = function(a, b) {
                if (typeof a === 'object' && a !== null && b === undefined) {
                    return originalShowOpenDialog(translateDialogOptions(a));
                }
                if (typeof b === 'object' && b !== null) {
                    return originalShowOpenDialog(a, translateDialogOptions(b));
                }
                return originalShowOpenDialog(a, b);
            };
        }
        if (typeof ua.showSaveDialog === 'function') {
            const originalShowSaveDialog = ua.showSaveDialog.bind(ua);
            ua.showSaveDialog = function(a, b) {
                if (typeof a === 'object' && a !== null && b === undefined) {
                    return originalShowSaveDialog(translateDialogOptions(a));
                }
                if (typeof b === 'object' && b !== null) {
                    return originalShowSaveDialog(a, translateDialogOptions(b));
                }
                return originalShowSaveDialog(a, b);
            };
        }
        if (typeof ua.showErrorBox === 'function') {
            const originalShowErrorBox = ua.showErrorBox.bind(ua);
            ua.showErrorBox = function(title, content) {
                return originalShowErrorBox(translateNativeLabel(title), translateNativeLabel(content));
            };
        }
        ua.__capyLocalized = true;
    }
})();
