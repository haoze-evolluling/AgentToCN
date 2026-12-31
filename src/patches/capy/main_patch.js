// Capy Chinese Localization Engine - Native Main Process Patch
(function() {
    if (typeof Vu === 'undefined' || typeof ua === 'undefined') return;

    const { labels: capyNativeDictionary, roles: roleLabels, messages } = /*__CAPY_NATIVE__*/{};
    const format = (key, value) => messages[key].replace('$1', () => value);

    function translateNativeLabel(label) {
        if (typeof label !== 'string' || !label) return label;
        if (capyNativeDictionary[label]) return capyNativeDictionary[label];
        let m;
        if ((m = label.match(/^Tab\s+(\d+)$/))) return format('tab', m[1]);
        if ((m = label.match(/^Quit\s+(.+)$/))) return format('quit', m[1]);
        if ((m = label.match(/^Stop\s+·\s*(.+)$/))) return format('stop', translateNativeLabel(m[1]));
        if ((m = label.match(/^Keeping awake\s+·\s*(.+)$/))) {
            const rest = m[1];
            const rm = rest.match(/^(\d+)\s+workspaces?\s+running$/);
            if (rm) return format('awake', format('workspaces', rm[1]));
            if (/^recent activity$/i.test(rest)) return format('awake', messages.recent);
            return format('awake', translateNativeLabel(rest));
        }
        if ((m = label.match(/^Grant\s+(.+?)…$/))) return format('grant', m[1]);
        if ((m = label.match(/^(\d+)\s+workspaces?\s+running$/))) return format('workspaces', m[1]);
        if ((m = label.match(/^(\d+)\s+agents?\s+running$/))) return format('agents', m[1]);
        if ((m = label.match(/^Open\s+(.+)$/)) && !/^Open (?:in|a|the|your|settings|thread|project|now|full|pane|desktop|installer)/i.test(label)) {
            return format('open', m[1]);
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
            out.label = out.label || roleLabels.editMenu;
            out.submenu = [
                { role: 'undo' },
                { role: 'redo' },
                { type: 'separator' },
                { role: 'cut' },
                { role: 'copy' },
                { role: 'paste' },
                { role: 'pasteAndMatchStyle' },
                { role: 'delete' },
                { role: 'selectAll' }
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
