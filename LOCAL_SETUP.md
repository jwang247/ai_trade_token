# 💻 本地运行指南（不使用Docker）

本指南将帮助你在本地直接运行NOFX系统，无需Docker。

---

## 📋 前置要求

在开始之前，请确保安装：

- **Go 1.21+**
- **Node.js 18+**
- **TA-Lib** 库（技术指标计算）

---

## 🔧 第1步：安装依赖

### macOS

```bash
# 安装 Homebrew（如果还没安装）
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# 安装 TA-Lib
brew install ta-lib

# 安装 Go（如果还没安装）
brew install go

# 安装 Node.js（如果还没安装）
brew install node
```

### Ubuntu/Debian

```bash
# 更新包列表
sudo apt-get update

# 安装 TA-Lib
sudo apt-get install libta-lib0-dev

# 安装 Go
sudo apt-get install golang-go

# 安装 Node.js
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
```

### Windows

1. **安装 Go**：从 [golang.org](https://golang.org/dl/) 下载并安装
2. **安装 Node.js**：从 [nodejs.org](https://nodejs.org/) 下载并安装
3. **安装 TA-Lib**：参考 [TA-Lib Windows安装指南](https://github.com/markcheno/go-talib)

---

## 📦 第2步：克隆项目（如果还没克隆）

```bash
git clone https://github.com/tinkle-community/nofx.git
cd nofx
```

---

## 📥 第3步：安装项目依赖

### 安装后端依赖

```bash
go mod download
```

### 安装前端依赖

```bash
cd web
npm install
cd ..
```

---

## ⚙️ 第4步：配置系统

### 创建配置文件

```bash
cp config.json.example config.json
```

### 编辑配置文件

```bash
# macOS/Linux
nano config.json

# 或使用你喜欢的编辑器
code config.json  # VS Code
vim config.json   # Vim
```

**必须填入的信息**：

```json
{
  "traders": [
    {
      "id": "my_trader",
      "name": "My AI Trader",
      "enabled": true,
      "ai_model": "deepseek",
      "exchange": "binance",
      "binance_api_key": "你的币安API密钥",
      "binance_secret_key": "你的币安Secret密钥",
      "deepseek_key": "你的DeepSeek API密钥",
      "initial_balance": 1000.0,
      "scan_interval_minutes": 3
    }
  ],
  "leverage": {
    "btc_eth_leverage": 5,
    "altcoin_leverage": 5
  },
  "use_default_coins": true,
  "api_server_port": 8080
}
```

**如何获取API密钥？**

- **DeepSeek**：访问 https://platform.deepseek.com 注册并创建API密钥
- **Binance**：登录币安 → 账户 → API管理 → 创建API密钥（只启用"期货"权限）

---

## 🚀 第5步：启动系统

有两种方式启动：**手动启动**（开发推荐）或 **PM2一键管理**（生产推荐）

---

### 方式A：手动启动（开发推荐）

适合开发和调试，可以看到实时日志。

#### 启动后端（终端1）

```bash
# 编译后端
go build -o nofx

# 启动后端
./nofx
```

**看到以下输出说明后端启动成功**：
```
🚀 启动自动交易系统...
✓ Trader [my_trader] 已初始化
✓ API服务器启动在端口 8080
📊 开始交易监控...
```

#### 启动前端（终端2）

打开**新的终端窗口**，运行：

```bash
cd web
npm run dev
```

**看到以下输出说明前端启动成功**：
```
VITE v5.x.x  ready in xxx ms

➜  Local:   http://localhost:5173/
```

> **注意**：前端开发服务器默认端口是 `5173`，不是 `3000`。如果想使用 `3000` 端口，可以修改 `web/vite.config.ts`。

#### 访问系统

- **前端界面**：http://localhost:5173
- **后端API**：http://localhost:8080/health

---

### 方式B：PM2一键管理（生产推荐）

适合生产环境，自动后台运行，崩溃自动重启。

#### 安装 PM2

```bash
npm install -g pm2
```

#### 一键启动

```bash
# 使用项目提供的PM2脚本
chmod +x pm2.sh
./pm2.sh start
```

**PM2常用命令**：

```bash
# 查看状态
./pm2.sh status

# 查看日志
./pm2.sh logs

# 停止服务
./pm2.sh stop

# 重启服务
./pm2.sh restart

# 查看后端日志
./pm2.sh logs backend

# 查看前端日志
./pm2.sh logs frontend
```

#### 访问系统

- **前端界面**：http://localhost:3000
- **后端API**：http://localhost:8080/health

---

## 🛠️ 常用操作

### 修改代码后重启

**方式A - 手动启动**：
```bash
# 后端：停止后重新编译启动
# Ctrl+C 停止
go build -o nofx
./nofx

# 前端：Vite会自动热重载，无需重启
```

**方式B - PM2启动**：
```bash
# 后端：重新编译并重启
./pm2.sh rebuild

# 前端：重启（Vite会自动热重载）
./pm2.sh restart frontend
```

### 查看日志

**手动启动**：
- 后端日志直接在终端显示
- 前端日志在终端显示

**PM2启动**：
```bash
# 查看所有日志
./pm2.sh logs

# 只看后端日志
./pm2.sh logs backend

# 只看前端日志
./pm2.sh logs frontend

# 实时跟踪日志
./pm2.sh logs --follow
```

### 停止服务

**手动启动**：
- 在每个终端按 `Ctrl+C`

**PM2启动**：
```bash
./pm2.sh stop
```

---

## 🐛 常见问题

### 1. 编译错误：TA-Lib not found

**macOS**：
```bash
brew install ta-lib
```

**Ubuntu/Debian**：
```bash
sudo apt-get install libta-lib0-dev
```

**验证安装**：
```bash
pkg-config --modversion ta-lib
```

### 2. 端口被占用

```bash
# 查找占用端口的进程
lsof -i :8080  # 后端端口
lsof -i :5173  # 前端开发端口
lsof -i :3000  # PM2前端端口

# 杀死进程
kill -9 <PID>
```

或者修改端口：

**后端端口**：在 `config.json` 中修改 `api_server_port`

**前端端口**：在 `web/vite.config.ts` 中修改：
```typescript
server: {
  port: 3000  // 改为你想要的端口
}
```

### 3. 后端无法连接交易所

```bash
# 检查配置文件
cat config.json | jq

# 确保API密钥正确填写（没有多余引号）
# 确保网络连接正常
```

### 4. 前端无法连接后端

```bash
# 检查后端是否运行
curl http://localhost:8080/health

# 检查前端配置文件中的API地址
# 查看 web/src/lib/api.ts
```

### 5. 依赖安装失败

**Go依赖**：
```bash
# 清除Go模块缓存
go clean -modcache
go mod download
```

**Node依赖**：
```bash
cd web
# 清除node_modules和缓存
rm -rf node_modules package-lock.json
npm install
```

---

## 📊 性能优化建议

### 1. 后端优化

```bash
# 启用Go编译优化
go build -ldflags="-s -w" -o nofx

# 减少二进制大小（可选）
strip nofx
```

### 2. 前端优化

```bash
# 生产构建
cd web
npm run build

# 使用PM2运行生产版本（修改pm2.config.js）
# 将 args 改为 'run preview'
```

---

## 🔄 开机自启动（PM2方式）

如果你想系统开机自动启动：

```bash
# 1. 启动服务
./pm2.sh start

# 2. 保存当前进程列表
pm2 save

# 3. 生成启动脚本
pm2 startup

# 4. 按照提示执行命令（需要sudo权限）
```

**取消开机自启动**：
```bash
pm2 unstartup
```

---

## 📝 开发建议

### 使用方式A（手动启动）当：
- ✅ 正在开发或调试代码
- ✅ 需要看到实时日志
- ✅ 需要频繁重启测试

### 使用方式B（PM2启动）当：
- ✅ 生产环境运行
- ✅ 需要后台长时间运行
- ✅ 需要崩溃自动重启
- ✅ 需要开机自启动

---

## 🎯 完整启动流程总结

### 首次启动

```bash
# 1. 安装系统依赖
brew install ta-lib go node  # macOS
# 或 sudo apt-get install libta-lib0-dev golang-go nodejs  # Ubuntu

# 2. 克隆项目
git clone https://github.com/tinkle-community/nofx.git
cd nofx

# 3. 安装项目依赖
go mod download
cd web && npm install && cd ..

# 4. 配置
cp config.json.example config.json
nano config.json  # 填入API密钥

# 5. 启动（选择一种）
# 方式A：手动启动
go build -o nofx && ./nofx  # 终端1
cd web && npm run dev        # 终端2

# 方式B：PM2启动
npm install -g pm2
chmod +x pm2.sh
./pm2.sh start
```

### 日常启动

```bash
# 方式A：手动启动
./nofx          # 终端1
cd web && npm run dev  # 终端2

# 方式B：PM2启动
./pm2.sh start
```

---

## 🆘 获取帮助

- **查看日志**：`./pm2.sh logs` 或终端输出
- **查看状态**：`./pm2.sh status`
- **GitHub Issues**：[提交问题](https://github.com/tinkle-community/nofx/issues)
- **Telegram社区**：[NOFX Developer Community](https://t.me/nofx_dev_community)

---

**🎉 现在你已经可以在本地运行NOFX了！**

访问 http://localhost:5173（手动启动）或 http://localhost:3000（PM2启动）查看界面。

