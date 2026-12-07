package main

import (
	"encoding/json"
	"net/http"
)

// publicConfig 是给客户端看的公开配置，与站点根目录的 config.json 内容一致。
// 服务端私密配置（数据库口令等）不在这个结构里，别和 config.php 混用。
type publicConfig struct {
	APIBase       string `json:"api_base"`
	MinAppVersion string `json:"min_app_version"`
	Message       string `json:"message"`
	UpdatedAt     string `json:"updated_at"`
}

const (
	defaultPublicAPIBase       = "http://43.248.184.131:9845"
	defaultPublicMinAppVersion = "1.1.29"
	defaultPublicUpdatedAt     = "2026-12-07T00:00:00Z"
)

func publicConfigValues() publicConfig {
	return publicConfig{
		APIBase:       env("FENGLING_PUBLIC_API_BASE", defaultPublicAPIBase),
		MinAppVersion: env("FENGLING_PUBLIC_MIN_APP_VERSION", defaultPublicMinAppVersion),
		Message:       env("FENGLING_PUBLIC_MESSAGE", ""),
		UpdatedAt:     env("FENGLING_PUBLIC_UPDATED_AT", defaultPublicUpdatedAt),
	}
}

// publicConfigHandler 无鉴权，允许缓存 5 分钟；客户端拉不到时用本地缓存/内置默认。
func publicConfigHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_ = json.NewEncoder(w).Encode(publicConfigValues())
}
