# INFOME

一个轻量级的访客网络信息查看服务，使用 Go 编写，零依赖。访问后即可查看自己的公网 IP、地理位置、浏览器及设备信息。

## 功能

- 🌍 公网 IP 检测与地理位置查询（国家、省份、城市、ISP、经纬度）
- 💻 User-Agent 解析（操作系统、浏览器、设备类型）
- 📡 HTTP 请求头信息展示
- 🤖 爬虫/机器人检测

## API 路由

| 路由 | 返回格式 | 说明 |
|------|---------|------|
| `/` | HTML | 可视化信息展示页面 |
| `/json` | JSON | 返回所有信息的 JSON 格式 |
| `/ip` | 纯文本 | 仅返回访客公网 IP |
| `/ua` | 纯文本 | 仅返回访客 User-Agent 字符串 |

## 快速开始

### 本地运行

```bash
go build -o app .
./app
```

服务默认监听 `8080` 端口，访问 http://localhost:8080 查看效果。

### Docker 部署

```bash
# 编译（需要 CGO_ENABLED=0 以兼容 Alpine）
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o app .

# 构建镜像
docker build -t infome .

# MAC 交叉编译并发布
docker buildx build \
  --pull=false
  --platform linux/amd64 \
  -t docker.yourdomain.com/infome:latest \
  --push .

# 运行
docker run -d -p 8080:8080 infome
```

## 使用示例

```bash
# 查看完整信息页面
curl http://localhost:8080/

# 获取 JSON 格式数据
curl http://localhost:8080/json

# 仅获取 IP
curl http://localhost:8080/ip

# 仅获取 User-Agent
curl http://localhost:8080/ua
```

## 说明

- 地理位置查询使用 [ip-api.com](http://ip-api.com) 免费接口
- 页面不使用任何外部资源（字体、CSS、JS 均内联），国内访问无障碍
- 不收集、不存储任何访客数据
