package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

// IPGeoInfo holds the geolocation data from ip-api.com
type IPGeoInfo struct {
	Status      string  `json:"status"`
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	RegionName  string  `json:"regionName"`
	City        string  `json:"city"`
	ISP         string  `json:"isp"`
	Org         string  `json:"org"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
	Query       string  `json:"query"`
}

// UAInfo holds parsed user-agent info
type UAInfo struct {
	Raw        string `json:"raw"`
	OS         string `json:"os"`
	OSVersion  string `json:"os_version"`
	Browser    string `json:"browser"`
	BrowserVer string `json:"browser_version"`
	Device     string `json:"device"`
	IsMobile   bool   `json:"is_mobile"`
	IsBot      bool   `json:"is_bot"`
}

// PageData is what we pass to the HTML template
type PageData struct {
	IP         string  `json:"ip"`
	Country    string  `json:"country"`
	Region     string  `json:"region"`
	City       string  `json:"city"`
	ISP        string  `json:"isp"`
	Timezone   string  `json:"timezone"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	UA         UAInfo  `json:"user_agent"`
	Language   string  `json:"language"`
	Referer    string  `json:"referer"`
	Protocol   string  `json:"protocol"`
	Host       string  `json:"host"`
	Timestamp  string  `json:"timestamp"`
	AcceptLang string  `json:"accept_language"`
	Encoding   string  `json:"accept_encoding"`
	Connection string  `json:"connection"`
	GeoOK      bool    `json:"geo_ok"`
}

func getRealIP(r *http.Request) string {
	// Check various headers for the real IP
	for _, h := range []string{"X-Real-IP", "X-Forwarded-For", "CF-Connecting-IP"} {
		if ip := r.Header.Get(h); ip != "" {
			// X-Forwarded-For can be a comma-separated list
			parts := strings.Split(ip, ",")
			candidate := strings.TrimSpace(parts[0])
			if net.ParseIP(candidate) != nil {
				return candidate
			}
		}
	}
	// Fall back to RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func getGeoInfo(ip string) (*IPGeoInfo, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,countryCode,regionName,city,isp,org,lat,lon,timezone,query&lang=zh-CN", ip)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var info IPGeoInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

func parseUA(ua string) UAInfo {
	info := UAInfo{Raw: ua}
	lower := strings.ToLower(ua)

	// Detect bots
	if strings.Contains(lower, "bot") || strings.Contains(lower, "crawler") ||
		strings.Contains(lower, "spider") || strings.Contains(lower, "slurp") {
		info.IsBot = true
		info.Browser = "爬虫/机器人"
		info.Device = "机器人"
	}

	// Detect mobile
	if strings.Contains(lower, "mobile") || strings.Contains(lower, "android") ||
		strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") {
		info.IsMobile = true
	}

	// Device type
	if strings.Contains(lower, "ipad") {
		info.Device = "平板电脑 (iPad)"
	} else if strings.Contains(lower, "iphone") {
		info.Device = "手机 (iPhone)"
	} else if strings.Contains(lower, "android") && strings.Contains(lower, "mobile") {
		info.Device = "Android 手机"
	} else if strings.Contains(lower, "android") {
		info.Device = "Android 平板"
	} else if !info.IsBot {
		info.Device = "桌面端电脑"
	}

	// OS Detection
	switch {
	case strings.Contains(lower, "windows nt 10.0") || strings.Contains(lower, "windows nt 10"):
		info.OS = "Windows"
		info.OSVersion = "10 / 11"
	case strings.Contains(lower, "windows nt 6.3"):
		info.OS = "Windows"
		info.OSVersion = "8.1"
	case strings.Contains(lower, "windows nt 6.2"):
		info.OS = "Windows"
		info.OSVersion = "8"
	case strings.Contains(lower, "windows nt 6.1"):
		info.OS = "Windows"
		info.OSVersion = "7"
	case strings.Contains(lower, "windows"):
		info.OS = "Windows"
		info.OSVersion = "未知版本"
	case strings.Contains(ua, "Mac OS X"):
		info.OS = "macOS"
		// Extract version: Mac OS X 10_15_7 or Mac OS X 14_0
		if idx := strings.Index(ua, "Mac OS X "); idx >= 0 {
			rest := ua[idx+9:]
			end := strings.IndexAny(rest, ") ;")
			if end > 0 {
				ver := rest[:end]
				ver = strings.ReplaceAll(ver, "_", ".")
				info.OSVersion = ver
			}
		}
	case strings.Contains(lower, "android"):
		info.OS = "Android"
		if idx := strings.Index(lower, "android "); idx >= 0 {
			rest := ua[idx+8:]
			end := strings.IndexAny(rest, ";) ")
			if end > 0 {
				info.OSVersion = rest[:end]
			}
		}
	case strings.Contains(lower, "iphone os") || strings.Contains(lower, "cpu os"):
		info.OS = "iOS"
		if idx := strings.Index(ua, "OS "); idx >= 0 {
			rest := ua[idx+3:]
			end := strings.IndexAny(rest, " )")
			if end > 0 {
				ver := rest[:end]
				ver = strings.ReplaceAll(ver, "_", ".")
				info.OSVersion = ver
			}
		}
	case strings.Contains(lower, "linux"):
		info.OS = "Linux"
		info.OSVersion = ""
	case strings.Contains(lower, "freebsd"):
		info.OS = "FreeBSD"
	default:
		info.OS = "未知操作系统"
	}

	// Browser Detection (order matters - more specific first)
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		info.Browser = "Microsoft Edge"
		if idx := strings.Index(lower, "edg/"); idx >= 0 {
			rest := ua[idx+4:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		info.Browser = "Opera"
		if idx := strings.Index(lower, "opr/"); idx >= 0 {
			rest := ua[idx+4:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "samsungbrowser"):
		info.Browser = "Samsung Browser"
		if idx := strings.Index(lower, "samsungbrowser/"); idx >= 0 {
			rest := ua[idx+15:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "ucbrowser"):
		info.Browser = "UC Browser"
	case strings.Contains(lower, "micromessenger"):
		info.Browser = "微信内置浏览器"
	case strings.Contains(lower, "qqbrowser") || strings.Contains(lower, " qq/"):
		info.Browser = "QQ浏览器"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "chromium"):
		info.Browser = "Google Chrome"
		if idx := strings.Index(lower, "chrome/"); idx >= 0 {
			rest := ua[idx+7:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "chromium"):
		info.Browser = "Chromium"
	case strings.Contains(lower, "firefox/"):
		info.Browser = "Mozilla Firefox"
		if idx := strings.Index(lower, "firefox/"); idx >= 0 {
			rest := ua[idx+8:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "safari/") && strings.Contains(lower, "version/"):
		info.Browser = "Apple Safari"
		if idx := strings.Index(lower, "version/"); idx >= 0 {
			rest := ua[idx+8:]
			end := strings.IndexAny(rest, " ;)")
			if end < 0 {
				end = len(rest)
			}
			info.BrowserVer = rest[:end]
		}
	case strings.Contains(lower, "curl/"):
		info.Browser = "cURL"
	case strings.Contains(lower, "wget/"):
		info.Browser = "Wget"
	case strings.Contains(lower, "python-requests"):
		info.Browser = "Python Requests"
	case strings.Contains(lower, "go-http-client"):
		info.Browser = "Go HTTP Client"
	default:
		info.Browser = "未知浏览器"
	}

	if info.OS == "" {
		info.OS = "未知"
	}

	return info
}

var tmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>我的网络信息</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Noto+Serif+SC:wght@300;400;600;700;900&family=JetBrains+Mono:wght@300;400;500&display=swap" rel="stylesheet">
<style>
  :root {
    --crimson: #C0392B;
    --crimson-dark: #922B21;
    --crimson-deep: #641E16;
    --crimson-light: #E74C3C;
    --crimson-pale: #FADBD8;
    --crimson-glow: rgba(192,57,43,0.15);
    --gold: #D4AC0D;
    --gold-light: #F4D03F;
    --ink: #1A0A0A;
    --ink-mid: #2C1414;
    --paper: #FDF6F0;
    --paper-warm: #FAF0E8;
    --text-primary: #1A0A0A;
    --text-secondary: #5D2E2E;
    --text-muted: #8B4444;
    --border: rgba(192,57,43,0.2);
    --shadow: rgba(100,30,22,0.15);
  }

  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

  html {
    background: var(--ink);
    min-height: 100%;
  }

  body {
    font-family: 'Noto Serif SC', serif;
    background: var(--paper);
    color: var(--text-primary);
    min-height: 100vh;
    position: relative;
    overflow-x: hidden;
  }

  /* Decorative top bar */
  body::before {
    content: '';
    display: block;
    height: 5px;
    background: linear-gradient(90deg, var(--crimson-deep), var(--crimson-light), var(--gold), var(--crimson-light), var(--crimson-deep));
  }

  /* Subtle background texture */
  body::after {
    content: '';
    position: fixed;
    inset: 0;
    background-image:
      radial-gradient(ellipse at 0% 0%, rgba(192,57,43,0.06) 0%, transparent 50%),
      radial-gradient(ellipse at 100% 100%, rgba(192,57,43,0.06) 0%, transparent 50%);
    pointer-events: none;
    z-index: 0;
  }

  .container {
    position: relative;
    z-index: 1;
    max-width: 900px;
    margin: 0 auto;
    padding: 48px 24px 80px;
  }

  /* HEADER */
  .site-header {
    text-align: center;
    margin-bottom: 56px;
    position: relative;
  }

  .site-header .seal {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 72px;
    height: 72px;
    border: 3px solid var(--crimson);
    border-radius: 50%;
    margin-bottom: 20px;
    position: relative;
    background: white;
    box-shadow: 0 0 0 6px var(--crimson-glow), inset 0 0 20px rgba(192,57,43,0.05);
  }

  .site-header .seal svg {
    width: 38px;
    height: 38px;
    fill: var(--crimson);
  }

  .site-header h1 {
    font-size: clamp(1.8rem, 5vw, 2.6rem);
    font-weight: 900;
    color: var(--crimson-dark);
    letter-spacing: 0.04em;
    line-height: 1.1;
  }

  .site-header h1 span {
    color: var(--crimson);
  }

  .site-header .subtitle {
    margin-top: 10px;
    font-size: 0.85rem;
    color: var(--text-muted);
    font-family: 'JetBrains Mono', monospace;
    letter-spacing: 0.1em;
  }

  .divider {
    display: flex;
    align-items: center;
    gap: 14px;
    margin: 0 auto 56px;
    max-width: 400px;
  }
  .divider::before, .divider::after {
    content: '';
    flex: 1;
    height: 1px;
    background: linear-gradient(90deg, transparent, var(--crimson), transparent);
  }
  .divider-icon {
    color: var(--crimson);
    font-size: 1rem;
  }

  /* CARDS */
  .section-title {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 0.72rem;
    font-family: 'JetBrains Mono', monospace;
    font-weight: 500;
    letter-spacing: 0.18em;
    text-transform: uppercase;
    color: var(--crimson);
    margin-bottom: 16px;
    padding-left: 2px;
  }
  .section-title::after {
    content: '';
    flex: 1;
    height: 1px;
    background: var(--border);
  }

  .card {
    background: white;
    border: 1px solid var(--border);
    border-radius: 4px;
    overflow: hidden;
    margin-bottom: 28px;
    box-shadow: 0 2px 16px var(--shadow), 0 1px 3px rgba(0,0,0,0.05);
    transition: box-shadow 0.25s ease;
  }

  .card:hover {
    box-shadow: 0 4px 24px rgba(192,57,43,0.12), 0 2px 6px rgba(0,0,0,0.08);
  }

  .card-header {
    background: linear-gradient(135deg, var(--crimson-dark) 0%, var(--crimson) 100%);
    padding: 14px 20px;
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .card-header .icon {
    width: 32px;
    height: 32px;
    background: rgba(255,255,255,0.15);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1rem;
    flex-shrink: 0;
  }

  .card-header h2 {
    font-size: 1rem;
    font-weight: 600;
    color: white;
    letter-spacing: 0.06em;
  }

  .card-body {
    padding: 0;
  }

  .info-row {
    display: grid;
    grid-template-columns: 140px 1fr;
    border-bottom: 1px solid rgba(192,57,43,0.08);
    transition: background 0.15s;
  }

  .info-row:last-child { border-bottom: none; }
  .info-row:hover { background: rgba(192,57,43,0.025); }

  .info-label {
    padding: 13px 20px;
    font-size: 0.8rem;
    font-family: 'JetBrains Mono', monospace;
    color: var(--text-muted);
    font-weight: 400;
    letter-spacing: 0.03em;
    background: rgba(192,57,43,0.03);
    border-right: 1px solid rgba(192,57,43,0.08);
    display: flex;
    align-items: center;
  }

  .info-value {
    padding: 13px 20px;
    font-size: 0.92rem;
    color: var(--text-primary);
    font-weight: 400;
    line-height: 1.5;
    display: flex;
    align-items: center;
    word-break: break-all;
  }

  .info-value.mono {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.84rem;
  }

  .info-value .badge {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    background: var(--crimson-pale);
    color: var(--crimson-dark);
    padding: 3px 10px;
    border-radius: 2px;
    font-size: 0.78rem;
    font-weight: 600;
    border: 1px solid rgba(192,57,43,0.2);
    letter-spacing: 0.04em;
  }

  .info-value .ip-display {
    font-family: 'JetBrains Mono', monospace;
    font-size: 1.1rem;
    font-weight: 500;
    color: var(--crimson-dark);
    letter-spacing: 0.06em;
  }

  /* UA Raw section */
  .ua-raw {
    margin: 0;
    padding: 14px 20px;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.72rem;
    color: var(--text-secondary);
    background: rgba(192,57,43,0.03);
    line-height: 1.7;
    word-break: break-all;
    border-top: 1px solid rgba(192,57,43,0.08);
    white-space: pre-wrap;
  }

  .ua-raw-label {
    font-size: 0.65rem;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--text-muted);
    margin-bottom: 6px;
    display: block;
  }

  /* Highlight badges for OS/Browser */
  .highlight-pair {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .hl-badge {
    padding: 4px 12px;
    border-radius: 2px;
    font-size: 0.82rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }

  .hl-badge.os {
    background: var(--crimson-deep);
    color: white;
  }

  .hl-badge.ver {
    background: var(--crimson-pale);
    color: var(--crimson-dark);
    border: 1px solid rgba(192,57,43,0.25);
  }

  .hl-badge.browser {
    background: var(--crimson);
    color: white;
  }

  /* Device indicator */
  .device-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 14px;
    border: 1.5px solid var(--crimson);
    border-radius: 2px;
    font-size: 0.84rem;
    color: var(--crimson-dark);
    font-weight: 600;
  }

  /* Footer */
  .footer {
    text-align: center;
    margin-top: 48px;
    padding-top: 24px;
    border-top: 1px solid var(--border);
  }

  .footer p {
    font-size: 0.75rem;
    color: var(--text-muted);
    font-family: 'JetBrains Mono', monospace;
    letter-spacing: 0.06em;
    line-height: 1.8;
  }

  .footer .ts {
    color: var(--crimson);
    font-weight: 500;
  }

  /* Timestamp live */
  #live-time {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.88rem;
    color: var(--crimson-dark);
    font-weight: 500;
  }

  /* Mobile responsive */
  @media (max-width: 600px) {
    .container { padding: 28px 14px 60px; }

    .info-row {
      grid-template-columns: 1fr;
    }

    .info-label {
      padding: 10px 16px 4px;
      border-right: none;
      border-bottom: none;
      background: transparent;
      font-size: 0.72rem;
    }

    .info-value {
      padding: 4px 16px 12px;
    }

    .card-header { padding: 12px 16px; }
    .ua-raw { padding: 12px 16px; font-size: 0.68rem; }
    .site-header { margin-bottom: 36px; }
    .divider { margin-bottom: 36px; }
  }

  /* Fade-in animation */
  @keyframes fadeUp {
    from { opacity: 0; transform: translateY(18px); }
    to   { opacity: 1; transform: translateY(0); }
  }

  .card {
    animation: fadeUp 0.45s ease both;
  }
  .card:nth-child(1) { animation-delay: 0.05s; }
  .card:nth-child(2) { animation-delay: 0.15s; }
  .card:nth-child(3) { animation-delay: 0.25s; }
  .card:nth-child(4) { animation-delay: 0.35s; }

  .bot-warning {
    background: linear-gradient(135deg, #FFF3F3, #FFE8E8);
    border: 1px solid rgba(192,57,43,0.3);
    border-left: 4px solid var(--crimson);
    border-radius: 3px;
    padding: 12px 16px;
    margin-bottom: 28px;
    font-size: 0.85rem;
    color: var(--crimson-dark);
    display: flex;
    align-items: center;
    gap: 10px;
  }
</style>
</head>
<body>
<div class="container">

  <header class="site-header">
    <div class="seal">
      <svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
        <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 14H9V8h2v8zm4 0h-2V8h2v8z"/>
        <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zM12 4c4.42 0 8 3.58 8 8s-3.58 8-8 8-8-3.58-8-8 3.58-8 8-8z"/>
      </svg>
    </div>
    <h1>我的<span>网络</span>信息</h1>
    <p class="subtitle">MY.WEB100X.COM</p>
  </header>

  <div class="divider"><span class="divider-icon">◆</span></div>

  {{if .UA.IsBot}}
  <div class="bot-warning">
    ⚠️ 检测到您可能是自动化客户端或爬虫程序
  </div>
  {{end}}

  <!-- IP & Geolocation -->
  <p class="section-title">🌐 &nbsp;网络位置</p>
  <div class="card">
    <div class="card-header">
      <div class="icon">🌍</div>
      <h2>公网 IP 与归属地</h2>
    </div>
    <div class="card-body">
      <div class="info-row">
        <div class="info-label">公网 IP</div>
        <div class="info-value"><span class="ip-display">{{.IP}}</span></div>
      </div>
      {{if .GeoOK}}
      <div class="info-row">
        <div class="info-label">所在国家</div>
        <div class="info-value">{{.Country}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">省 / 州</div>
        <div class="info-value">{{.Region}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">城市</div>
        <div class="info-value">{{.City}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">ISP 运营商</div>
        <div class="info-value">{{.ISP}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">时区</div>
        <div class="info-value mono">{{.Timezone}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">经纬度</div>
        <div class="info-value mono">{{printf "%.4f" .Lat}} , {{printf "%.4f" .Lon}}</div>
      </div>
      {{else}}
      <div class="info-row">
        <div class="info-label">归属地</div>
        <div class="info-value" style="color:var(--text-muted)">地理位置查询失败（可能是私有 IP 或网络超时）</div>
      </div>
      {{end}}
    </div>
  </div>

  <!-- User Agent -->
  <p class="section-title">💻 &nbsp;设备与浏览器</p>
  <div class="card">
    <div class="card-header">
      <div class="icon">🔍</div>
      <h2>User-Agent 解析</h2>
    </div>
    <div class="card-body">
      <div class="info-row">
        <div class="info-label">设备类型</div>
        <div class="info-value">
          <span class="device-chip">
            {{if .UA.IsMobile}}📱{{else}}🖥️{{end}}
            {{.UA.Device}}
          </span>
        </div>
      </div>
      <div class="info-row">
        <div class="info-label">操作系统</div>
        <div class="info-value">
          <div class="highlight-pair">
            <span class="hl-badge os">{{.UA.OS}}</span>
            {{if .UA.OSVersion}}<span class="hl-badge ver">v{{.UA.OSVersion}}</span>{{end}}
          </div>
        </div>
      </div>
      <div class="info-row">
        <div class="info-label">浏览器</div>
        <div class="info-value">
          <div class="highlight-pair">
            <span class="hl-badge browser">{{.UA.Browser}}</span>
            {{if .UA.BrowserVer}}<span class="hl-badge ver">v{{.UA.BrowserVer}}</span>{{end}}
          </div>
        </div>
      </div>
      <div class="ua-raw">
        <span class="ua-raw-label">原始 User-Agent 字符串</span>{{.UA.Raw}}</div>
    </div>
  </div>

  <!-- Request Info -->
  <p class="section-title">📡 &nbsp;请求详情</p>
  <div class="card">
    <div class="card-header">
      <div class="icon">📋</div>
      <h2>HTTP 请求头信息</h2>
    </div>
    <div class="card-body">
      <div class="info-row">
        <div class="info-label">协议版本</div>
        <div class="info-value"><span class="badge">{{.Protocol}}</span></div>
      </div>
      <div class="info-row">
        <div class="info-label">访问域名</div>
        <div class="info-value mono">{{.Host}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">Accept-Language</div>
        <div class="info-value mono">{{if .AcceptLang}}{{.AcceptLang}}{{else}}<span style="color:var(--text-muted)">未设置</span>{{end}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">Accept-Encoding</div>
        <div class="info-value mono">{{if .Encoding}}{{.Encoding}}{{else}}<span style="color:var(--text-muted)">未设置</span>{{end}}</div>
      </div>
      <div class="info-row">
        <div class="info-label">Connection</div>
        <div class="info-value mono">{{if .Connection}}{{.Connection}}{{else}}<span style="color:var(--text-muted)">未设置</span>{{end}}</div>
      </div>
      {{if .Referer}}
      <div class="info-row">
        <div class="info-label">Referer</div>
        <div class="info-value mono">{{.Referer}}</div>
      </div>
      {{end}}
      <div class="info-row">
        <div class="info-label">访问时间</div>
        <div class="info-value"><span id="live-time">{{.Timestamp}}</span></div>
      </div>
    </div>
  </div>

</div><!-- /container -->

<div class="container" style="padding-top:0">
  <div class="footer">
    <p>此页面信息仅供参考，不会被收集或存储</p>
  </div>
</div>

<script>
  // Live clock
  function updateTime() {
    const el = document.getElementById('live-time');
    if (!el) return;
    const now = new Date();
    const pad = n => String(n).padStart(2, '0');
    el.textContent = now.getFullYear() + '-' +
      pad(now.getMonth()+1) + '-' +
      pad(now.getDate()) + ' ' +
      pad(now.getHours()) + ':' +
      pad(now.getMinutes()) + ':' +
      pad(now.getSeconds());
  }
  updateTime();
  setInterval(updateTime, 1000);
</script>
</body>
</html>
`))

func buildPageData(r *http.Request) PageData {
	ip := getRealIP(r)
	ua := r.UserAgent()

	data := PageData{
		IP:         ip,
		UA:         parseUA(ua),
		Language:   r.Header.Get("Accept-Language"),
		Referer:    r.Referer(),
		Protocol:   r.Proto,
		Host:       r.Host,
		Timestamp:  time.Now().Format("2006-01-02 15:04:05"),
		AcceptLang: r.Header.Get("Accept-Language"),
		Encoding:   r.Header.Get("Accept-Encoding"),
		Connection: r.Header.Get("Connection"),
	}

	// Try geo lookup (skip for loopback/private)
	geoInfo, err := getGeoInfo(ip)
	if err == nil && geoInfo.Status == "success" {
		data.Country = geoInfo.Country
		data.Region = geoInfo.RegionName
		data.City = geoInfo.City
		data.ISP = geoInfo.ISP
		data.Timezone = geoInfo.Timezone
		data.Lat = geoInfo.Lat
		data.Lon = geoInfo.Lon
		data.GeoOK = true
	}

	return data
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := buildPageData(r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("template error: %v", err)
	}
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	data := buildPageData(r)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		log.Printf("json encode error: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}

func ipHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, getRealIP(r))
}

func uaHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, r.UserAgent())
}

func main() {
	port := "8080"

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/json", jsonHandler)
	mux.HandleFunc("/ip", ipHandler)
	mux.HandleFunc("/ua", uaHandler)

	server := &http.Server{
		Addr:           ":" + port,
		Handler:        mux,
		ReadTimeout:    5 * time.Second,   // 读请求超时
		WriteTimeout:   10 * time.Second,  // 写响应超时
		IdleTimeout:    60 * time.Second,  // Keep-Alive 超时
		MaxHeaderBytes: 1 << 20,           // 1MB
	}

	fmt.Printf("🚀 服务器已启动，访问 http://localhost:%s\n", port)
	log.Fatal(server.ListenAndServe())
}
