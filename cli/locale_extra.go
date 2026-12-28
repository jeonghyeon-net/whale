package main

var localeExtras = map[string]map[string]string{
	"en": {
		"picker_session":   "Session",
		"clean_usage":      "say how many recent sessions to keep: /clean [N], or /clean here [N]",
		"clean_empty_fmt":  "No old sessions to clean (keeping the newest %d %s).",
		"clean_done_fmt":   "Cleaned %d old sessions across %d directories (keeping the newest %d %s).",
		"clean_scope_all":  "overall",
		"clean_scope_here": "in this directory",
	},
	"ko": {
		"picker_session":   "세션",
		"clean_usage":      "유지할 최근 세션 수를 알려주세요: /clean [N] 또는 /clean here [N]",
		"clean_empty_fmt":  "정리할 오래된 세션이 없어요 (최신 %d개 %s 유지).",
		"clean_done_fmt":   "%d개 디렉터리에서 오래된 세션 %d개를 정리했어요 (%s 최신 %d개 유지).",
		"clean_scope_all":  "전체에서",
		"clean_scope_here": "이 디렉터리에서",
	},
	"ja": {
		"picker_session":   "セッション",
		"clean_usage":      "残す最近のセッション数を指定してね: /clean [N] または /clean here [N]",
		"clean_empty_fmt":  "片付けられる古いセッションはないよ（最新%d件を%s保持）。",
		"clean_done_fmt":   "%d個のディレクトリから古いセッションを%d件片付けたよ（%s最新%d件を保持）。",
		"clean_scope_all":  "全体で",
		"clean_scope_here": "このディレクトリで",
	},
	"zh-Hans": {
		"picker_session":   "会话",
		"clean_usage":      "请告诉我要保留多少个最近会话：/clean [N] 或 /clean here [N]",
		"clean_empty_fmt":  "没有需要清理的旧会话（%s保留最新 %d 个）。",
		"clean_done_fmt":   "清理了 %d 个目录中的 %d 个旧会话（%s保留最新 %d 个）。",
		"clean_scope_all":  "全局",
		"clean_scope_here": "本目录",
	},
	"zh-Hant": {
		"picker_session":   "工作階段",
		"clean_usage":      "請告訴我要保留多少個最近工作階段：/clean [N] 或 /clean here [N]",
		"clean_empty_fmt":  "沒有需要清理的舊工作階段（%s保留最新 %d 個）。",
		"clean_done_fmt":   "清理了 %d 個目錄中的 %d 個舊工作階段（%s保留最新 %d 個）。",
		"clean_scope_all":  "全域",
		"clean_scope_here": "本目錄",
	},
}

func init() {
	for language, extras := range localeExtras {
		catalog := localeTexts[language]
		if catalog == nil {
			continue
		}
		for key, value := range extras {
			catalog[key] = value
		}
	}
}
