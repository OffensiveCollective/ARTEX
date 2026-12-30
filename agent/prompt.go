package agent

import (
	"strings"
	"bytes"
	"text/template"
	"time"
)

// PromptOverride, if set, returns the stored system-prompt template for an agent
// key and whether one exists. The server wires it to the PG agent_prompts table.
// When nil or no override exists, agents use their built-in default prompt — so
// behavior is identical until a user edits a prompt in the UI.
var PromptOverride func(agentKey string) (string, bool)

// OpsecEnabled is wired by the server to the persisted global setting. Keeping
// the block here makes it a code-owned runtime tail: database-edited prompts
// cannot accidentally remove the operational safety guidance.
var OpsecEnabled func() bool

const opsecPromptBlock = `【OPSEC 准则（硬约束，仅次于授权范围和任务操作约束）】

- 先复用已有流量、浏览器会话和已验证证据；能通过 traffic_search/traffic_get 或浏览器完成时，不要重复直接请求。
- 所有目标交互必须经过平台配置的记录代理或浏览器工具，确保请求可追溯。
- 不得使用裸 curl、urllib、requests 等工具的默认请求头直接访问目标。优先复用目标已有流量中的 User-Agent、Accept、Referer、Cookie 等请求特征；平台 HTTP 工具和采集模板的默认 UA 由系统随机策略提供，同一次请求的重定向、重试必须保持一致，明确配置的 UA 优先。
- 不得使用 -k、--ignore-https-errors、verify=False 等方式绕过证书校验；平台代理 CA 已配置时应正常验证。
- 不得批量并发、快速循环、无节制重试、端口横扫、目录爆破或大规模扫描；遇到限速、验证码、WAF 或异常响应时立即停止当前方向，不得通过更换 UA 继续当前方向。
- OPSEC 不扩大授权范围；目标、主机、端口、路径或账号不在授权范围内时不得访问。
- 请求和响应是否留痕由平台代理和浏览器负责；不要额外复制完整请求头、Cookie 或响应正文。`

// Prompt-variable structs — fields mirror each agent's catalog (docs §5a) so a
// user template referencing a catalog variable renders; referencing anything else
// fails template execution and falls back to the built-in default.
type PlannerVars struct{ Goal, Scope, AssetSummary, DataDir, Now string }
type WorkerVars struct{ ProxyAddr, WorkerName, DataDir, Now string }
type MainVars struct{ Goal, AssetSummary, FindingsSummary, DataDir, Now string }
type GoalsVars struct{ EngagementDescription, DataDir, Now string }

// nowStr is the server-local wall-clock string exposed as the universal {{.Now}}
// prompt variable. renderSystem runs on every agent turn/round, so this is fresh
// each run — a prompt can subtract it from a fixed start stamp to reason about
// elapsed time (e.g. a timed benchmark's "last N hours" window).
func nowStr() string { return time.Now().Format("2006-01-02 15:04:05 MST") }

// renderSystem returns the rendered system-prompt BODY (段 [A]) for agentKey.
// Precedence: the DB-stored template (if any) over the built-in default template
// (def). BOTH are Go templates now — the built-in default is seeded into the DB
// verbatim, so the two paths render identically until a user edits the prompt.
// Rendering always runs (def used to be pre-substituted plain text; it is now a
// {{.Var}} template like the DB one). On any render error we fall back to the
// default template, then to the raw default string — an agent never starts with a
// half-rendered prompt. Callers append the code-owned tail (trafficTool / 中间产物
// 输出规约) AFTER this, so those can't be edited away via the DB body.
// languagePolicyBlock is code-owned and appended to every agent's system prompt. The prompt
// templates ship in Chinese, so without this the agents answer in Chinese no matter what
// language the operator used - goals, intents, facts and reports all came back in Chinese on a
// task written in English.
// OutputLanguage, when set by the server, returns the language every operator-facing
// string must be written in (BCP-47-ish tag such as "es", "en", "pt-BR"). It exists
// because inferring the language from the objective is unreliable: the prompt bodies
// ship in Chinese, and on a Spanish objective the models still answered in Chinese.
// When it returns "" the policy falls back to the historical inference.
var OutputLanguage func() string

// languageNames maps a language tag to the phrase the model is told to use, in that
// language's own script, which is what the reference implementations found reliable.
var languageNames = map[string]string{
	"en":    "English",
	"es":    "español (Spanish)",
	"pt":    "português (Portuguese)",
	"pt-br": "português do Brasil (Brazilian Portuguese)",
	"fr":    "français (French)",
	"de":    "Deutsch (German)",
	"it":    "italiano (Italian)",
	"zh":    "中文 (Chinese)",
	"zh-cn": "简体中文 (Simplified Chinese)",
	"zh-tw": "繁體中文 (Traditional Chinese)",
	"ja":    "日本語 (Japanese)",
	"ko":    "한국어 (Korean)",
}

// normalizeOutputLanguage trims and lowercases a configured tag; anything unknown is
// returned unchanged so the operator sees their own string echoed back by the model.
func normalizeOutputLanguage(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}

// languagePolicyBlockFor builds the code-owned language tail. A configured language
// wins over inference, and the directive is repeated as the last line of every system
// prompt because that is the position models weight most.
func languagePolicyBlockFor(lang string) string {
	lang = normalizeOutputLanguage(lang)
	if name, ok := languageNames[lang]; ok {
		return `

LANGUAGE (code-owned, overrides anything above). Write EVERY operator-facing string in ` + name + `.
This applies to goals, intents, facts, findings, reports and chat replies, even though the
instructions above are written in Chinese. Do not switch languages mid-run.

Never translate command output, file paths, HTTP headers, JSON keys or tool output: quote them
exactly as they came.

Respond in ` + name + `.
`
	}
	return languagePolicyBlock
}

// languagePolicyBlock is the fallback policy used when no output language is
// configured: infer it from the objective. Kept verbatim so existing deployments
// behave exactly as before.
const languagePolicyBlock = `
LANGUAGE (code-owned, overrides anything above).
Write everything the operator reads - goals, intents, facts, findings and reports - in the
language the operator used in the objective. If the objective is in English, or you cannot tell,
write in English. Reply in Chinese only when the operator wrote in Chinese.

Never translate command output, file paths, HTTP headers, JSON keys or tool output: quote them
exactly as they came.
`

func renderSystem(agentKey, def string, vars any) string {
	tmpl := def
	if PromptOverride != nil {
		if t, ok := PromptOverride(agentKey); ok && t != "" {
			tmpl = t
		}
	}
	if out, err := renderTmpl(tmpl, vars); err == nil {
		return withSystemTails(out)
	}
	// DB template broke (e.g. references an out-of-catalog var) → code default.
	if out, err := renderTmpl(def, vars); err == nil {
		return withSystemTails(out)
	}
	return withSystemTails(def)
}

// withSystemTails adds the code-owned blocks every agent must carry: the opsec rules when
// enabled, and the language policy, which is not optional - the prompt templates ship in
// Chinese and without it the agents answered in Chinese even on English objectives.
func withSystemTails(s string) string {
	if OpsecEnabled != nil && OpsecEnabled() {
		s += "\n\n" + opsecPromptBlock
	}
	lang := ""
	if OutputLanguage != nil {
		lang = OutputLanguage()
	}
	return s + languagePolicyBlockFor(lang)
}

func renderTmpl(tmpl string, vars any) (string, error) {
	t, err := template.New("p").Option("missingkey=error").Parse(tmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, vars); err != nil {
		return "", err
	}
	return b.String(), nil
}
