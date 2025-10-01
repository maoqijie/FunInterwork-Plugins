# 示例市场插件 (example-plugin)

这是一个演示如何开发 FunInterwork 插件市场插件的示例。

## 功能特性

### 1. 控制台命令
- `example` - 执行示例命令，显示插件信息和当前在线玩家数

### 2. 事件监听

#### 玩家加入事件
- 当玩家加入游戏时，在控制台打印欢迎消息
- 向 MC 服务器发送欢迎消息（tellraw）
- 向所有绑定的 QQ 群发送通知

#### QQ 消息事件
- 监听 QQ 群消息
- 响应 `!状态` 命令，返回当前在线玩家数

## 插件配置

```yaml
name: example-plugin
displayName: 示例市场插件
version: 1.0.0
description: 这是一个演示如何开发插件市场插件的示例
author: FunInterwork Team
source: market  # 标记为市场插件
marketName: example-plugin  # 插件市场标识符
```

**重要字段：**
- `source: market` - 必须设置为 `market`，标识这是插件市场插件
- `marketName` - 插件在市场中的唯一标识符，与用户中心数据库保持一致

## 使用方法

### 从插件市场安装

1. **登录用户中心**
   - 访问 https://funinterwork.yeah114.top
   - 登录账号

2. **获取插件**
   - 进入"插件市场"
   - 找到"示例市场插件"
   - 点击"获取"（免费）或"购买"（付费）

3. **装载插件**
   - 进入"我的插件"
   - 找到"示例市场插件"
   - 勾选"装载"复选框

4. **启动客户端**
   ```bash
   cd ~/FunInterwork
   go run ./cmd/main --config config.json
   ```

5. **插件自动加载**
   - 客户端会自动验证授权
   - 从 GitHub 下载插件（如果本地不存在）
   - 检查版本并自动更新
   - 加载插件并启动

### 本地开发测试

如果你想修改此插件进行本地测试：

1. **克隆到本地**
   ```bash
   cd ~/FunInterwork/plugins
   cp -r /path/to/example-plugin ./
   ```

2. **修改为本地插件**
   编辑 `plugin.yaml`，将 `source: market` 改为 `source: local`

3. **重载插件**
   在控制台输入：
   ```
   reload
   ```

## 代码结构

```go
type ExamplePlugin struct {
    ctx sdk.Context  // 插件上下文，提供 Bot/Server/QQ/Interwork 访问
}

// 插件生命周期
func (p *ExamplePlugin) Init(ctx sdk.Context) error    // 初始化
func (p *ExamplePlugin) Start() error                   // 启动
func (p *ExamplePlugin) Stop() error                    // 停止
func (p *ExamplePlugin) GetInfo() sdk.PluginInfo       // 获取插件信息

// 插件导出入口（必须）
func NewPlugin() sdk.Plugin {
    return &ExamplePlugin{}
}
```

### 事件订阅

```go
// 玩家事件
ctx.SubscribePlayerEvent(sdk.PlayerJoined, p.onPlayerJoined)
ctx.SubscribePlayerEvent(sdk.PlayerLeft, p.onPlayerLeft)

// QQ 事件
ctx.SubscribeQQEvent(sdk.QQGroupMessage, p.onQQMessage)
ctx.SubscribeQQEvent(sdk.QQPrivateMessage, p.onPrivateMessage)
```

### 控制台命令

```go
// 注册命令
ctx.RegisterConsoleCommand("example", "示例命令", p.handleExampleCommand)

// 命令处理函数
func (p *ExamplePlugin) handleExampleCommand(args []string) {
    // args 包含命令参数
    fmt.Printf("收到命令，参数: %v\n", args)
}
```

### 访问全局状态

```go
// 获取 Bot 接口（Minecraft 客户端）
bot := p.ctx.GetBot()
playerList := bot.GetPlayerList()

// 获取 Server 接口（MC 服务器通信）
server := p.ctx.GetServer()
server.SendMessage("Hello, Minecraft!")

// 获取 QQ 接口（QQ 机器人）
qq := p.ctx.GetQQ()
qq.SendGroupMessage(123456789, "Hello, QQ!")

// 获取 Interwork 接口（互通配置）
interwork := p.ctx.GetInterwork()
groups := interwork.GetGroups()
```

## 开发建议

### 1. 错误处理
始终检查接口是否为 nil：
```go
if bot := p.ctx.GetBot(); bot != nil {
    // 安全使用 bot
}
```

### 2. 日志输出
使用统一的日志前缀：
```go
fmt.Printf("[ExamplePlugin] 日志消息\n")
```

### 3. 资源清理
在 `Stop()` 中清理资源：
```go
func (p *ExamplePlugin) Stop() error {
    // 关闭文件、连接等
    return nil
}
```

### 4. 版本管理
遵循语义化版本规范：
- 主版本号：不兼容的 API 变更
- 次版本号：向下兼容的功能性新增
- 修订号：向下兼容的问题修正

## 发布流程

### 1. 更新版本号
同时更新：
- `plugin.yaml` 中的 `version`
- `GetInfo()` 中的 `Version`

### 2. 提交代码
```bash
git add .
git commit -m "feat(example-plugin): 新功能描述"
git push
```

### 3. 创建 Tag
```bash
git tag example-plugin@1.0.0
git push origin example-plugin@1.0.0
```

### 4. GitHub Actions 自动打包
- 检测到 tag 后自动触发
- 打包为 `example-plugin.zip`
- 创建 GitHub Release
- 上传到 Release Assets

### 5. 客户端自动更新
用户下次启动客户端时会自动检测并下载新版本

## 授权说明

此插件标记为 `source: market`，加载时需要：

1. 用户已在用户中心购买/获取
2. 用户已在"我的插件"中勾选"装载"
3. 客户端配置了有效的 `plugin_market_config.json`
4. 授权验证通过

如果授权失败，会显示：
```
⚠ WARNING  example-plugin插件未经过授权，跳过启动
```

## 许可证

本示例插件采用 MIT 许可证。

## 参考资源

- **主项目仓库**：https://github.com/maoqijie/FunInterwork
- **插件 SDK**：https://github.com/maoqijie/FIN-plugin
- **用户中心**：https://funinterwork.yeah114.top
- **插件市场文档**：查看主项目的 `PLUGIN_MARKET_README.md`
