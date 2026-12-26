package patcher

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// 本文件移植 taekchef/claude-code-zh-cn 的 patch-cli.js 结构化补丁。
// 原始 JS 正则中的反引号在 Go 原始字符串里用 § 占位，编译前替换回反引号。

type ccPatcher struct {
	s     string
	count int
	logFn func(string)
}

func ccBT(s string) string {
	return strings.ReplaceAll(s, "§", "`")
}

func (p *ccPatcher) tryReplace(from, to string) bool {
	if strings.Contains(p.s, from) {
		p.s = strings.ReplaceAll(p.s, from, to)
		p.count++
		return true
	}
	return false
}

func (p *ccPatcher) tryRegexReplace(pattern string, repl func(m regexp2.Match) string) bool {
	re, err := regexp2.Compile(pattern, 0)
	if err != nil {
		if p.logFn != nil {
			p.logFn(fmt.Sprintf("    [!] 跳过无效结构规则: %v", err))
		}
		return false
	}
	re.MatchTimeout = 5 * time.Second
	hit := false
	out, err := re.ReplaceFunc(p.s, func(m regexp2.Match) string {
		res := repl(m)
		if res != m.String() {
			hit = true
		}
		return res
	}, 0, -1)
	if err != nil {
		if p.logFn != nil {
			p.logFn(fmt.Sprintf("    [!] 结构规则执行失败: %v", err))
		}
		return false
	}
	if hit {
		p.s = out
		p.count++
	}
	return hit
}

func ccGroup(m regexp2.Match, n int) string {
	g := m.GroupByNumber(n)
	if g == nil {
		return ""
	}
	return g.String()
}

func (p *ccPatcher) applyStructuralPatches() {
	steps := []func(){
		p.installStatuslinePromptPathGuard,
		p.installStatuslineCommandPromptPathGuard,
		p.installDurationFormatterLocalization,
		p.installIssue80VisibleResidueLocalization,
		p.installEffortAndWorkflowFooterLocalization,
		p.installCommonVisibleResidueLocalization,
		p.installWorkflowLifecycleResidueLocalization,
		p.installCli226DisplayDeltaLocalization,
		p.installTurnDurationBackgroundLocalization,
		p.installPastedTextProtocolRepair,
		p.installRunningDisplayLocalization,
		p.installVisibleLineCountLocalization,
		p.installCli233DisplayResidueLocalization,
		p.installGoalActiveIndicatorLocalization,
		p.installGoalDisplayLocalization,
		p.installGoalCommandMessageLocalization,
		p.installBackgroundCommandNotificationLocalization,
		p.installContextGroupingLocalization,
		p.installPressEnterContinuationLocalization,
		p.installStatusbarToolActivityLocalization,
		p.installConfigRemainderLocalization,
		p.installErrorTemplateLocalization,
		p.installCli233ResidualUILocalization,
	}
	for _, step := range steps {
		func() {
			defer func() {
				if r := recover(); r != nil && p.logFn != nil {
					p.logFn(fmt.Sprintf("    [!] 结构补丁异常已跳过: %v", r))
				}
			}()
			step()
		}()
	}
	p.applyMainStructuralPatches()
}

func (p *ccPatcher) installStatuslinePromptPathGuard() {
	source := "Your job is to create or update the statusLine command in the user's Claude Code settings.\n\nWhen asked to convert the user's shell PS1 configuration, follow these steps:"
	replacement := "Your job is to create or update the statusLine command in the user's Claude Code settings.\n\nPath handling for tools:\n- Use shell-relative paths exactly as written when calling tools: ~/.zshrc, ~/.bashrc, ~/.bash_profile, ~/.profile, and ~/.claude/settings.json.\n- Never invent or guess an absolute /Users/... path; the host resolves ~ for the current user.\n\nWhen asked to convert the user's shell PS1 configuration, follow these steps:"
	p.tryReplace(source, replacement)
}

func (p *ccPatcher) installStatuslineCommandPromptPathGuard() {
	guard := ` CRITICAL TOOL PATH RULE: use only ~/.zshrc, ~/.bashrc, ~/.bash_profile, ~/.profile, and ~/.claude/settings.json when calling Read, Edit, or Write; never use an absolute /Users/... path.`
	p.tryRegexReplace(ccBT(`§Create an \$\{([^}]+)\} with subagent_type "statusline-setup" and the prompt "\$\{([^}]+)\}"§`), func(m regexp2.Match) string {
		if strings.Contains(m.String(), "CRITICAL TOOL PATH RULE") {
			return m.String()
		}
		return "`Create an ${" + ccGroup(m, 1) + `} with subagent_type "statusline-setup" and the prompt "${` + ccGroup(m, 2) + "}" + guard + "\"`"
	})
}

func (p *ccPatcher) installDurationFormatterLocalization() {
	signature := regexp.MustCompile(`function\s+[A-Za-z0-9_$]+\([^)]*\)\{if\([A-Za-z0-9_$]+<60000\)`)
	offset := 0
	for {
		loc := signature.FindStringIndex(p.s[offset:])
		if loc == nil {
			break
		}
		fnStart := offset + loc[0]
		bodyStart := strings.IndexByte(p.s[fnStart:], '{')
		if bodyStart < 0 {
			offset = fnStart + 1
			continue
		}
		bodyStart += fnStart
		depth := 0
		fnEnd := -1
		for i := bodyStart; i < len(p.s); i++ {
			if p.s[i] == '{' {
				depth++
			} else if p.s[i] == '}' {
				depth--
			}
			if depth == 0 {
				fnEnd = i
				break
			}
		}
		if fnEnd < 0 {
			offset = fnStart + 1
			continue
		}
		fn := p.s[fnStart : fnEnd+1]
		if !strings.Contains(fn, "mostSignificantOnly") || !strings.Contains(fn, "toFixed(1)") || !strings.Contains(fn, "Math.floor") {
			offset = fnStart + 1
			continue
		}
		localized := fn
		localized = strings.ReplaceAll(localized, `"0s"`, `"0秒"`)
		localized = regexp.MustCompile(`}d\s+\$\{`).ReplaceAllString(localized, "}天${")
		localized = regexp.MustCompile(`}h\s+\$\{`).ReplaceAllString(localized, "}时${")
		localized = regexp.MustCompile(`}m\s+\$\{`).ReplaceAllString(localized, "}分${")
		localized = strings.ReplaceAll(localized, "}d", "}天")
		localized = strings.ReplaceAll(localized, "}h", "}时")
		localized = strings.ReplaceAll(localized, "}m", "}分")
		localized = strings.ReplaceAll(localized, "}s", "}秒")
		if localized != fn {
			p.s = p.s[:fnStart] + localized + p.s[fnEnd+1:]
			p.count++
			offset = fnStart + len(localized)
		} else {
			offset = fnStart + 1
		}
	}
}

func (p *ccPatcher) installIssue80VisibleResidueLocalization() {
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),null,"Install the ",\1\.createElement\(\2,\{color:"ide"\},([A-Za-z0-9_$]+)\)," plugin from the JetBrains Marketplace:"," ",\1\.createElement\(\2,\{bold:!0\},"https:\/\/docs\.claude\.com\/s\/claude-code-jetbrains"\)\)`, func(m regexp2.Match) string {
		f, c, ide := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3)
		return f + ".createElement(" + c + `,null,"从 JetBrains Marketplace 安装 ",` + f + ".createElement(" + c + `,{color:"ide"},` + ide + `)," 插件："," ",` + f + ".createElement(" + c + `,{bold:!0},"https://docs.claude.com/s/claude-code-jetbrains"))`
	})
	p.tryRegexReplace(ccBT(`let ([A-Za-z0-9_$]+)=§Set model to \$\{([^}]+)\}\$\{([^}]+)\?" and saved as your default for new sessions":" for this session only"\}§`), func(m regexp2.Match) string {
		return "let " + ccGroup(m, 1) + "=`已切换模型为 ${" + ccGroup(m, 2) + "}${" + ccGroup(m, 3) + `?"，并已保存为新会话默认模型":"（仅本次会话）"}` + "`"
	})
	p.tryRegexReplace(ccBT(`(\blet\s+|,)([A-Za-z0-9_$]+)=§Model set to \$\{([^}]+)\}\$\{([^}]+)\?" and saved as your default for new sessions":" for this session only"\}§`), func(m regexp2.Match) string {
		return ccGroup(m, 1) + ccGroup(m, 2) + "=`已切换模型为 ${" + ccGroup(m, 3) + "}${" + ccGroup(m, 4) + `?"，并已保存为新会话默认模型":"（仅本次会话）"}` + "`"
	})
	p.tryRegexReplace(ccBT(`([A-Za-z0-9_$]+)\(§Set model to \$\{([^}]+)\}§\)`), func(m regexp2.Match) string {
		return ccGroup(m, 1) + "(`已切换模型为 ${" + ccGroup(m, 2) + "}`)"
	})
	p.tryRegexReplace(ccBT(`return§Review the current diff for correctness bugs and reuse\/simplification\/efficiency cleanups at the given effort level \(low\/medium: fewer, high-confidence findings; high\\u2192max: broader coverage, may include uncertain findings\$\{([\s\S]*?)\}\)\. Pass --comment to post findings as inline PR comments, or --fix to apply the findings to the working tree after the review\.§`), func(m regexp2.Match) string {
		ultra := ccGroup(m, 1)
		ultra = strings.ReplaceAll(ultra, "; ultra: deep multi-agent review in the cloud", "；ultra：云端深度多 Agent review")
		ultra = strings.ReplaceAll(ultra, " (requires claude.ai account access)", "（需要 claude.ai 账号权限）")
		return "return`审查当前 diff 的正确性问题，以及复用性、简化和效率改进；按指定 effort 级别执行（low/medium：只报更少、更高置信的问题；high→max：覆盖更广，可能包含不确定问题${" + ultra + "}）。传 --comment 可将发现发布为 PR 行内评论，传 --fix 可在 review 后把发现应用到工作区。`"
	})
}

func (p *ccPatcher) installEffortAndWorkflowFooterLocalization() {
	p.tryRegexReplace(ccBT(`§\$\{([^§]+?)\} to adjust \\xB7 \$\{([^§]+?)\} to confirm \\xB7 \$\{([^§]+?)\} to cancel§`), func(m regexp2.Match) string {
		return "`${" + ccGroup(m, 1) + "} 调整 · ${" + ccGroup(m, 2) + "} 确认 · ${" + ccGroup(m, 3) + "} 取消`"
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+)\.createElement\(([A-Za-z0-9_$]+),null,\1\.createElement\(([A-Za-z0-9_$]+),\{chord:\["left","right"\],action:"adjust"\}\),\1\.createElement\(\3,\{chord:"enter",action:"confirm"\}\),\1\.createElement\(\3,\{chord:"escape",action:"cancel"\}\)\)`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + ".createElement(" + ccGroup(m, 2) + `,null,"←/→ 调整 · Enter 确认 · Esc 取消")`
	})
	p.tryRegexReplace(`(?:[A-Za-z0-9_$]+\.)?[A-Za-z0-9_$]+\.createElement\(([A-Za-z0-9_$]+),\{chord:"escape",action:"close"\}\)`, func(m regexp2.Match) string {
		return `"Esc 关闭"`
	})
}

func (p *ccPatcher) installCommonVisibleResidueLocalization() {
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([A-Za-z0-9_$]+),null,\1\.createElement\(([A-Za-z0-9_$]+),\{chord:"enter",action:"confirm"\}\),\1\.createElement\(\3,\{chord:"escape",action:"cancel"\}\)\)`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + ".createElement(" + ccGroup(m, 2) + `,null,"Enter 确认","Esc 取消")`
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([A-Za-z0-9_$]+),null,\1\.createElement\(([A-Za-z0-9_$]+),\{chord:"enter",action:"confirm"\}\),\1\.createElement\([A-Za-z0-9_$]+,\{action:"confirm:no",context:"Confirmation",fallback:"Esc",description:"cancel"\}\)\)`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + ".createElement(" + ccGroup(m, 2) + `,null,"Enter 确认","Esc 取消")`
	})
	p.tryRegexReplace(`" for agents"`, func(m regexp2.Match) string { return `" 查看 Agent"` })
	p.tryRegexReplace(`"for agents"`, func(m regexp2.Match) string { return `"查看 Agent"` })
	p.tryRegexReplace(`"again "`, func(m regexp2.Match) string { return `"再次 "` })
}

func (p *ccPatcher) installWorkflowLifecycleResidueLocalization() {
	p.tryRegexReplace(ccBT(`§Dynamic workflow requested for this turn\$\{([A-Za-z0-9_$]+)\?§ \\xB7 \$\{\1\} to ignore§:""\}§`), func(m regexp2.Match) string {
		k := ccGroup(m, 1)
		return "`本轮已请求动态工作流${" + k + "?` · ${" + k + "} 忽略`:\"\"}`"
	})
	p.tryRegexReplace(ccBT(`§Ultracode keyword ignored for this prompt\$\{([A-Za-z0-9_$]+)\?§ \\xB7 \$\{\1\} to undo§:""\}§`), func(m regexp2.Match) string {
		k := ccGroup(m, 1)
		return "`已忽略本条提示词中的 Ultracode 关键词${" + k + "?` · ${" + k + "} 撤销`:\"\"}`"
	})
}

func (p *ccPatcher) installCli226DisplayDeltaLocalization() {
	p.tryRegexReplace(`(\{chord:"b",action:)"mark bad"(\})`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"标记为不良"` + ccGroup(m, 2)
	})
	unknownModelNoticeSource := `function q9v(e,t,r){let{source:n,window:o}=Nq(e,t,r);if(n!=="unknown-model")return null;let i=Jmf(e),s=te.CLAUDE_CODE_MAX_CONTEXT_TOKENS;if(i&&s!==void 0&&s>0)return null;let a=[];if(!Jne())a.push("append [1m] to the model name for 1M");if(i)a.push("set CLAUDE_CODE_MAX_CONTEXT_TOKENS to its real window");let l=a.length>0?` + "`If the model accepts more, ${a.join(\", or \")}; to make it recognized, `" + `:"To make it recognized, ";return` + "`\"${e}\" is not a model this version of Claude Code recognizes, so auto-compact will keep this session within ${Ua(o)} tokens (the context window it assumes). ${l}map it in the modelOverrides setting or update Claude Code; CLAUDE_CODE_DISABLE_UNKNOWN_MODEL_WINDOW_ENFORCEMENT=1 restores the previous wait-for-the-API behavior.`" + `}`
	unknownModelNoticeLocalized := `function q9v(e,t,r){let{source:n,window:o}=Nq(e,t,r);if(n!=="unknown-model")return null;let i=Jmf(e),s=te.CLAUDE_CODE_MAX_CONTEXT_TOKENS;if(i&&s!==void 0&&s>0)return null;let a=[];if(!Jne())a.push("在模型名称后附加 [1m] 以启用 1M");if(i)a.push("将 CLAUDE_CODE_MAX_CONTEXT_TOKENS 设为该模型的真实窗口");let l=a.length>0?` + "`如果模型支持更大的窗口，请${a.join(\"，或\")}；如需让 Claude Code 识别该模型，请`" + `:"如需让 Claude Code 识别该模型，请";return` + "`\"${e}\" 不是此版本 Claude Code 可识别的模型，因此自动压缩会将本会话限制在 ${Ua(o)} 个 token 内（这是它假定的上下文窗口）。${l}在 modelOverrides 设置中映射该模型，或更新 Claude Code；设置 CLAUDE_CODE_DISABLE_UNKNOWN_MODEL_WINDOW_ENFORCEMENT=1 可恢复此前等待 API 返回的行为。`" + `}`
	if strings.Count(p.s, unknownModelNoticeSource) == 1 {
		p.tryReplace(unknownModelNoticeSource, unknownModelNoticeLocalized)
	}
}

func (p *ccPatcher) installTurnDurationBackgroundLocalization() {
	p.tryRegexReplace(`(\\xB7 \$\{[^}]+\}) still running`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + " 仍在运行"
	})
}

func (p *ccPatcher) installPastedTextProtocolRepair() {
	p.tryRegexReplace(ccBT(`(§\[Pasted text #\$\{[A-Za-z0-9_$]+\} \+\$\{[A-Za-z0-9_$]+\} )行(\]§)`), func(m regexp2.Match) string {
		return ccGroup(m, 1) + "lines" + ccGroup(m, 2)
	})
}

func (p *ccPatcher) installRunningDisplayLocalization() {
	p.tryRegexReplace(`(children:)"Running\\u2026( ?")`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"运行中…` + ccGroup(m, 2)
	})
	p.tryRegexReplace(ccBT(`(\?§运行中 \$\{[^}]+\}\(\$\{[^}]+\}\)\\u2026§:)§Running\\u2026§`), func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"运行中…"`
	})
}

func (p *ccPatcher) installVisibleLineCountLocalization() {
	p.tryRegexReplace(ccBT(`(function [A-Za-z0-9_$]+\(([A-Za-z0-9_$]+),([A-Za-z0-9_$]+)="line"\)\{if\(\2<=0\)return"";return§)(\\u2026|…) \+\$\{\2\} \$\{[A-Za-z0-9_$]+\(\2,\3\)\}(§\})`), func(m regexp2.Match) string {
		return ccGroup(m, 1) + ccGroup(m, 4) + " +${" + ccGroup(m, 2) + "} 行" + ccGroup(m, 5)
	})
}

func (p *ccPatcher) installCli233DisplayResidueLocalization() {
	p.tryRegexReplace(`"Waiting for API response"`, func(m regexp2.Match) string { return `"等待 API 响应"` })
	p.tryRegexReplace(`children:\[" \\xB7 will retry in ",([A-Za-z0-9_$]+)," \\xB7 check your network"\]`, func(m regexp2.Match) string {
		return `children:[" \xB7 将在 ",` + ccGroup(m, 1) + `," 后重试 \xB7 请检查网络"]`
	})
	p.tryRegexReplace(`\$\{([A-Za-z0-9_$]+)\} to expand`, func(m regexp2.Match) string {
		return "${" + ccGroup(m, 1) + "} 展开"
	})
	p.tryRegexReplace(`(function [A-Za-z0-9_$]+\(\)\{let [A-Za-z0-9_$]+=\w+\.c\(3\),[A-Za-z0-9_$]+=\w+\.useContext\([A-Za-z0-9_$]+\),[A-Za-z0-9_$]+=\w+\.useContext\([A-Za-z0-9_$]+\),[A-Za-z0-9_$]+=ox\("app:toggleTranscript","Global","ctrl\+o"\);if\([A-Za-z0-9_$]+\|\|[A-Za-z0-9_$]+\)\{return null\}[\s\S]*?chord:[A-Za-z0-9_$]+,action:)"expand"`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"展开"`
	})
}

func (p *ccPatcher) installGoalActiveIndicatorLocalization() {
	p.tryRegexReplace(`(children:\[[\s\S]{0,300}?)"/goal active"(,[A-Za-z0-9_$]+\]\})`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"/goal 已启用"` + ccGroup(m, 2)
	})
}

func (p *ccPatcher) installGoalDisplayLocalization() {
	p.tryRegexReplace(`"Goal could not be achieved"`, func(m regexp2.Match) string { return `"未能达成目标"` })
	p.tryRegexReplace(`"Goal achieved"`, func(m regexp2.Match) string { return `"目标已达成"` })
	p.tryRegexReplace(`"Goal not yet met\\u2026 continuing"`, func(m regexp2.Match) string { return `"目标尚未达成…继续执行"` })
	p.tryRegexReplace(`children:\["Goal: ",([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)?)\]`, func(m regexp2.Match) string {
		return `children:["目标：",` + ccGroup(m, 1) + `]`
	})
	p.tryRegexReplace(ccBT(`(case"goal_status"[\s\S]*?\.tokens!==void 0\)\{[A-Za-z0-9_$]+\.push\(§\$\{[A-Za-z0-9_$]+\} tokens§\)\})`), func(m regexp2.Match) string {
		return strings.Replace(ccGroup(m, 1), " tokens`)", " 个 token`)", 1)
	})
}

func (p *ccPatcher) installGoalCommandMessageLocalization() {
	p.tryRegexReplace(ccBT(`§Goal set: \$\{([A-Za-z0-9_$]+)\}§`), func(m regexp2.Match) string {
		return "`目标已设置：${" + ccGroup(m, 1) + "}`"
	})
	p.tryRegexReplace(ccBT(`§Goal cleared: \$\{([A-Za-z0-9_$]+)\}§`), func(m regexp2.Match) string {
		return "`目标已清除：${" + ccGroup(m, 1) + "}`"
	})
	p.tryReplace(`"No goal set"`, `"尚未设置目标"`)
	p.tryRegexReplace(ccBT(`§Goal active: \$\{([A-Za-z0-9_$]+\.condition)\} \(\$\{([A-Za-z0-9_$]+)\}\)\$\{([A-Za-z0-9_$]+)\}§`), func(m regexp2.Match) string {
		return "`目标执行中：${" + ccGroup(m, 1) + "}（${" + ccGroup(m, 2) + "}）${" + ccGroup(m, 3) + "}`"
	})
	p.tryRegexReplace(ccBT(`§Goal condition is limited to \$\{([A-Za-z0-9_$]+)\} characters \(got \$\{([A-Za-z0-9_$]+\.length)\}\)§`), func(m regexp2.Match) string {
		return "`目标条件的字符数限制为 ${" + ccGroup(m, 1) + "} 个字符（当前 ${" + ccGroup(m, 2) + "} 个）`"
	})
	p.tryRegexReplace(ccBT(`§Goal cleared after an unrecoverable error \(\$\{([A-Za-z0-9_$]+)\}\): "(\$\{[^§]*\})"\. Run \/goal again to continue\.§`), func(m regexp2.Match) string {
		return "`目标已清除（由于不可恢复的错误 ${" + ccGroup(m, 1) + "}）：\"" + ccGroup(m, 2) + "\"。请重新运行 /goal 继续。`"
	})
}

func (p *ccPatcher) installBackgroundCommandNotificationLocalization() {
	p.tryRegexReplace(ccBT(`"\$\{([A-Za-z0-9_$]+)\}" completed\$\{([A-Za-z0-9_$]+)!==void 0\?§ \(exit code \$\{([A-Za-z0-9_$]+)\}\)§:""\}`), func(m regexp2.Match) string {
		return `"${` + ccGroup(m, 1) + `}" 已完成${` + ccGroup(m, 2) + "!==void 0?`（退出码 ${" + ccGroup(m, 3) + "}`:\"\"}"
	})
	p.tryRegexReplace(ccBT(`"\$\{([A-Za-z0-9_$]+)\}" failed\$\{([A-Za-z0-9_$]+)!==void 0\?§ with exit code \$\{([A-Za-z0-9_$]+)\}§:""\}`), func(m regexp2.Match) string {
		return `"${` + ccGroup(m, 1) + `}" 失败${` + ccGroup(m, 2) + "!==void 0?`（退出码 ${" + ccGroup(m, 3) + "}`:\"\"}"
	})
	p.tryRegexReplace(ccBT(`"\$\{([A-Za-z0-9_$]+)\}" was stopped§`), func(m regexp2.Match) string {
		return `"${` + ccGroup(m, 1) + `}" 已停止` + "`"
	})
	p.tryRegexReplace(ccBT(`"\$\{([A-Za-z0-9_$]+)\}" appears to be waiting for interactive input§`), func(m regexp2.Match) string {
		return `"${` + ccGroup(m, 1) + `}" 似乎在等待交互输入` + "`"
	})
}

func (p *ccPatcher) installContextGroupingLocalization() {
	p.tryRegexReplace(`case"userSettings":return"User";case"projectSettings":return"Project";case"localSettings":return"Local";case"flagSettings":return"Flag";case"policySettings":return"Managed";case"plugin":return"Plugin";case"built-in":return"Built-in";case"mcp":return"MCP";case"memoryStore":return"Memory store";case"syncedSkills":return ([A-Za-z0-9_$]+)`, func(m regexp2.Match) string {
		return `case"userSettings":return"用户";case"projectSettings":return"项目";case"localSettings":return"本地";case"flagSettings":return"标志";case"policySettings":return"托管";case"plugin":return"插件";case"built-in":return"内置";case"mcp":return"MCP";case"memoryStore":return"记忆存储";case"syncedSkills":return ` + ccGroup(m, 1)
	})
	p.tryRegexReplace(`case"flagged":return"Flagged";case"project":return"Project";case"local":return"Local";case"user":return"User";case"enterprise":return"Enterprise";case"managed":return"Managed";case"builtin":case"dynamic":return"Built-in";case"skills":return"Skills"`, func(m regexp2.Match) string {
		return `case"flagged":return"已标记";case"project":return"项目";case"local":return"本地";case"user":return"用户";case"enterprise":return"企业";case"managed":return"托管";case"builtin":case"dynamic":return"内置";case"skills":return"技能"`
	})
	p.tryRegexReplace(`var [A-Za-z0-9_$]+="claude\.ai sync"`, func(m regexp2.Match) string {
		return strings.Replace(m.String(), `"claude.ai sync"`, `"claude.ai 同步"`, 1)
	})
	p.tryRegexReplace(`\["Project","User",([A-Za-z0-9_$]+),"Managed","Plugin","MCP","Built-in"\]`, func(m regexp2.Match) string {
		return `["项目","用户",` + ccGroup(m, 1) + `,"托管","插件","MCP","内置"]`
	})
	p.tryRegexReplace(`\{dimColor:!0,children:"Available"\}`, func(m regexp2.Match) string { return `{dimColor:!0,children:"可用"}` })
	p.tryRegexReplace(`\{dimColor:!0,children:"Loaded"\}`, func(m regexp2.Match) string { return `{dimColor:!0,children:"已加载"}` })
}

func (p *ccPatcher) installPressEnterContinuationLocalization() {
	p.tryRegexReplace(`(children:\[)"Press ",([A-Za-z0-9_$]+\.jsx\([A-Za-z0-9_$]+,\{bold:!0,children:"Enter"\}\),)" to continue\."\]`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"按 ",` + ccGroup(m, 2) + `" 继续。"]`
	})
	p.tryRegexReplace(`(children:\[)"Couldn't start your trial\. Press ",([A-Za-z0-9_$]+\.jsx\([A-Za-z0-9_$]+,\{bold:!0,children:"Enter"\}\),)" to continue\."\]`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"无法开始试用。按 ",` + ccGroup(m, 2) + `" 继续。"]`
	})
	p.tryRegexReplace(`(children:\[)"Press ",([A-Za-z0-9_$]+\.jsx\([A-Za-z0-9_$]+,\{bold:!0,children:"Enter"\}\),)" to retry\."\]`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `"按 ",` + ccGroup(m, 2) + `" 重试。"]`
	})
	p.tryRegexReplace(`\["Press ",([A-Za-z0-9_$]+\.[A-Za-z0-9_$]+)," again to exit"\]`, func(m regexp2.Match) string {
		return `["再按 ",` + ccGroup(m, 1) + `," 退出"]`
	})
}

func (p *ccPatcher) installStatusbarToolActivityLocalization() {
	p.tryRegexReplace(`([A-Za-z0-9_$]+)\?"Thinking":"Thought"`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `?"思考中":"思考"`
	})
	p.tryRegexReplace(`children:\[([A-Za-z0-9_$]+)," for ",([A-Za-z0-9_$]+)\]\},"thought"`, func(m regexp2.Match) string {
		return `children:[` + ccGroup(m, 1) + `,"（",` + ccGroup(m, 2) + `,"）"]},"thought"`
	})
	p.tryRegexReplace(`ye\("mem-search",([A-Za-z0-9_$]+)\?"searching":"searched","memories"\)`, func(m regexp2.Match) string {
		return `ye("mem-search",` + ccGroup(m, 1) + `?"正在搜索":"已搜索","条记忆")`
	})
	yeVerbs := [][4]string{
		{"searching for", "searched for", "正在搜索", "已搜索"},
		{"editing", "edited", "正在编辑", "已编辑"},
		{"publishing", "published", "正在发布", "已发布"},
		{"recalling", "recalled", "正在回忆", "已回忆"},
		{"searching", "searched", "正在搜索", "已搜索"},
		{"listing", "listed", "正在列出", "已列出"},
		{"running", "ran", "正在运行", "已运行"},
		{"calling", "called", "正在调用", "已调用"},
		{"writing", "wrote", "正在写入", "已写入"},
		{"making", "made", "正在创建", "已创建"},
		{"reading", "read", "正在读取", "已读取"},
	}
	for _, v := range yeVerbs {
		pat := `([A-Za-z0-9_$]+)\?"` + v[0] + `":"` + v[1] + `"`
		zhP, zhPast := v[2], v[3]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			return ccGroup(m, 1) + `?"` + zhP + `":"` + zhPast + `"`
		})
	}
	p.tryRegexReplace(`([A-Za-z0-9_$]+)\?"REPL'ing":"REPL'd"`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `?"正在REPL":"已REPL"`
	})
	activityVerbs := [][6]string{
		{"Searching for", "searching for", "Searched for", "searched for", "正在搜索", "已搜索"},
		{"Recalling", "recalling", "Recalled", "recalled", "正在回忆", "已回忆"},
		{"Searching", "searching", "Searched", "searched", "正在搜索", "已搜索"},
		{"Writing", "writing", "Wrote", "wrote", "正在写入", "已写入"},
		{"Reading", "reading", "Read", "read", "正在读取", "已读取"},
		{"Listing", "listing", "Listed", "listed", "正在列出", "已列出"},
	}
	for _, v := range activityVerbs {
		pat := `([A-Za-z0-9_$]+)===0\?"` + v[0] + `":"` + v[1] + `":\1===0\?"` + v[2] + `":"` + v[3] + `"`
		zhP, zhPast := v[4], v[5]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			x := ccGroup(m, 1)
			return x + `===0?"` + zhP + `":"` + zhP + `":` + x + `===0?"` + zhPast + `":"` + zhPast + `"`
		})
	}
	activityVerbs224 := [][6]string{
		{"Searching for", "searching for", "Searched for", "searched for", "正在搜索", "已搜索"},
		{"Searching", "searching", "Searched", "searched", "正在搜索", "已搜索"},
		{"Recalling", "recalling", "Recalled", "recalled", "正在回忆", "已回忆"},
		{"Writing", "writing", "Wrote", "wrote", "正在写入", "已写入"},
		{"Reading", "reading", "Read", "read", "正在读取", "已读取"},
		{"Listing", "listing", "Listed", "listed", "正在列出", "已列出"},
	}
	for _, v := range activityVerbs224 {
		pat := `([A-Za-z0-9_$]+)\?([^"]*?)\?"` + v[0] + `":"` + v[1] + `":\2\?"` + v[2] + `":"` + v[3] + `"`
		zhP, zhPast := v[4], v[5]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			x, cond := ccGroup(m, 1), ccGroup(m, 2)
			return x + "?" + cond + `?"` + zhP + `":"` + zhP + `":` + cond + `?"` + zhPast + `":"` + zhPast + `"`
		})
	}
	p.tryRegexReplace(`([A-Za-z0-9_$]+)\?"Recalling":"Recalled":\1\?"Remembering":"Remembered"`, func(m regexp2.Match) string {
		x := ccGroup(m, 1)
		return x + `?"正在回忆":"已回忆":` + x + `?"正在记住":"已记住"`
	})
	statusNouns := [][3]string{
		{"file", "files", "个文件"}, {"pattern", "patterns", "个匹配"}, {"memory", "memories", "条记忆"},
		{"tool", "tools", "个工具"}, {"agent", "agents", "个 Agent"}, {"time", "times", "次"},
		{"directory", "directories", "个目录"},
	}
	for _, v := range statusNouns {
		pat := `children:([A-Za-z0-9_$]+)\)\}," ",\1===1\?"` + v[0] + `":"` + v[1] + `"`
		zh := v[2]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			x := ccGroup(m, 1)
			return "children:" + x + `)}," ",` + x + `===1?"` + zh + `":"` + zh + `"`
		})
	}
	for _, v := range statusNouns {
		pat := `([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)?)===1\?"` + v[0] + `":"` + v[1] + `"`
		zh := v[2]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			return ccGroup(m, 1) + `===1?"` + zh + `":"` + zh + `"`
		})
	}
	p.tryRegexReplace(`" scratchpad"," ",([A-Za-z0-9_$]+)===1\?"edit":"edits"`, func(m regexp2.Match) string { return `" 个 scratchpad 修改"` })
	p.tryRegexReplace(`" shell"," ",([A-Za-z0-9_$]+)===1\?"command":"commands"`, func(m regexp2.Match) string { return `" 个 shell 命令"` })
	p.tryRegexReplace(`" team"," ",([A-Za-z0-9_$]+)===1\?"memory":"memories"`, func(m regexp2.Match) string { return `" 条团队记忆"` })
	activityNouns := [][3]string{
		{"file", "files", "个文件"}, {"pattern", "patterns", "个匹配"}, {"memory", "memories", "条记忆"},
		{"time", "times", "次"}, {"directory", "directories", "个目录"},
	}
	for _, v := range activityNouns {
		pat := `\$\{([A-Za-z0-9_$]+)\}\s+\$\{([A-Za-z0-9_$]+)===1\?"` + v[0] + `":"` + v[1] + `"\}`
		zh := v[2]
		p.tryRegexReplace(pat, func(m regexp2.Match) string {
			return "${" + ccGroup(m, 1) + "} " + zh
		})
	}
	p.tryRegexReplace(ccBT(`\$\{([A-Za-z0-9_$]+)\} team memories§`), func(m regexp2.Match) string {
		return "${" + ccGroup(m, 1) + "} 条团队记忆`"
	})
	p.tryRegexReplace(`team \$\{([A-Za-z0-9_$]+)===1\?"memory":"memories"\}`, func(m regexp2.Match) string { return "条团队记忆" })
	p.tryRegexReplace(ccBT(`\$\{([A-Za-z0-9_$]+)\} memories§`), func(m regexp2.Match) string {
		return "${" + ccGroup(m, 1) + "} 条记忆`"
	})
	p.tryRegexReplace(`team \$\{([A-Za-z0-9_$]+)===1\?(?:"memory":"memories"|"条记忆":"条记忆")\}`, func(m regexp2.Match) string { return "条团队记忆" })
	p.tryReplace(`let Oe={committed:"committed",amended:"amended commit","cherry-picked":"cherry-picked"}`, `let Oe={committed:"已提交",amended:"已修订提交","cherry-picked":"已拣选提交"}`)
	p.tryReplace(`ye("push","pushed to",`, `ye("push","推送到",`)
	p.tryReplace(`let Oe={merged:"merged",rebased:"rebased onto"}`, `let Oe={merged:"已合并",rebased:"已变基到"}`)
	p.tryReplace(`let Oe={created:"created",edited:"edited",merged:"merged",commented:"commented on",closed:"closed",ready:"marked ready",draft:"marked draft","auto-merge-enabled":"enabled auto-merge on","auto-merge-disabled":"disabled auto-merge on"}`, `let Oe={created:"已创建",edited:"已编辑",merged:"已合并",commented:"评论了",closed:"已关闭",ready:"已标记就绪",draft:"已标记草稿","auto-merge-enabled":"已开启自动合并","auto-merge-disabled":"已关闭自动合并"}`)
	p.tryRegexReplace(`"Ran ",([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)+)," ","PreToolUse ",\1===1\?"hook":"hooks"`, func(m regexp2.Match) string {
		return `"已运行 ",` + ccGroup(m, 1) + `," 个 PreToolUse Hook"`
	})
	p.tryRegexReplace(`"Ran ",([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)+)," PreToolUse"," ",\1===1\?"hook":"hooks"`, func(m regexp2.Match) string {
		return `"已运行 ",` + ccGroup(m, 1) + `," 个 PreToolUse Hook"`
	})
	p.tryRegexReplace(`children:([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)?)\}\)," PreToolUse"," ",\1===1\?"hook":"hooks"`, func(m regexp2.Match) string {
		return "children:" + ccGroup(m, 1) + `})," 个 PreToolUse Hook"`
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+)===1\?"hook":"hooks"`, func(m regexp2.Match) string {
		return ccGroup(m, 1) + `===1?"个 Hook":"个 Hook"`
	})
	p.tryRegexReplace(`"Ran ",([A-Za-z0-9_$]+)," ",([A-Za-z0-9_$]+(?:\.[A-Za-z0-9_$]+)?)," ",([A-Za-z0-9_$]+),""`, func(m regexp2.Match) string {
		return `"已运行 ",` + ccGroup(m, 1) + `," 个 ",` + ccGroup(m, 2) + `," Hook",""`
	})
}

func (p *ccPatcher) installConfigRemainderLocalization() {
	configLabels := [][2]string{
		{"Theme", "主题"}, {"Local notifications", "本地通知"}, {"Output style", "输出风格"},
		{"Language", "语言"}, {"Model", "模型"}, {"Artifacts", "工件"},
		{"Ultracode keyword trigger", "Ultracode 关键词触发"}, {"Worktree base ref", "Worktree 基准引用"},
		{"Skip the /copy picker", "跳过 /copy 选择器"}, {"Open agents view by default", "默认打开 Agent 视图"},
		{"Question auto-continue timeout", "问题自动继续超时"}, {"Precompute compaction", "预计算压缩"},
		{"Show message timestamps", "显示消息时间戳"}, {"Push when actions required", "需要操作时推送"},
		{"Push when Claude decides", "Claude 决定时推送"},
	}
	for _, pair := range configLabels {
		p.tryReplace(`label:"`+pair[0]+`"`, `label:"`+pair[1]+`"`)
	}
	p.tryReplace(`:"Teammate mode"`, `:"协作模式"`)
	p.tryRegexReplace(ccBT(`§Teammate mode \[overridden: \$\{([^}]+)\}\]§`), func(m regexp2.Match) string {
		return "`协作模式 [已被覆盖：${" + ccGroup(m, 1) + "}]`"
	})
	p.tryReplace(`pTr("Auto-scroll",`, `pTr("自动滚动",`)
	p.tryReplace(`pTr("Show last response in external editor",`, `pTr("在外部编辑器中显示最后回复",`)
	p.tryReplace(`"For custom themes, use /theme."`, `"自定义主题请使用 /theme。"`)
	p.tryReplace(`"For custom styles, open /config."`, `"自定义样式请打开 /config。"`)
	p.tryReplace(`"For a specific model ID, use /model."`, `"指定模型 ID 请使用 /model。"`)
	p.tryReplace(`"For a specific model ID, open /config."`, `"指定模型 ID 请打开 /config。"`)
	p.tryReplace(`"Any language name or ISO code (e.g. 'ja'); use 'default' for English."`, `"任意语言名称或 ISO 代码（如 'ja'）；'default' 表示英语。"`)
	p.tryRegexReplace(`\(disabled in safe mode\)`, func(m regexp2.Match) string { return "（安全模式下禁用）" })
}

func (p *ccPatcher) installErrorTemplateLocalization() {
	p.tryRegexReplace(ccBT(`§failed with exit code \$\{([^}]+)\}§`), func(m regexp2.Match) string {
		return "`失败，退出码 ${" + ccGroup(m, 1) + "}`"
	})
	p.tryRegexReplace(ccBT(`§failed with \$\{([^}]+)\}§`), func(m regexp2.Match) string {
		return "`失败：${" + ccGroup(m, 1) + "}`"
	})
	p.tryRegexReplace(ccBT(`§was killed with \$\{([^}]+)\} \(\$\{([^}]+)\}\)§`), func(m regexp2.Match) string {
		return "`被终止（${" + ccGroup(m, 1) + "}：${" + ccGroup(m, 2) + "}）`"
	})
	p.tryRegexReplace(ccBT(`§timed out after \$\{([^}]+)\} milliseconds§`), func(m regexp2.Match) string {
		return "`超时（${" + ccGroup(m, 1) + "} 毫秒）`"
	})
}

func (p *ccPatcher) installCli233ResidualUILocalization() {
	p.tryRegexReplace(`throw Error\("Path contains null bytes"\)`, func(m regexp2.Match) string { return `throw Error("路径包含空字节")` })
	p.tryRegexReplace(`children:"\\xB7 What should Claude do instead\?"`, func(m regexp2.Match) string { return `children:"\xB7 Claude 应该怎么做？"` })
	p.tryReplace(`"Switch between Claude models. Your pick becomes the default for new sessions. For other/previous model names, specify with --model."`, `"切换 Claude 模型。你的选择会作为新会话的默认模型。其他/之前的模型名称请用 --model 指定。"`)
	p.tryRegexReplace(ccBT(`§A hook blocked the turn from ending \$\{([^}]+)\} consecutive times \\u2014 overriding and ending turn\. §\+"For Stop\/SubagentStop hooks, check stop_hook_active in the input and return success while it's true\. Set CLAUDE_CODE_STOP_HOOK_BLOCK_CAP to raise this limit\."`), func(m regexp2.Match) string {
		return "`一个 Hook 已连续 ${" + ccGroup(m, 1) + "} 次阻止回合结束 \\u2014 正在覆盖并结束回合。 `+" + `"对于 Stop/SubagentStop Hook，请检查输入中的 stop_hook_active，并在其值为 true 时返回成功。设置 CLAUDE_CODE_STOP_HOOK_BLOCK_CAP 可提高此上限。"`
	})
	p.tryRegexReplace(`\$\{100-([^}]+)\}% context used`, func(m regexp2.Match) string {
		return "${100-" + ccGroup(m, 1) + "}% 上下文已使用"
	})
	p.tryRegexReplace(`\$\{([^}]+)\}% until auto-compact`, func(m regexp2.Match) string {
		return "${" + ccGroup(m, 1) + "}% 后自动压缩"
	})
	p.tryRegexReplace(`Context low \(\$\{([^}]+)\}% remaining\)`, func(m regexp2.Match) string {
		return "上下文不足（剩余 ${" + ccGroup(m, 1) + "}%）"
	})
	p.tryRegexReplace(`\\xB7 Run \/compact to compact & continue`, func(m regexp2.Match) string {
		return " \\xB7 运行 /compact 压缩并继续"
	})
	p.tryRegexReplace(`function ([A-Za-z_$][\w$]*)\(([^)]+)\)\{if\(\2>=([A-Za-z_$][\w$]*)\)return"almost done thinking";if\(\2>=([A-Za-z_$][\w$]*)\)return"thinking some more";if\(\2>=([A-Za-z_$][\w$]*)\)return"thinking more";if\(\2>=([A-Za-z_$][\w$]*)\)return"still thinking";return"thinking"\}`, func(m regexp2.Match) string {
		fn, e, f, ys, ny, ly := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3), ccGroup(m, 4), ccGroup(m, 5), ccGroup(m, 6)
		return "function " + fn + "(" + e + "){if(" + e + ">=" + f + `)return"即将完成思考";if(` + e + ">=" + ys + `)return"继续思考中";if(` + e + ">=" + ny + `)return"深入思考";if(` + e + ">=" + ly + `)return"仍在思考";return"思考中"}`
	})
	p.tryRegexReplace(ccBT(`§ with \$\{([^}]+)\} effort§`), func(m regexp2.Match) string {
		return "`（思考强度 ${" + ccGroup(m, 1) + "}）`"
	})
	p.tryRegexReplace(ccBT(`§running tool for \$\{la\(([^}]+)\)\}§`), func(m regexp2.Match) string {
		return "`正在运行工具，已用 ${la(" + ccGroup(m, 1) + ")}`"
	})
	p.tryRegexReplace(ccBT(`§ran tool for \$\{la\(([^}]+)\)\}§`), func(m regexp2.Match) string {
		return "`已完成工具，用时 ${la(" + ccGroup(m, 1) + ")}`"
	})
	p.tryRegexReplace(ccBT(`§thought for \$\{Math\.max\(1,Math\.round\(([^}]+)\/1000\)\)\}s§`), func(m regexp2.Match) string {
		return "`已思考 ${Math.max(1,Math.round(" + ccGroup(m, 1) + "/1000))} 秒`"
	})
	p.tryRegexReplace(`Xt\.yellow\("Connecting"\)`, func(m regexp2.Match) string { return `Xt.yellow("连接中")` })
	p.tryRegexReplace(`Xt\.yellow\("Reconnecting"\)`, func(m regexp2.Match) string { return `Xt.yellow("重新连接")` })
	p.tryRegexReplace(ccBT(`§retrying in \$\{([^}]+)\}§`), func(m regexp2.Match) string {
		return "`${" + ccGroup(m, 1) + "} 后重试`"
	})
	p.tryRegexReplace(ccBT(`§disconnected \$\{([^}]+)\}§`), func(m regexp2.Match) string {
		return "`已断开 ${" + ccGroup(m, 1) + "}`"
	})
	p.tryRegexReplace(`,i="Ready",`, func(m regexp2.Match) string { return `,i="就绪",` })
	p.tryRegexReplace(`,i="Connected",`, func(m regexp2.Match) string { return `,i="已连接",` })
	p.tryReplace(`,E4t={review:"Ready for review",blocked:"Needs input",working:"Working",done:"Completed"}`, `,E4t={review:"待审核",blocked:"需要输入",working:"进行中",done:"已完成"}`)
	p.tryReplace(`,mKw={review:"",blocked:"Sessions that have a question or need your decision land here",working:"Sessions Claude is actively working on \u2014 they keep running even if you close the terminal",done:"Finished sessions wait here for you to review"}`, `,mKw={review:"",blocked:"需要你决策的会话会出现在这里",working:"Claude 正在积极处理的会话 \u2014 关闭终端后仍在运行",done:"已完成的会话留在这里等待你查看"}`)
	p.tryRegexReplace(ccBT(`§(\n|\\n)Resume this session with:(\n|\\n)claude \$\{([^}]+)\}--resume \$\{([^}]+)\}(\n|\\n)§`), func(m regexp2.Match) string {
		return "`\\n请使用以下命令继续会话：\\nclaude ${" + ccGroup(m, 3) + "}--resume ${" + ccGroup(m, 4) + "}\\n`"
	})
	p.tryReplace(`"Don't want these changes? Resume this session (above), then run"`, `"不想保留这些更改？请在上方恢复会话，然后运行"`)
	p.tryReplace(ccBT(`"§/rewind§ to roll back the turn's tool edits (bash-made changes"`), `"`+"`/rewind` 回滚本次回合的工具编辑（bash 产生的更改\"")
	p.tryReplace(`"next checkpoint, or for up to ~2 weeks."`, `"下一个检查点，或最长约 2 周。"`)
	p.tryRegexReplace(ccBT(`§Resume this session by running \\§claude remote-control \$\{e\.ownsPointer\?"--continue":§--session-id \$\{l\}§\}\\\§§`), func(m regexp2.Match) string {
		return "`请运行 \\`claude remote-control ${e.ownsPointer?\"--continue\":`--session-id ${l}`}\\` 恢复本会话`"
	})
	p.tryReplace(`"Environment preserved. Restart `+"`claude remote-control`"+` to reconnect existing sessions."`, `"环境已保留。请重新启动 `+"`claude remote-control`"+` 以重新连接现有会话。"`)
	p.tryReplace(`"CLAUDE.md files and project docs"`, `"CLAUDE.md 文件与项目文档"`)
	p.tryReplace(`"Repo facts"`, `"仓库事实"`)
	p.tryReplace(`"Existing auto-mode settings (selective read)"`, `"现有自动模式设置（选择性读取）"`)
	p.tryReplace(`"Recent usage in this project (names only)"`, `"此项目的最近使用情况（仅名称）"`)
	p.tryReplace(`"Config scans (names only)"`, `"配置扫描（仅名称）"`)
	p.tryReplace(`"Shipped default auto-mode rule labels"`, `"随附的默认自动模式规则标签"`)
	p.tryReplace(`"Custom status message to display in spinner while hook runs"`, `"Hook 运行时在 spinner 显示的自定义状态消息"`)
	p.tryReplace(`"If true, hook runs once and is removed after execution"`, `"若为 true，Hook 只运行一次，执行后即移除"`)
	p.tryReplace(`"Feature of the week:"`, `"本周功能："`)
	p.tryReplace(`"Help improve our AI models "`, `"帮助改进我们的 AI 模型 "`)
	p.tryReplace(`"Help improve our AI models"`, `"帮助改进我们的 AI 模型"`)
	p.tryReplace(`"Accept terms \\xB7 Help improve our AI models: ON"`, `"接受条款 \\xB7 帮助改进我们的 AI 模型：开"`)
	p.tryReplace(`"Accept terms \\xB7 Help improve our AI models: OFF"`, `"接受条款 \\xB7 帮助改进我们的 AI 模型：关"`)
	p.tryReplace(`"Accept terms \\xB7 Help improve our AI models: OFF (for emails with your domain)"`, `"接受条款 \\xB7 帮助改进我们的 AI 模型：关（针对你域名的邮件）"`)
}

func (p *ccPatcher) applyMainStructuralPatches() {
	p.tryRegexReplace(`\["Baked","Brewed","Churned","Cogitated","Cooked","Crunched","Saut(?:é|\\u00e9|\\xE9)ed","Worked"\]`, func(m regexp2.Match) string {
		return `["烘焙了","沏了","翻搅了","琢磨了","烹饪了","嚼了","翻炒了","忙活了"]`
	})
	p.tryRegexReplace(`\[((?:"(?:Baked|Brewed|Churned|Cogitated|Cooked|Crunched|Saut(?:é|\\u00e9|\\xE9)ed|Thought|Worked)"[,]?){2,})\]`, func(m regexp2.Match) string {
		pairs := [][2]string{
			{"Baked", "烘焙了"}, {"Brewed", "沏了"}, {"Churned", "翻搅了"}, {"Cogitated", "琢磨了"},
			{"Cooked", "烹饪了"}, {"Crunched", "嚼了"}, {"Sautéed", "翻炒了"}, {"Saut\\u00e9ed", "翻炒了"},
			{"Saut\\xE9ed", "翻炒了"}, {"Thought", "思考了"}, {"Worked", "忙活了"},
		}
		result := m.String()
		for _, pair := range pairs {
			result = strings.ReplaceAll(result, `"`+pair[0]+`"`, `"`+pair[1]+`"`)
		}
		return result
	})
	// Tip: → 💡
	tipRe := regexp.MustCompile("`Tip: \\$\\{[^}]+\\}`")
	if tip := tipRe.FindString(p.s); tip != "" {
		replaced := strings.Replace(tip, "Tip: ", "💡 ", 1)
		if strings.Contains(p.s, tip) {
			p.s = strings.ReplaceAll(p.s, tip, replaced)
			p.count++
		}
	}
	// 旧版 duration formatter
	marker := "if(q<60000)"
	if idx := strings.Index(p.s, marker); idx != -1 {
		fnStart := strings.LastIndex(p.s[:idx], "function")
		if fnStart != -1 {
			depth := 0
			fnEnd := -1
			for i := strings.IndexByte(p.s[fnStart:], '{') + fnStart; i >= 0 && i < len(p.s); i++ {
				if p.s[i] == '{' {
					depth++
				} else if p.s[i] == '}' {
					depth--
				}
				if depth == 0 {
					fnEnd = i
					break
				}
			}
			if fnEnd != -1 {
				fn := p.s[fnStart : fnEnd+1]
				pairs := [][2]string{
					{"}d ${z}h ${Y}m ${$}s", "}天${z}时${Y}分${$}秒"},
					{"}d ${z}h ${Y}m", "}天${z}时${Y}分"},
					{"}h ${Y}m ${$}s", "}时${Y}分${$}秒"},
					{"}d ${z}h", "}天${z}时"},
					{"}h ${Y}m", "}时${Y}分"},
					{"}m ${$}s", "}分${$}秒"},
					{"}d", "}天"}, {"}h", "}时"}, {"}m", "}分"}, {"}s", "}秒"},
					{`"0s"`, `"0秒"`},
				}
				changed := false
				for _, pair := range pairs {
					if strings.Contains(fn, pair[0]) {
						fn = strings.ReplaceAll(fn, pair[0], pair[1])
						changed = true
					}
				}
				if changed {
					p.s = p.s[:fnStart] + fn + p.s[fnEnd+1:]
					p.count++
				}
			}
		}
	}
	p.tryReplace(`," for ",`, `," ",`)
	p.tryReplace(`"Idle for "`, `"空闲 "`)
	p.tryReplace(` Worked for ${w3(Date.now()-V.startTime)}`, ` ${w3(Date.now()-V.startTime)}`)
	p.tryReplace(`${bL} Idle`, `${bL} 空闲`)
	p.tryRegexReplace(`\$\{[^}]+\}\s+Worked for\s+\$\{[^}]+\}`, func(m regexp2.Match) string {
		return strings.Replace(m.String(), " Worked for ", " ", 1)
	})
	p.tryRegexReplace(ccBT(`\?§Worked for \$\{([^}]+)\}§:"Idle"`), func(m regexp2.Match) string {
		return "?`忙活了 ${" + ccGroup(m, 1) + "}`:\"空闲\""
	})
	p.tryRegexReplace(ccBT(`\$\{[^}]+\}\s+Idle(?=[§"])`), func(m regexp2.Match) string {
		return strings.Replace(m.String(), " Idle", " 空闲", 1)
	})
	p.tryReplace("`${O} for ${M}`", "`${O} ${M}`")
	p.tryRegexReplace(ccBT(`&&§\$\{[^}]+\} for \$\{[^}]+\}§`), func(m regexp2.Match) string {
		return strings.Replace(m.String(), " for ", " ", 1)
	})
	p.tryRegexReplace(ccBT(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),\{color:"suggestion"\},"\/clear"\),\1\.createElement\(\2,\{dimColor:!0\}," to save "\),\1\.createElement\(\2,\{color:"suggestion"\},([A-Za-z0-9_$]+)," tokens"\)`), func(m regexp2.Match) string {
		f, c, t := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3)
		return f + ".createElement(" + c + `,{color:"suggestion"},"/clear"),` + f + ".createElement(" + c + `,{dimColor:!0}," 保存 "),` + f + ".createElement(" + c + `,{color:"suggestion"},` + t + `," tokens")`
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),\{color:"success"\},"Press ",([A-Za-z0-9_$]+)," or ",([A-Za-z0-9_$]+)," to save,"," ",\1\.createElement\(\2,\{bold:!0\},"e"\)," to save and edit"\)`, func(m regexp2.Match) string {
		f, c, k1, k2 := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3), ccGroup(m, 4)
		return f + ".createElement(" + c + `,{color:"success"},"按 ",` + k1 + `," 或 ",` + k2 + `," 保存，按 ",` + f + ".createElement(" + c + `,{bold:!0},"e")," 保存并编辑")`
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),null,"• Cmd\+Esc",\1\.createElement\(\2,\{dimColor:!0\}," for Quick Launch"\)\)`, func(m regexp2.Match) string {
		f, c := ccGroup(m, 1), ccGroup(m, 2)
		return f + ".createElement(" + c + `,null,"• 快速启动",` + f + ".createElement(" + c + `,{dimColor:!0}," · Cmd+Esc"))`
	})
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),\{marginTop:1\},\1\.createElement\(([^,]+),\{dimColor:!0\},['"]"\/plan open"['"]\),\1\.createElement\(\3,\{dimColor:!0\}," to edit this plan in "\),\1\.createElement\(\3,\{bold:!0,dimColor:!0\},([A-Za-z0-9_$]+)\)\)`, func(m regexp2.Match) string {
		f, c, t, term := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3), ccGroup(m, 4)
		return f + ".createElement(" + c + ",{marginTop:1}," + f + ".createElement(" + t + `,{dimColor:!0},"在 "),` + f + ".createElement(" + t + ",{bold:!0,dimColor:!0}," + term + ")," + f + ".createElement(" + t + `,{dimColor:!0},' 中用 "/plan open" 编辑此计划'))`
	})
	p.tryRegexReplace(`title:([A-Za-z0-9_$]+)&&!([A-Za-z0-9_$]+)\?"Bash command \(unsandboxed\)":"Bash command"`, func(m regexp2.Match) string {
		return "title:" + ccGroup(m, 1) + "&&!" + ccGroup(m, 2) + `?"Bash 命令（未沙盒隔离）":"Bash 命令"`
	})
	p.tryRegexReplace(`label:"Yes",value:"yes"`, func(m regexp2.Match) string { return `label:"是",value:"yes"` })
	p.tryRegexReplace(`label:"No",value:"no"`, func(m regexp2.Match) string { return `label:"否",value:"no"` })
	p.tryRegexReplace(`([A-Za-z0-9_$]+(?:\.default)?)\.createElement\(([^,]+),\{dimColor:!0\},"Any use of the ",\1\.createElement\(\2,\{bold:!0\},([^)]*)\)," tool"\)`, func(m regexp2.Match) string {
		f, c, tool := ccGroup(m, 1), ccGroup(m, 2), ccGroup(m, 3)
		return f + ".createElement(" + c + `,{dimColor:!0},"任意使用 ",` + f + ".createElement(" + c + ",{bold:!0}," + tool + `)," 工具")`
	})
}
