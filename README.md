# FunInterwork 插件市场

这是 FunInterwork 插件市场的官方插件仓库。所有上架到插件市场的插件都托管在此仓库中。

## 插件目录结构

每个插件都有独立的目录，目录名即为插件名称：

```
FunInterwork-Plugins/
├── example-plugin/           # 示例插件
│   ├── plugin.yaml          # 插件清单（必须）
│   ├── main.go              # 插件入口代码
│   └── README.md            # 插件说明文档
├── another-plugin/
│   ├── plugin.yaml
│   ├── main.go
│   └── ...
└── ...
```

## 插件开发规范

### 1. 插件清单 (plugin.yaml)

每个插件必须包含 `plugin.yaml` 清单文件，示例：

```yaml
name: example-plugin
displayName: 示例插件
version: 1.0.0
description: 这是一个示例插件
author: 作者名称
source: market  # 标记为市场插件（重要）
marketName: example-plugin  # 插件市场中的唯一标识符
```

**重要字段说明：**
- `source: market` - 必须设置为 `market`，标识这是插件市场插件
- `marketName` - 插件在市场中的唯一标识符，必须与用户中心数据库中的 `plugins.name` 一致
- `version` - 遵循语义化版本规范（如 1.0.0、1.2.3）

### 2. 插件代码

插件必须实现 `github.com/maoqijie/FIN-plugin/sdk` 接口：

```go
package main

import (
    "github.com/maoqijie/FIN-plugin/sdk"
)

type ExamplePlugin struct {
    ctx sdk.Context
}

func (p *ExamplePlugin) Init(ctx sdk.Context) error {
    p.ctx = ctx
    // 初始化逻辑
    return nil
}

func (p *ExamplePlugin) Start() error {
    // 启动逻辑
    return nil
}

func (p *ExamplePlugin) Stop() error {
    // 停止逻辑
    return nil
}

func (p *ExamplePlugin) GetInfo() sdk.PluginInfo {
    return sdk.PluginInfo{
        Name:        "example-plugin",
        DisplayName: "示例插件",
        Version:     "1.0.0",
        Description: "这是一个示例插件",
        Author:      "作者名称",
    }
}

// 插件导出入口
func NewPlugin() sdk.Plugin {
    return &ExamplePlugin{}
}
```

### 3. go.mod 依赖

每个插件应包含 `go.mod`，依赖 PluginFramework SDK：

```go
module github.com/maoqijie/FunInterwork-Plugins/example-plugin

go 1.21

require github.com/maoqijie/FIN-plugin v0.0.0
```

## 插件发布流程

### 自动发布（推荐）

1. **提交代码到仓库**
   ```bash
   git add your-plugin/
   git commit -m "feat(your-plugin): 添加新功能"
   git push
   ```

2. **创建 Git Tag**
   ```bash
   # 格式：插件名称@版本号
   git tag your-plugin@1.0.0
   git push origin your-plugin@1.0.0
   ```

3. **GitHub Actions 自动打包**
   - 自动检测 tag 格式 `plugin-name@version`
   - 自动压缩插件目录为 `plugin-name.zip`
   - 自动创建 GitHub Release
   - 自动上传插件包到 Release Assets

### 手动发布

1. **压缩插件目录**
   ```bash
   cd your-plugin
   zip -r your-plugin.zip .
   ```

2. **创建 GitHub Release**
   - 前往 GitHub 仓库页面
   - 点击 "Releases" → "Create a new release"
   - Tag 格式：`your-plugin@1.0.0`
   - 标题：`your-plugin v1.0.0`
   - 上传 `your-plugin.zip` 到 Assets

## 上架到插件市场

1. **联系管理员**
   - 提供插件名称、描述、价格等信息
   - 提供 GitHub 仓库路径

2. **管理员在用户中心创建插件记录**
   - 在 `plugins` 表中创建插件信息
   - 设置 `github_repo` 为 `maoqijie/FunInterwork-Plugins`
   - 设置 `name` 与插件 `marketName` 一致

3. **发布版本**
   - 在 `plugin_versions` 表中创建版本记录
   - 设置 `download_url` 为 GitHub Release 的 zip 下载链接

## 插件更新

1. **修改代码并更新版本号**
   - 更新 `plugin.yaml` 中的 `version`
   - 更新 `GetInfo()` 中的版本号

2. **提交并创建新 Tag**
   ```bash
   git add .
   git commit -m "feat(your-plugin): 版本 1.1.0 新功能"
   git tag your-plugin@1.1.0
   git push origin your-plugin@1.1.0
   ```

3. **客户端自动更新**
   - 用户启动客户端时会自动检测插件版本
   - 发现新版本会自动下载并替换

## 插件授权机制

所有市场插件在加载前都会通过用户中心验证授权：

1. **客户端加载插件时**：
   - 检测到 `source: market`
   - 发送加密授权请求到用户中心
   - 携带用户 API Key 和插件 `marketName`

2. **用户中心验证**：
   - 检查用户是否已购买/获取该插件
   - 检查 `is_loaded` 状态是否为 true
   - 检查授权是否过期（如有到期时间）

3. **加载结果**：
   - ✅ 授权成功：显示绿底白字 `SUCCESS`，继续加载
   - ⚠️ 授权失败：显示黄底白字 `WARNING`，跳过加载

## 本地测试

开发插件时，可以在本地测试，无需授权验证：

1. **创建插件**
   ```bash
   # 在 FunInterwork 客户端控制台输入
   create
   ```

2. **设置为本地插件**
   - 在生成的 `plugin.yaml` 中设置 `source: local`
   - 或者不设置 `source` 字段（默认为本地）

3. **本地插件特点**：
   - 不需要授权验证
   - 不会从 GitHub 下载
   - 即使插件市场初始化失败也能加载

4. **转换为市场插件**：
   - 将 `source: local` 改为 `source: market`
   - 添加 `marketName` 字段
   - 上传到此仓库并发布 Release

## 示例插件

参考 `example-plugin/` 目录查看完整的市场插件示例。

## 相关链接

- **用户中心**：https://funinterwork.yeah114.top
- **主项目仓库**：https://github.com/maoqijie/FunInterwork
- **插件 SDK**：https://github.com/maoqijie/FIN-plugin
- **插件市场文档**：查看主项目的 `PLUGIN_MARKET_README.md`

## 常见问题

### 1. 插件无法加载，显示"未经过授权"

**原因**：
- 用户未在用户中心购买/获取该插件
- 用户未在"我的插件"中勾选"装载"
- 插件的 `marketName` 与用户中心数据库不一致

**解决**：
1. 登录用户中心
2. 在"插件市场"购买/获取插件
3. 在"我的插件"中勾选"装载"
4. 检查 `marketName` 是否与数据库中 `plugins.name` 一致

### 2. 插件下载失败

**原因**：
- GitHub Release 不存在
- Release 中没有对应的 zip 文件
- 网络连接问题

**解决**：
1. 检查 GitHub Release 是否存在
2. 确认 Release Assets 中有插件 zip 文件
3. 手动下载 zip 并解压到 `plugins/` 目录

### 3. 版本更新不生效

**原因**：
- `plugin.yaml` 中的 version 未更新
- GitHub Release tag 格式错误
- 用户中心未更新版本记录

**解决**：
1. 更新 `plugin.yaml` 的 `version` 字段
2. 确保 tag 格式为 `plugin-name@x.y.z`
3. 通知管理员更新用户中心版本记录

## 贡献指南

欢迎提交新插件！请确保：

1. 插件代码遵循 Go 编码规范
2. 包含完整的 `plugin.yaml` 清单
3. 提供详细的 README.md 说明
4. 测试插件功能正常
5. 遵循语义化版本规范

提交 Pull Request 前，请确保插件可以正常编译和运行。

## 许可证

各插件的许可证由插件作者自行决定，请查看各插件目录下的 LICENSE 文件。
