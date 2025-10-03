# 聊天栏菜单插件

**前置插件**：为其他插件提供聊天栏菜单系统，支持参数类型校验和交互式输入（移植自 ToolDelta）

## 功能特性

### ✨ 核心功能

- ✅ **命令注册 API**：其他插件可以注册聊天栏命令
- ✅ **参数类型校验**：支持 String、Int、Float、Bool 四种类型
- ✅ **交互式输入**：参数不足时自动进入交互式输入模式
- ✅ **默认值支持**：参数可以设置默认值
- ✅ **权限控制**：支持 OP-only 命令，非 OP 玩家不可见
- ✅ **帮助菜单**：自动生成分页帮助菜单，显示所有注册的命令
- ✅ **跨平台支持**：基于 Hashicorp go-plugin，支持 Windows/Linux/macOS/Android

### 🎨 高级特性

- ✅ **配置文件支持**：完整的 YAML 配置文件
- ✅ **配置热重载**：无需重启即可重新加载配置
- ✅ **两种菜单样式**：
  - 默认样式：经典列表样式，显示命令、参数和说明
  - 序号式样式：带序号的菜单，显示玩家状态（OP/创造模式）
- ✅ **自定义前缀**：支持自定义命令前缀（如 `.`、`/`、`!`）
- ✅ **自定义样式**：支持自定义菜单颜色、格式、提示文本
- ✅ **多语言支持**：所有错误消息和提示文本均可配置
- ✅ **OP 权限检查**：实时检查玩家 OP 权限
- ✅ **创造模式检查**：检测玩家是否为创造模式

## 安装

### 方式 1：自动编译（推荐）

```bash
# 插件目录结构
plugins/chatbar-menu/
├── main.go          # 插件源码
├── config.yaml      # 配置文件
├── plugin.yaml      # 插件清单
└── go.mod           # 依赖声明

# 执行 reload 时自动编译
```

FunInterwork 会自动检测到 `main.go` 并编译为可执行文件。

### 方式 2：手动编译

```bash
cd plugins/chatbar-menu
go build -o chatbar-menu .
```

## 配置文件

### config.yaml

```yaml
# 命令前缀（留空表示无前缀）
prefix: "."

# help 命令触发词
help_triggers:
  - "help"
  - "帮助"
  - "?"

# 每页显示的命令数量
page_size: 10

# 是否启用序号式菜单样式
enable_numbered_menu: false

# 默认菜单样式配置
default_menu_style:
  header: "§a===== 聊天栏菜单帮助 (第 {page}/{total_page} 页) ====="
  command_format: "§e{prefix}{triggers}{args} §7- §f{usage}{op_tag}"
  op_tag: " §c[OP]"
  footer: "§7使用 {prefix}help <页数> 查看其他页"

# 序号式菜单样式配置
numbered_menu_style:
  header: "§6§l========== 菜单系统 =========="
  status_line: "§7状态: {op_status} {creative_status}"
  command_format: "§a[{index}] §e{triggers} §7{usage}"
  usage_hint: "§7输入序号或命令名执行"
  footer: "§6§l=============================="
  op_status:
    is_op: "§a[OP]"
    not_op: "§7[玩家]"
  creative_status:
    is_creative: "§b[创造]"
    not_creative: "§7[生存]"

# 参数提示配置
argument_hints:
  required_format: "<{name}:{type}>"
  optional_format: "[{name}:{default}]"
  type_names:
    string: "字符串"
    int: "整数"
    float: "数值"
    bool: "true/false"

# 交互式输入配置
interactive_input:
  prompt_required: "§7请输入 §f{name} §7(类型: §f{type}§7)"
  prompt_optional: "§7请输入 §f{name} §7(默认: §f{default}§7) 输入 §f?§7 使用默认值"
  timeout: 60
  error_timeout: "§c输入超时，命令已取消"
  error_invalid: "§c输入错误: {error}，请重新输入"
  use_default_inputs:
    - "?"
    - "？"

# 错误消息配置
error_messages:
  command_not_found: "§c未知命令，输入 {prefix}help 查看帮助"
  permission_denied: "§c创造模式或者 OP 才可以使用该菜单项"
  args_too_many: "§c参数过多，最多需要 {max} 个参数"
  args_too_few: "§c参数不足，至少需要 {min} 个参数"
  invalid_type: "§c{value} 不是有效的{type}"
  command_failed: "§c命令执行失败: {error}"
```

## 使用方法

### 玩家使用

```bash
# 查看帮助菜单（第 1 页）
.help

# 查看第 2 页
.help 2

# 重载配置（OP only）
.menu-reload
```

### 插件开发者 API

```go
package main

import (
    "github.com/hashicorp/go-plugin"
    "github.com/maoqijie/FIN-plugin/sdk"
)

type MyPlugin struct {
    ctx *sdk.Context
}

func (p *MyPlugin) Init(ctx *sdk.Context) error {
    p.ctx = ctx

    // 获取聊天栏菜单 API
    chatbarMenuAPI := ctx.GetPluginAPI("chatbar-menu")
    if chatbarMenuAPI == nil {
        ctx.LogError("chatbar-menu 插件未加载")
        return nil
    }

    // 类型断言
    chatbarMenu, ok := chatbarMenuAPI.(interface {
        RegisterCommand(MenuCommand) error
    })
    if !ok {
        ctx.LogError("chatbar-menu API 版本不兼容")
        return nil
    }

    // 注册命令
    chatbarMenu.RegisterCommand(MenuCommand{
        Triggers: []string{"tp", "传送"},
        ArgHints: []ArgHint{
            {Name: "x", Type: ArgTypeInt, DefaultValue: nil},    // 必填
            {Name: "y", Type: ArgTypeInt, DefaultValue: 64},      // 可选
            {Name: "z", Type: ArgTypeInt, DefaultValue: nil},    // 必填
        },
        Usage:   "传送到指定坐标",
        Handler: p.handleTeleport,
        OpOnly:  true, // 仅 OP 可用
    })

    return nil
}

func (p *MyPlugin) handleTeleport(playerName string, args []interface{}) error {
    x := args[0].(int)
    y := args[1].(int)
    z := args[2].(int)

    gu := p.ctx.GameUtils()
    cmd := fmt.Sprintf(`tp "%s" %d %d %d`, playerName, x, y, z)
    _, err := gu.IsCmdSuccess(cmd, 3.0)

    if err != nil {
        return fmt.Errorf("传送失败: %w", err)
    }

    gu.SayTo(playerName, "§a传送成功！")
    return nil
}
```

### MenuCommand 结构

```go
type MenuCommand struct {
    Triggers []string                                       // 触发词列表
    ArgHints []ArgHint                                      // 参数提示
    Usage    string                                         // 用法说明
    Handler  func(playerName string, args []interface{}) error // 回调函数
    OpOnly   bool                                           // 是否仅管理员可用
}

type ArgHint struct {
    Name         string      // 参数名称
    Type         ArgType     // 参数类型
    DefaultValue interface{} // 默认值，nil 表示必填
}

type ArgType int

const (
    ArgTypeString ArgType = iota
    ArgTypeInt
    ArgTypeFloat
    ArgTypeBool
)
```

## 工作流程

### 1. 命令执行流程

```
玩家输入 ".tp 100 200"
  ↓
检查前缀 "."
  ↓
分割命令和参数 ["tp", "100", "200"]
  ↓
查找命令 "tp"
  ↓
检查权限（OP only）
  ↓
解析参数 [100, 64, 200] （y 使用默认值）
  ↓
调用 Handler(player, args)
  ↓
返回结果
```

### 2. 交互式输入流程

```
玩家输入 ".tp" （缺少参数）
  ↓
检测到参数不足
  ↓
显示提示 "请输入 x (类型: 整数)"
  ↓
等待玩家输入（60秒超时）
  ↓
解析输入值
  ↓
重复直到所有参数填完
  ↓
调用 Handler(player, args)
```

### 3. 权限检查流程

```
玩家使用 OP 命令
  ↓
调用 GameUtils.IsOp(player)
  ↓
执行 "tag <player> list" 测试权限
  ↓
返回是否为 OP
  ↓
非 OP 显示 "permission_denied" 消息
```

## 菜单样式对比

### 默认样式

```
§a===== 聊天栏菜单帮助 (第 1/2 页) =====
§e.tp/传送 <x:整数> [y:64] <z:整数> §7- §f传送到指定坐标 §c[OP]
§e.help/帮助 [页数:1] §7- §f显示帮助菜单
§7使用 .help <页数> 查看其他页
```

### 序号式样式

```
§6§l========== 菜单系统 ==========
§7状态: §a[OP] §b[创造]
§a[1] §e.tp/传送 §7传送到指定坐标
§a[2] §e.help/帮助 §7显示帮助菜单
§7输入序号或命令名执行
§6§l==============================
```

## 参数类型说明

| 类型 | 描述 | 示例 | 错误示例 |
|-----|------|------|---------|
| `ArgTypeString` | 字符串 | `"hello"`, `"world"` | 无 |
| `ArgTypeInt` | 整数 | `123`, `-456` | `"abc"`, `3.14` |
| `ArgTypeFloat` | 浮点数 | `3.14`, `-0.5` | `"abc"`, `NaN`, `Inf` |
| `ArgTypeBool` | 布尔值 | `"true"`, `"false"`, `"是"`, `"否"`, `"1"`, `"0"` | `"maybe"` |

## 错误处理

插件会根据配置文件中的错误消息模板显示友好的错误提示：

```
§c参数过多，最多需要 3 个参数
§c参数不足，至少需要 2 个参数
§c输入错误: 123.45 不是有效的整数，请重新输入
§c输入超时，命令已取消
§c命令执行失败: 传送失败: 玩家不在线
```

## 配置热重载

OP 玩家可以在游戏中使用以下命令重载配置：

```bash
.menu-reload
```

这会重新读取 `config.yaml` 并应用新配置，无需重启服务器。

## 从 ToolDelta 迁移

本插件完全移植自 ToolDelta 的"前置_聊天栏菜单"插件，并增强了以下功能：

- ✅ 完整的类型校验（NaN、Infinity 检查）
- ✅ 配置文件支持（ToolDelta 原本在代码中硬编码）
- ✅ 配置热重载
- ✅ 跨平台支持（ToolDelta 仅支持 Python 环境）
- ✅ 更好的错误处理
- ✅ OP 权限检查（使用 GameUtils.IsOp）
- ✅ 创造模式检查（使用 querytarget 命令）

## 技术细节

### 编译模式

- **开发模式**：源码自动编译
- **生产模式**：预编译二进制文件（CGO_ENABLED=0）

### 通信协议

- 基于 gRPC 的进程间通信
- 每个插件独立进程，崩溃不影响主程序
- 性能开销：~0.1-0.5ms 延迟，~10-20MB 内存

### 依赖版本

- go 1.24+
- hashicorp/go-plugin v1.6.2
- google.golang.org/grpc v1.58.3
- gopkg.in/yaml.v3 v3.0.1

## 常见问题

### Q: 插件加载失败？

A: 确保：
1. 插件目录中有 `config.yaml` 和 `plugin.yaml`
2. 如果是源码模式，确保有 `main.go` 和 `go.mod`
3. 查看主程序日志中的详细错误信息

### Q: 配置文件修改后不生效？

A: 使用 `.menu-reload` 命令重载配置，或重启主程序。

### Q: 如何添加自定义命令？

A: 参考上面的"插件开发者 API"示例，在你的插件中调用 `RegisterCommand` 即可。

### Q: 如何实现多语言支持？

A: 修改 `config.yaml` 中的所有文本字段为目标语言即可。

## 版本历史

- **v1.0.0** (2025-10-02)
  - ✅ 完整移植 ToolDelta 聊天栏菜单功能
  - ✅ 添加配置文件支持
  - ✅ 支持两种菜单样式
  - ✅ 实现权限检查
  - ✅ 实现配置热重载
  - ✅ 跨平台支持（基于 go-plugin）

## 许可证

本插件基于 ToolDelta 的"前置_聊天栏菜单"移植，保持原作者版权。

## 贡献者

- ToolDelta 原作者：SuperScript/猫猫
- FunInterwork 移植：FunInterwork Team
