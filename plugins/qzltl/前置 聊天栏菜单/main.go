package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/maoqijie/FIN-plugin/sdk"
	"gopkg.in/yaml.v3"
)

// ChatbarMenu 聊天栏菜单插件（前置插件）
type ChatbarMenu struct {
	ctx      *sdk.Context
	mu       sync.RWMutex
	commands map[string]*MenuCommand
	config   *MenuConfig
}

// MenuConfig 菜单配置（从 config.yaml 加载）
type MenuConfig struct {
	Prefix               string                `yaml:"prefix"`
	HelpTriggers         []string              `yaml:"help_triggers"`
	PageSize             int                   `yaml:"page_size"`
	EnableNumberedMenu   bool                  `yaml:"enable_numbered_menu"`
	DefaultMenuStyle     MenuStyle             `yaml:"default_menu_style"`
	NumberedMenuStyle    NumberedMenuStyle     `yaml:"numbered_menu_style"`
	ArgumentHints        ArgumentHintsConfig   `yaml:"argument_hints"`
	InteractiveInput     InteractiveInputConfig `yaml:"interactive_input"`
	ErrorMessages        ErrorMessagesConfig   `yaml:"error_messages"`
}

// MenuStyle 默认菜单样式
type MenuStyle struct {
	Header        string `yaml:"header"`
	CommandFormat string `yaml:"command_format"`
	OpTag         string `yaml:"op_tag"`
	Footer        string `yaml:"footer"`
}

// NumberedMenuStyle 序号式菜单样式
type NumberedMenuStyle struct {
	Header         string           `yaml:"header"`
	StatusLine     string           `yaml:"status_line"`
	CommandFormat  string           `yaml:"command_format"`
	UsageHint      string           `yaml:"usage_hint"`
	Footer         string           `yaml:"footer"`
	OpStatus       StatusTextConfig `yaml:"op_status"`
	CreativeStatus StatusTextConfig `yaml:"creative_status"`
	MemberStatus   StatusTextConfig `yaml:"member_status"`
	ExitHint       string           `yaml:"exit_hint"`
}

// StatusTextConfig 状态文本配置
type StatusTextConfig struct {
	IsOp        string `yaml:"is_op"`
	NotOp       string `yaml:"not_op"`
	IsCreative  string `yaml:"is_creative"`
	NotCreative string `yaml:"not_creative"`
	IsMember    string `yaml:"is_member"`
	NotMember   string `yaml:"not_member"`
}

// ArgumentHintsConfig 参数提示配置
type ArgumentHintsConfig struct {
	RequiredFormat string            `yaml:"required_format"`
	OptionalFormat string            `yaml:"optional_format"`
	TypeNames      map[string]string `yaml:"type_names"`
}

// InteractiveInputConfig 交互式输入配置
type InteractiveInputConfig struct {
	PromptRequired    string   `yaml:"prompt_required"`
	PromptOptional    string   `yaml:"prompt_optional"`
	Timeout           int      `yaml:"timeout"`
	ErrorTimeout      string   `yaml:"error_timeout"`
	ErrorInvalid      string   `yaml:"error_invalid"`
	UseDefaultInputs  []string `yaml:"use_default_inputs"`
}

// ErrorMessagesConfig 错误消息配置
type ErrorMessagesConfig struct {
	CommandNotFound   string `yaml:"command_not_found"`
	PermissionDenied  string `yaml:"permission_denied"`
	ArgsTooMany       string `yaml:"args_too_many"`
	ArgsTooFew        string `yaml:"args_too_few"`
	InvalidType       string `yaml:"invalid_type"`
	CommandFailed     string `yaml:"command_failed"`
}

// ArgType 参数类型
type ArgType int

const (
	ArgTypeString ArgType = iota
	ArgTypeInt
	ArgTypeFloat
	ArgTypeBool
)

// ArgHint 参数提示
type ArgHint struct {
	Name         string      // 参数名称
	Type         ArgType     // 参数类型
	DefaultValue interface{} // 默认值，nil 表示必填
}

// MenuCommand 菜单命令
type MenuCommand struct {
	Triggers []string                                       // 触发词列表
	ArgHints []ArgHint                                      // 参数提示
	Usage    string                                         // 用法说明
	Handler  func(playerName string, args []interface{}) error // 回调函数
	OpOnly   bool                                           // 是否仅管理员可用
}

// Init 初始化插件
func (p *ChatbarMenu) Init(ctx *sdk.Context) error {
	p.ctx = ctx
	p.commands = make(map[string]*MenuCommand)

	// 加载配置文件
	if err := p.loadConfig(); err != nil {
		ctx.LogError("加载配置文件失败: %v，使用默认配置", err)
		p.config = p.getDefaultConfig()

		// 保存默认配置到文件
		if err := p.saveConfig(); err != nil {
			ctx.LogError("保存默认配置失败: %v", err)
		} else {
			ctx.LogSuccess("已生成默认配置文件")
		}
	}

	// 注册为 API 插件
	ctx.RegisterPluginAPI("chatbar-menu", sdk.PluginAPIVersion{Major: 1, Minor: 0, Patch: 0}, p)

	// 监听聊天消息
	ctx.ListenChatWithPriority(p.onChat, 100) // 高优先级

	// 根据配置注册不同的 help 命令
	if p.config.EnableNumberedMenu {
		// 序号式菜单：无需参数
		p.RegisterCommand(MenuCommand{
			Triggers: p.config.HelpTriggers,
			ArgHints: []ArgHint{},
			Usage:    "打开菜单",
			Handler:  p.showNumberedMenuInteractive,
			OpOnly:   false,
		})
	} else {
		// 传统分页菜单：需要页码参数
		p.RegisterCommand(MenuCommand{
			Triggers: p.config.HelpTriggers,
			ArgHints: []ArgHint{
				{Name: "页数", Type: ArgTypeInt, DefaultValue: int(1)},
			},
			Usage:   "显示帮助菜单",
			Handler: p.showHelp,
			OpOnly:  false,
		})
	}

	// 注册配置重载命令
	p.RegisterCommand(MenuCommand{
		Triggers: []string{"menu-reload", "菜单重载"},
		ArgHints: []ArgHint{},
		Usage:    "重载菜单配置文件",
		Handler:  p.reloadConfig,
		OpOnly:   true,
	})

	ctx.LogSuccess("聊天栏菜单系统已初始化 (前缀: %s)", p.config.Prefix)
	return nil
}

// loadConfig 加载配置文件
func (p *ChatbarMenu) loadConfig() error {
	// 直接使用 SDK 提供的 DataPath，它会返回正确的插件数据目录
	configPath := p.ctx.FormatDataPath("config.yaml")

	p.ctx.LogInfo("尝试加载配置文件: %s", configPath)

	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析 YAML
	config := &MenuConfig{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	p.config = config
	p.ctx.LogInfo("配置文件加载成功: %s", configPath)
	return nil
}

// saveConfig 保存配置到文件
func (p *ChatbarMenu) saveConfig() error {
	// 直接使用 SDK 提供的 DataPath
	configPath := p.ctx.FormatDataPath("config.yaml")

	// 序列化为 YAML
	data, err := yaml.Marshal(p.config)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	p.ctx.LogInfo("配置已保存到: %s", configPath)
	return nil
}

// getDefaultConfig 返回默认配置
func (p *ChatbarMenu) getDefaultConfig() *MenuConfig {
	return &MenuConfig{
		Prefix:             ".",
		HelpTriggers:       []string{"help"},
		PageSize:           6,
		EnableNumberedMenu: true,
		DefaultMenuStyle: MenuStyle{
			Header:        "§r========== §bFunInterWork§r ==========\n§r§d§l❒ §r§d权限: {op_status} {creative_status} {member_status}",
			CommandFormat: " §f< {triggers}§f > {args} §7>>> §f§o{usage}§r§7",
			OpTag:         "",
			Footer:        "§r§f============§7[§a{page} §7/ §a{total_page}§7]§f=============\n§r>>> §7输入 {prefix}help <页数> 可以跳转到该页",
		},
		NumberedMenuStyle: NumberedMenuStyle{
			Header:        "§r========== §bFunInterWork§r ==========\n§r§d§l❒ §r§d权限: {op_status} {creative_status} {member_status}",
			StatusLine:    "",
			CommandFormat: " §b{index} - §a{triggers}§f {args} §7>>> §f§o{usage}§r§7",
			UsageHint:     "",
			Footer:        "§7[§a{page} §7/ §a{total_page}§7] §r§7输入 §6-§7/§a+ §f翻到上/下一页 §cq§7退出",
			OpStatus: StatusTextConfig{
				IsOp:  "§r[§a管理选项§l✔§r]",
				NotOp: "§r[§c管理选项§l✘§r]",
			},
			CreativeStatus: StatusTextConfig{
				IsCreative:  "§r[§a创造选项§l✔§r]",
				NotCreative: "§r[§c创造选项§l✘§r]",
			},
			MemberStatus: StatusTextConfig{
				IsMember:  "§r[§a成员选项§l✔§r]",
				NotMember: "§r[§c成员选项§l✘§r]",
			},
			ExitHint: "❒ §6菜单已退出",
		},
		ArgumentHints: ArgumentHintsConfig{
			RequiredFormat: "<{name}:{type}>",
			OptionalFormat: "[{name}:{default}]",
			TypeNames: map[string]string{
				"string": "字符串",
				"int":    "整数",
				"float":  "数值",
				"bool":   "true/false",
			},
		},
		InteractiveInput: InteractiveInputConfig{
			PromptRequired:   "§7请输入 §f{name} §7(类型: §f{type}§7)",
			PromptOptional:   "§7请输入 §f{name} §7(默认: §f{default}§7) 输入 §f?§7 使用默认值",
			Timeout:          60,
			ErrorTimeout:     "§c输入超时，命令已取消",
			ErrorInvalid:     "§c输入错误: {error}，请重新输入",
			UseDefaultInputs: []string{"?", "？"},
		},
		ErrorMessages: ErrorMessagesConfig{
			CommandNotFound:  "§c未知命令，输入 {prefix}help 查看帮助",
			PermissionDenied: "§c创造模式或者 OP 才可以使用该菜单项",
			ArgsTooMany:      "§c参数过多，最多需要 {max} 个参数",
			ArgsTooFew:       "§c参数不足，至少需要 {min} 个参数",
			InvalidType:      "§c{value} 不是有效的{type}",
			CommandFailed:    "§c命令执行失败: {error}",
		},
	}
}

// reloadConfig 重载配置文件
func (p *ChatbarMenu) reloadConfig(player string, args []interface{}) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.loadConfig(); err != nil {
		return fmt.Errorf("重载配置失败: %w", err)
	}

	p.sendMessage(player, "§a配置文件重载成功")
	p.ctx.LogSuccess("配置文件已重载")
	return nil
}

// Start 启动插件
func (p *ChatbarMenu) Start() error {
	p.ctx.LogSuccess("聊天栏菜单系统已启动，命令前缀: %s", p.config.Prefix)
	return nil
}

// Stop 停止插件
func (p *ChatbarMenu) Stop() error {
	p.ctx.LogWarning("聊天栏菜单系统正在停止...")
	return nil
}

// GetInfo 返回插件信息
func (p *ChatbarMenu) GetInfo() sdk.PluginInfo {
	return sdk.PluginInfo{
		Name:        "chatbar-menu",
		DisplayName: "聊天栏菜单",
		Version:     "1.0.0",
		Description: "前置插件：为其他插件提供聊天栏菜单系统，支持参数类型校验和交互式输入",
		Author:      "FunInterwork",
	}
}

// RegisterCommand API：注册菜单命令
func (p *ChatbarMenu) RegisterCommand(cmd MenuCommand) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// 验证命令
	if len(cmd.Triggers) == 0 {
		return fmt.Errorf("至少需要一个触发词")
	}
	if cmd.Handler == nil {
		return fmt.Errorf("回调函数不能为空")
	}

	// 检查触发词冲突
	for _, trigger := range cmd.Triggers {
		trigger = strings.TrimPrefix(trigger, p.config.Prefix)
		if _, exists := p.commands[trigger]; exists {
			return fmt.Errorf("触发词 %s 已被注册", trigger)
		}
	}

	// 注册命令
	for _, trigger := range cmd.Triggers {
		trigger = strings.TrimPrefix(trigger, p.config.Prefix)
		p.commands[trigger] = &cmd
	}

	p.ctx.LogInfo("注册命令: %v -> %s", cmd.Triggers, cmd.Usage)
	return nil
}

// UnregisterCommand API：取消注册命令
func (p *ChatbarMenu) UnregisterCommand(trigger string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	trigger = strings.TrimPrefix(trigger, p.config.Prefix)
	delete(p.commands, trigger)
}

// onChat 聊天消息处理
func (p *ChatbarMenu) onChat(event *sdk.ChatEvent) {
	msg := event.Message
	player := event.Sender

	// 检查是否有前缀
	if p.config.Prefix != "" {
		if !strings.HasPrefix(msg, p.config.Prefix) {
			return
		}
		msg = strings.TrimPrefix(msg, p.config.Prefix)
	}

	// 分割命令和参数
	parts := strings.Fields(msg)
	if len(parts) == 0 {
		return
	}

	trigger := parts[0]
	args := parts[1:]

	// 查找命令
	p.mu.RLock()
	cmd, exists := p.commands[trigger]
	p.mu.RUnlock()

	if !exists {
		// 未找到命令，不处理
		return
	}

	// 取消事件传播（不转发到 QQ）
	event.Cancelled = true
	p.ctx.CancelMessage(player, event.Message)

	// 权限检查
	if cmd.OpOnly {
		if !p.isPlayerOp(player) {
			p.sendMessage(player, p.config.ErrorMessages.PermissionDenied)
			p.ctx.LogWarning("%s 无权限使用 OP 命令: %s", player, trigger)
			return
		}
	}

	// 解析参数
	parsedArgs, err := p.parseArgs(player, cmd, args)
	if err != nil {
		p.sendMessage(player, "§c"+err.Error())
		return
	}

	// 执行命令
	handlerErr := cmd.Handler(player, parsedArgs)
	if handlerErr != nil {
		errorMsg := p.replaceVars(p.config.ErrorMessages.CommandFailed, map[string]string{
			"{error}": handlerErr.Error(),
		})
		p.sendMessage(player, errorMsg)
		p.ctx.LogError("命令 %s 执行失败: %v", trigger, handlerErr)
	}
}

// parseArgs 解析参数
func (p *ChatbarMenu) parseArgs(player string, cmd *MenuCommand, args []string) ([]interface{}, error) {
	result := make([]interface{}, len(cmd.ArgHints))

	// 检查参数数量
	requiredCount := 0
	for _, hint := range cmd.ArgHints {
		if hint.DefaultValue == nil {
			requiredCount++
		}
	}

	if len(args) < requiredCount {
		// 参数不足，启动交互式输入
		return p.askForArgs(player, cmd)
	}

	if len(args) > len(cmd.ArgHints) {
		errorMsg := p.replaceVars(p.config.ErrorMessages.ArgsTooMany, map[string]string{
			"{max}": fmt.Sprintf("%d", len(cmd.ArgHints)),
		})
		return nil, fmt.Errorf(errorMsg)
	}

	// 解析提供的参数
	for i, hint := range cmd.ArgHints {
		if i < len(args) {
			// 解析用户提供的参数
			val, err := p.parseArgValue(args[i], hint.Type)
			if err != nil {
				return nil, fmt.Errorf("参数 %s: %v", hint.Name, err)
			}
			result[i] = val
		} else {
			// 使用默认值
			if hint.DefaultValue != nil {
				result[i] = hint.DefaultValue
			} else {
				errorMsg := p.replaceVars(p.config.ErrorMessages.ArgsTooFew, map[string]string{
					"{min}": fmt.Sprintf("%d", requiredCount),
				})
				return nil, fmt.Errorf(errorMsg)
			}
		}
	}

	return result, nil
}

// askForArgs 交互式询问参数
func (p *ChatbarMenu) askForArgs(player string, cmd *MenuCommand) ([]interface{}, error) {
	result := make([]interface{}, len(cmd.ArgHints))

	for i := 0; i < len(cmd.ArgHints); {
		hint := cmd.ArgHints[i]

		// 根据配置显示参数提示
		var promptMsg string
		if hint.DefaultValue != nil {
			promptMsg = p.replaceVars(p.config.InteractiveInput.PromptOptional, map[string]string{
				"{name}":    hint.Name,
				"{default}": fmt.Sprintf("%v", hint.DefaultValue),
			})
		} else {
			promptMsg = p.replaceVars(p.config.InteractiveInput.PromptRequired, map[string]string{
				"{name}": hint.Name,
				"{type}": p.getTypeName(hint.Type),
			})
		}

		p.sendMessage(player, promptMsg)

		// 等待玩家输入（使用配置的超时时间）
		timeout := time.Duration(p.config.InteractiveInput.Timeout) * time.Second
		input, err := p.ctx.WaitMessage(player, timeout)
		if err != nil {
			p.sendMessage(player, p.config.InteractiveInput.ErrorTimeout)
			return nil, fmt.Errorf("输入超时")
		}

		// 检查是否使用默认值
		useDefault := false
		for _, defaultInput := range p.config.InteractiveInput.UseDefaultInputs {
			if input == defaultInput {
				useDefault = true
				break
			}
		}

		if useDefault && hint.DefaultValue != nil {
			result[i] = hint.DefaultValue
			i++
			continue
		}

		// 解析输入
		val, err := p.parseArgValue(input, hint.Type)
		if err != nil {
			errorMsg := p.replaceVars(p.config.InteractiveInput.ErrorInvalid, map[string]string{
				"{error}": err.Error(),
			})
			p.sendMessage(player, errorMsg)
			continue // 重新输入当前参数
		}
		result[i] = val
		i++
	}

	return result, nil
}

// replaceVars 替换字符串中的变量
func (p *ChatbarMenu) replaceVars(template string, vars map[string]string) string {
	result := template
	for key, value := range vars {
		result = strings.ReplaceAll(result, key, value)
	}
	return result
}

// parseArgValue 解析参数值
func (p *ChatbarMenu) parseArgValue(input string, argType ArgType) (interface{}, error) {
	switch argType {
	case ArgTypeString:
		return input, nil
	case ArgTypeInt:
		val, err := strconv.Atoi(input)
		if err != nil {
			return nil, fmt.Errorf("%s 不是有效的整数", input)
		}
		return val, nil
	case ArgTypeFloat:
		val, err := strconv.ParseFloat(input, 64)
		if err != nil {
			return nil, fmt.Errorf("%s 不是有效的数值", input)
		}
		return val, nil
	case ArgTypeBool:
		switch strings.ToLower(input) {
		case "true", "是", "1", "yes":
			return true, nil
		case "false", "否", "0", "no":
			return false, nil
		default:
			return nil, fmt.Errorf("%s 不是有效的布尔值 (true/false)", input)
		}
	default:
		return nil, fmt.Errorf("未知参数类型")
	}
}

// getTypeName 获取类型名称（使用配置）
func (p *ChatbarMenu) getTypeName(argType ArgType) string {
	typeKey := ""
	switch argType {
	case ArgTypeString:
		typeKey = "string"
	case ArgTypeInt:
		typeKey = "int"
	case ArgTypeFloat:
		typeKey = "float"
	case ArgTypeBool:
		typeKey = "bool"
	default:
		return "未知"
	}

	if name, ok := p.config.ArgumentHints.TypeNames[typeKey]; ok {
		return name
	}
	return typeKey
}

// showHelp 显示帮助菜单
func (p *ChatbarMenu) showHelp(player string, args []interface{}) error {
	// 安全的类型转换
	page := 1
	if len(args) > 0 {
		switch v := args[0].(type) {
		case int:
			page = v
		case int64:
			page = int(v)
		case int32:
			page = int(v)
		case float64:
			page = int(v)
		default:
			p.ctx.LogWarning("help 参数类型错误: %T", args[0])
		}
	}

	if page < 1 {
		page = 1
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	// 检查玩家是否为 OP
	isOp := p.isPlayerOp(player)

	// 收集所有唯一命令
	uniqueCmds := make(map[*MenuCommand]bool)
	for _, cmd := range p.commands {
		uniqueCmds[cmd] = true
	}

	// 转换为列表，过滤掉非 OP 玩家无权限的命令
	cmdList := make([]*MenuCommand, 0, len(uniqueCmds))
	for cmd := range uniqueCmds {
		if cmd.OpOnly && !isOp {
			// 跳过 OP 命令（非 OP 玩家不可见）
			continue
		}
		cmdList = append(cmdList, cmd)
	}

	// 分页
	totalPages := (len(cmdList) + p.config.PageSize - 1) / p.config.PageSize
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * p.config.PageSize
	end := start + p.config.PageSize
	if end > len(cmdList) {
		end = len(cmdList)
	}

	// 根据配置选择菜单样式
	if p.config.EnableNumberedMenu {
		p.showNumberedMenu(player, cmdList[start:end], page, totalPages)
	} else {
		p.showDefaultMenu(player, cmdList[start:end], page, totalPages)
	}

	return nil
}

// showDefaultMenu 显示默认样式菜单
func (p *ChatbarMenu) showDefaultMenu(player string, cmdList []*MenuCommand, page, totalPages int) {
	style := p.config.DefaultMenuStyle

	// 显示头部
	header := p.replaceVars(style.Header, map[string]string{
		"{page}":       fmt.Sprintf("%d", page),
		"{total_page}": fmt.Sprintf("%d", totalPages),
	})
	p.sendMessage(player, header)

	// 显示命令列表
	for _, cmd := range cmdList {
		triggers := strings.Join(cmd.Triggers, "/")

		// 构建参数提示
		argHints := ""
		for _, hint := range cmd.ArgHints {
			if hint.DefaultValue != nil {
				// 可选参数
				argHints += " " + p.replaceVars(p.config.ArgumentHints.OptionalFormat, map[string]string{
					"{name}":    hint.Name,
					"{default}": fmt.Sprintf("%v", hint.DefaultValue),
				})
			} else {
				// 必填参数
				argHints += " " + p.replaceVars(p.config.ArgumentHints.RequiredFormat, map[string]string{
					"{name}": hint.Name,
					"{type}": p.getTypeName(hint.Type),
				})
			}
		}

		opTag := ""
		if cmd.OpOnly {
			opTag = style.OpTag
		}

		// 格式化命令行
		cmdLine := p.replaceVars(style.CommandFormat, map[string]string{
			"{prefix}":   p.config.Prefix,
			"{triggers}": triggers,
			"{args}":     argHints,
			"{usage}":    cmd.Usage,
			"{op_tag}":   opTag,
		})
		p.sendMessage(player, cmdLine)
	}

	// 显示页脚
	if totalPages > 1 {
		footer := p.replaceVars(style.Footer, map[string]string{
			"{prefix}": p.config.Prefix,
		})
		p.sendMessage(player, footer)
	}
}

// showNumberedMenu 显示序号式菜单
func (p *ChatbarMenu) showNumberedMenu(player string, cmdList []*MenuCommand, page, totalPages int) {
	style := p.config.NumberedMenuStyle

	// 显示头部
	p.sendMessage(player, style.Header)

	// 检查玩家状态
	isOp := p.isPlayerOp(player)
	isCreative := p.isPlayerCreative(player)

	// 显示状态行
	opStatus := style.OpStatus.NotOp
	if isOp {
		opStatus = style.OpStatus.IsOp
	}

	creativeStatus := style.CreativeStatus.NotCreative
	if isCreative {
		creativeStatus = style.CreativeStatus.IsCreative
	}

	statusLine := p.replaceVars(style.StatusLine, map[string]string{
		"{op_status}":       opStatus,
		"{creative_status}": creativeStatus,
	})
	p.sendMessage(player, statusLine)

	// 显示命令列表
	for i, cmd := range cmdList {
		index := (page-1)*p.config.PageSize + i + 1
		triggers := strings.Join(cmd.Triggers, "/")

		cmdLine := p.replaceVars(style.CommandFormat, map[string]string{
			"{index}":    fmt.Sprintf("%d", index),
			"{triggers}": triggers,
			"{usage}":    cmd.Usage,
		})
		p.sendMessage(player, cmdLine)
	}

	// 显示使用提示
	p.sendMessage(player, style.UsageHint)

	// 显示页脚
	p.sendMessage(player, style.Footer)
}

// sendMessage 发送消息给玩家
func (p *ChatbarMenu) sendMessage(player, message string) {
	gu := p.ctx.GameUtils()
	if gu != nil {
		err := gu.SayTo(player, message)
		if err != nil {
			p.ctx.LogError("SayTo 失败: %v", err)
		}
	} else {
		p.ctx.LogError("GameUtils 为 nil")
	}
}

// getAllCommands 获取所有命令列表（不过滤权限）
func (p *ChatbarMenu) getAllCommands() []*MenuCommand {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// 收集所有唯一命令
	uniqueCmds := make(map[*MenuCommand]bool)
	for _, cmd := range p.commands {
		uniqueCmds[cmd] = true
	}

	// 转换为列表
	cmdList := make([]*MenuCommand, 0, len(uniqueCmds))
	for cmd := range uniqueCmds {
		cmdList = append(cmdList, cmd)
	}

	return cmdList
}

// executeCommand 执行命令（提供触发器和参数）
func (p *ChatbarMenu) executeCommand(player, trigger string, args []string) {
	// 查找命令
	p.mu.RLock()
	cmd, exists := p.commands[trigger]
	p.mu.RUnlock()

	if !exists {
		p.sendMessage(player, "§c命令不存在")
		return
	}

	// 权限检查
	if cmd.OpOnly {
		if !p.isPlayerOp(player) {
			p.sendMessage(player, p.config.ErrorMessages.PermissionDenied)
			p.ctx.LogWarning("%s 无权限使用 OP 命令: %s", player, trigger)
			return
		}
	}

	// 解析参数
	parsedArgs, err := p.parseArgs(player, cmd, args)
	if err != nil {
		p.sendMessage(player, "§c"+err.Error())
		return
	}

	// 执行命令
	handlerErr := cmd.Handler(player, parsedArgs)
	if handlerErr != nil {
		errorMsg := p.replaceVars(p.config.ErrorMessages.CommandFailed, map[string]string{
			"{error}": handlerErr.Error(),
		})
		p.sendMessage(player, errorMsg)
		p.ctx.LogError("命令 %s 执行失败: %v", trigger, handlerErr)
	}
}

// isPlayerOp 检查玩家是否为 OP
func (p *ChatbarMenu) isPlayerOp(player string) bool {
	// 暂时返回 false，跳过 OP 检查以避免 reflect 错误
	return false
}

// isPlayerCreative 检查玩家是否为创造模式
func (p *ChatbarMenu) isPlayerCreative(player string) bool {
	// 暂时返回 false，跳过创造模式检查以避免 reflect 错误
	return false
}

// showNumberedMenuInteractive 显示交互式序号菜单（ToolDelta 样式）
func (p *ChatbarMenu) showNumberedMenuInteractive(player string, args []interface{}) error {
	// 获取所有命令
	allCommands := p.getAllCommands()
	if len(allCommands) == 0 {
		p.sendMessage(player, "§c目前菜单内一项命令都没有哦？！")
		return nil
	}

	// 计算总页数
	totalPages := (len(allCommands) + p.config.PageSize - 1) / p.config.PageSize
	currentPage := 0

	// 获取玩家状态
	isOp := p.isPlayerOp(player)
	isCreative := p.isPlayerCreative(player)
	isMember := true // 暂时默认为成员

	style := p.config.NumberedMenuStyle

	// 主循环：显示菜单并等待输入
	for {
		// 计算当前页的命令范围
		start := currentPage * p.config.PageSize
		end := start + p.config.PageSize
		if end > len(allCommands) {
			end = len(allCommands)
		}
		currentPageCommands := allCommands[start:end]

		// 显示头部（带权限状态）
		opStatus := style.OpStatus.NotOp
		if isOp {
			opStatus = style.OpStatus.IsOp
		}

		creativeStatus := style.CreativeStatus.NotCreative
		if isCreative {
			creativeStatus = style.CreativeStatus.IsCreative
		}

		memberStatus := style.MemberStatus.NotMember
		if isMember {
			memberStatus = style.MemberStatus.IsMember
		}

		header := p.replaceVars(style.Header, map[string]string{
			"{op_status}":       opStatus,
			"{creative_status}": creativeStatus,
			"{member_status}":   memberStatus,
		})
		p.sendMessage(player, header)

		// 显示当前页命令列表
		for i, cmd := range currentPageCommands {
			globalIndex := start + i + 1
			triggers := strings.Join(cmd.Triggers, "/")

			// 构建参数提示
			argHints := ""
			for _, hint := range cmd.ArgHints {
				if hint.DefaultValue != nil {
					argHints += " " + p.replaceVars(p.config.ArgumentHints.OptionalFormat, map[string]string{
						"{name}":    hint.Name,
						"{default}": fmt.Sprintf("%v", hint.DefaultValue),
					})
				} else {
					argHints += " " + p.replaceVars(p.config.ArgumentHints.RequiredFormat, map[string]string{
						"{name}": hint.Name,
						"{type}": p.getTypeName(hint.Type),
					})
				}
			}

			cmdLine := p.replaceVars(style.CommandFormat, map[string]string{
				"{index}":    fmt.Sprintf("%d", globalIndex),
				"{triggers}": triggers,
				"{args}":     argHints,
				"{usage}":    cmd.Usage,
			})
			p.sendMessage(player, cmdLine)
		}

		// 显示页脚
		footer := p.replaceVars(style.Footer, map[string]string{
			"{page}":       fmt.Sprintf("%d", currentPage+1),
			"{total_page}": fmt.Sprintf("%d", totalPages),
			"{prefix}":     p.config.Prefix,
		})
		p.sendMessage(player, footer)

		// 内循环：等待用户输入
		for {
			// 等待玩家输入（300 秒超时）
			timeout := 300 * time.Second
			input, err := p.ctx.WaitMessage(player, timeout)
			if err != nil {
				p.sendMessage(player, "§c看起来你太久没有选择一项菜单项.. 已退出")
				return nil
			}

			input = strings.TrimSpace(input)

			// 处理退出命令
			if input == "q" || input == "退出" {
				p.sendMessage(player, style.ExitHint)
				return nil
			}

			// 处理翻页命令
			if input == "+" {
				if currentPage < totalPages-1 {
					currentPage++
					break // 跳出内循环，重新显示菜单
				} else {
					p.sendMessage(player, "§c已经是最后一页了")
					continue
				}
			}

			if input == "-" {
				if currentPage > 0 {
					currentPage--
					break // 跳出内循环，重新显示菜单
				} else {
					p.sendMessage(player, "§c已经是第一页了")
					continue
				}
			}

			// 处理数字输入（执行命令）
			index, err := strconv.Atoi(input)
			if err != nil || index < 1 || index > len(allCommands) {
				p.sendMessage(player, fmt.Sprintf("§c请输入 1 ~ %d 范围内的序号，或输入 +/- 翻页，q 退出", len(allCommands)))
				continue
			}

			// 执行选中的命令
			selectedCmd := allCommands[index-1]

			// 检查权限
			if selectedCmd.OpOnly && !isOp {
				p.sendMessage(player, "§c你无权使用该功能")
				continue
			}

			// 执行命令（不带参数）
			p.sendMessage(player, style.ExitHint) // 退出菜单
			p.ctx.LogInfo("玩家 %s 选择了序号 %d，触发器：%v", player, index, selectedCmd.Triggers[0])

			// 使用第一个触发器执行命令
			trigger := selectedCmd.Triggers[0]
			p.executeCommand(player, trigger, []string{})
			return nil
		}
	}
}

// NewPlugin 传统插件入口
func NewPlugin() sdk.Plugin {
	return &ChatbarMenu{}
}

// main 跨平台插件入口
func main() {
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: sdk.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"plugin": &sdk.PluginGRPC{Impl: &ChatbarMenu{}},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
