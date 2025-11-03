# 🚀 NOFX 部署指南

本指南提供两种部署方式：**Docker 一键部署（推荐）**和**手动安装部署**。

---

## 🐳 方式一：Docker 一键部署（推荐新手）

这是最简单的部署方式，自动处理所有依赖，适合初学者。

### 前置要求

- **Docker** 20.10+ 和 **Docker Compose** 2.0+
- macOS/Windows: 安装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- Linux: 
  ```bash
  curl -fsSL https://get.docker.com -o get-docker.sh
  sudo sh get-docker.sh
  sudo usermod -aG docker $USER
  newgrp docker
  ```

### 快速开始（3步）

#### 第 1 步：准备配置文件

```bash
# 复制配置文件模板
cp config.json.example config.json

# 编辑配置文件（填入你的 API 密钥）
nano config.json  # 或使用 vim/vscode 等编辑器
```

**必须配置的字段：**

```json
{
  "traders": [
    {
      "id": "my_trader",
      "name": "My AI Trader",
      "enabled": true,
      "ai_model": "deepseek",              // 选择 "deepseek" 或 "qwen"
      "exchange": "binance",                // "binance" / "hyperliquid" / "aster"
      
      // 币安配置
      "binance_api_key": "你的币安API密钥",
      "binance_secret_key": "你的币安Secret密钥",
      
      // 或 Hyperliquid 配置
      // "hyperliquid_private_key": "以太坊私钥（去掉0x前缀）",
      // "hyperliquid_wallet_addr": "以太坊地址",
      
      // 或 Aster 配置
      // "aster_user": "主钱包地址",
      // "aster_signer": "API钱包地址",
      // "aster_private_key": "API钱包私钥",
      
      "deepseek_key": "你的DeepSeek API密钥",  // 如果使用 DeepSeek
      // "qwen_key": "你的Qwen API密钥",        // 如果使用 Qwen
      
      "initial_balance": 1000.0,            // 初始资金（用于计算盈亏）
      "scan_interval_minutes": 3             // 决策间隔（建议3-5分钟）
    }
  ],
  "leverage": {
    "btc_eth_leverage": 5,                  // BTC/ETH杠杆（子账户≤5，主账户≤50）
    "altcoin_leverage": 5                   // 山寨币杠杆（子账户≤5，主账户≤20）
  },
  "use_default_coins": true,                // 使用默认币种列表
  "api_server_port": 8080
}
```

#### 第 2 步：启动服务

```bash
# 方式 1: 使用启动脚本（推荐）
chmod +x start.sh
./start.sh start --build

# 方式 2: 直接使用 docker compose
docker compose up -d --build
```

#### 第 3 步：访问系统

部署成功后，打开浏览器访问：

- **Web 界面**: http://localhost:3000
- **API 健康检查**: http://localhost:8080/health

### 常用管理命令

```bash
# 查看服务状态
docker compose ps

# 查看日志
docker compose logs -f              # 所有服务日志
docker compose logs -f nofx          # 只查看后端日志
docker compose logs -f nofx-frontend # 只查看前端日志

# 停止服务
docker compose stop

# 重启服务
docker compose restart

# 停止并删除容器
docker compose down

# 更新代码
git pull
docker compose up -d --build
```

---

## 📦 方式二：手动安装部署（适合开发者）

如果你想修改代码或深入了解系统，可以选择手动安装。

### 前置要求

- **Go** 1.21+
- **Node.js** 18+
- **TA-Lib** 库（技术指标计算）

### 安装 TA-Lib

**macOS:**
```bash
brew install ta-lib
```

**Ubuntu/Debian:**
```bash
sudo apt-get install libta-lib0-dev
```

**Windows:**
参考 [TA-Lib 官方文档](https://github.com/markcheno/go-talib)

### 安装步骤

#### 1. 克隆项目

```bash
git clone https://github.com/tinkle-community/nofx.git
cd nofx
```

#### 2. 安装后端依赖

```bash
go mod download
```

#### 3. 安装前端依赖

```bash
cd web
npm install
cd ..
```

#### 4. 配置系统

```bash
# 复制配置文件
cp config.json.example config.json

# 编辑配置文件（填入 API 密钥）
nano config.json
```

#### 5. 启动系统

**方式 A: 分别启动（推荐开发）**

```bash
# 终端 1: 启动后端
go build -o nofx
./nofx

# 终端 2: 启动前端
cd web
npm run dev
```

**方式 B: 使用 PM2（推荐生产）**

```bash
# 安装 PM2
npm install -g pm2

# 一键启动（使用项目提供的脚本）
chmod +x pm2.sh
./pm2.sh start

# 查看状态
./pm2.sh status

# 查看日志
./pm2.sh logs
```

#### 6. 访问系统

- **前端开发服务器**: http://localhost:5173 (Vite 默认端口)
- **后端 API**: http://localhost:8080

---

## 🔑 获取 API 密钥

### 1. DeepSeek API Key（推荐）

1. 访问: https://platform.deepseek.com
2. 注册账号并充值（建议 $20-50 USD）
3. 在 API Keys 页面创建新密钥
4. 复制密钥（以 `sk-` 开头）

**优点**: 便宜（约 $0.14/1M tokens），响应快，全球可用

### 2. Qwen API Key

1. 访问: https://dashscope.aliyuncs.com
2. 注册阿里云账号
3. 激活 DashScope 服务
4. 创建 API Key

**注意**: 可能需要中国大陆手机号

### 3. Binance API Key

1. 登录 [Binance](https://www.binance.com)
2. 进入 账户 → API 管理
3. 创建新 API Key
4. **重要**: 
   - 只启用 "期货" 权限
   - 设置 IP 白名单（提高安全性）
   - 保存 API Key 和 Secret Key

### 4. Hyperliquid（去中心化交易所）

1. 打开 MetaMask 钱包
2. 导出私钥（去掉 `0x` 前缀）
3. 在 [Hyperliquid](https://hyperliquid.xyz) 充值
4. 使用私钥配置（无需 API Key）

### 5. Aster DEX（去中心化交易所）

1. 访问 [Aster API Wallet](https://www.asterdex.com/en/api-wallet)
2. 连接主钱包
3. 创建 API 钱包
4. 保存：
   - `user`: 主钱包地址
   - `signer`: API 钱包地址
   - `private_key`: API 钱包私钥（只显示一次！）

---

## ✅ 部署检查清单

部署前请确认：

- [ ] Docker/Docker Compose 已安装（Docker 方式）
- [ ] Go 1.21+ 和 Node.js 18+ 已安装（手动方式）
- [ ] TA-Lib 库已安装（手动方式）
- [ ] `config.json` 文件已创建并配置
- [ ] Binance API Key 已配置（如果使用币安）
- [ ] AI API Key 已配置（DeepSeek/Qwen）
- [ ] `initial_balance` 设置为实际账户余额
- [ ] 端口 8080 和 3000 未被占用

---

## 🐛 常见问题排查

### 1. 容器无法启动

```bash
# 查看详细错误
docker compose logs nofx

# 检查配置文件
cat config.json | jq

# 重新构建（清除缓存）
docker compose build --no-cache
docker compose up -d
```

### 2. 端口被占用

```bash
# 查找占用端口的进程
lsof -i :8080  # 后端端口
lsof -i :3000  # 前端端口

# 修改端口（在 docker-compose.yml 中）
ports:
  - "8081:8080"  # 改为其他端口
```

### 3. API 密钥错误

```bash
# 检查配置文件格式
cat config.json | jq '.traders[0]'

# 确保密钥没有多余引号或空格
# 确保 JSON 格式正确（使用在线 JSON 验证器）
```

### 4. 前端无法连接后端

```bash
# 检查后端是否运行
curl http://localhost:8080/health

# 检查网络连接
docker compose exec nofx-frontend ping nofx

# 检查 CORS 设置（应在 api/server.go 中已配置）
```

### 5. TA-Lib 未找到（手动安装）

```bash
# macOS
brew install ta-lib

# Ubuntu/Debian
sudo apt-get install libta-lib0-dev

# 验证安装
pkg-config --modversion ta-lib
```

---

## 🔐 安全建议

1. **不要将 `config.json` 提交到 Git**
   ```bash
   echo "config.json" >> .gitignore
   ```

2. **使用环境变量存储敏感信息**（可选）
   ```yaml
   # docker-compose.yml
   environment:
     - BINANCE_API_KEY=${BINANCE_API_KEY}
   ```

3. **限制 API 权限**
   - Binance: 只启用期货权限
   - 设置 IP 白名单

4. **生产环境部署**
   - 使用 HTTPS（Nginx + Let's Encrypt）
   - 限制端口访问（防火墙）
   - 定期更新代码

---

## 📚 更多资源

- **详细文档**: [README.md](README.md)
- **Docker 部署**: [DOCKER_DEPLOY.md](DOCKER_DEPLOY.md)
- **PM2 部署**: [PM2_DEPLOYMENT.md](PM2_DEPLOYMENT.md)
- **常见问题**: [常见问题.md](常见问题.md)
- **GitHub**: https://github.com/tinkle-community/nofx

---

## 🆘 获取帮助

- **GitHub Issues**: [提交问题](https://github.com/tinkle-community/nofx/issues)
- **Telegram 社区**: [NOFX Developer Community](https://t.me/nofx_dev_community)

---

**🎉 部署成功后，打开 http://localhost:3000 开始使用！**

