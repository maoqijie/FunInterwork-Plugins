package main

import (
	"fmt"

	"github.com/maoqijie/FIN-plugin/sdk"
)

type ExamplePlugin struct {
	ctx sdk.Context
}

func (p *ExamplePlugin) Init(ctx sdk.Context) error {
	p.ctx = ctx
	fmt.Println("[ExamplePlugin] 插件初始化...")

	// 注册控制台命令
	ctx.RegisterConsoleCommand("example", "示例命令", p.handleExampleCommand)

	// 订阅玩家加入事件
	ctx.SubscribePlayerEvent(sdk.PlayerJoined, p.onPlayerJoined)

	// 订阅 QQ 消息事件
	ctx.SubscribeQQEvent(sdk.QQGroupMessage, p.onQQMessage)

	return nil
}

func (p *ExamplePlugin) Start() error {
	fmt.Println("[ExamplePlugin] 插件启动成功！")
	return nil
}

func (p *ExamplePlugin) Stop() error {
	fmt.Println("[ExamplePlugin] 插件停止")
	return nil
}

func (p *ExamplePlugin) GetInfo() sdk.PluginInfo {
	return sdk.PluginInfo{
		Name:        "example-plugin",
		DisplayName: "示例市场插件",
		Version:     "1.0.0",
		Description: "这是一个演示如何开发插件市场插件的示例",
		Author:      "FunInterwork Team",
	}
}

// 控制台命令处理
func (p *ExamplePlugin) handleExampleCommand(args []string) {
	fmt.Printf("[ExamplePlugin] 收到示例命令，参数: %v\n", args)
	fmt.Println("[ExamplePlugin] 这是一个来自插件市场的示例插件！")

	// 获取当前在线玩家
	if bot := p.ctx.GetBot(); bot != nil {
		playerCount := len(bot.GetPlayerList())
		fmt.Printf("[ExamplePlugin] 当前在线玩家数: %d\n", playerCount)
	}
}

// 玩家加入事件
func (p *ExamplePlugin) onPlayerJoined(event sdk.PlayerEvent) {
	fmt.Printf("[ExamplePlugin] 玩家 %s 加入了游戏！\n", event.PlayerName)

	// 发送欢迎消息到 MC 服务器
	if server := p.ctx.GetServer(); server != nil {
		welcomeMsg := fmt.Sprintf("欢迎 %s 来到服务器！", event.PlayerName)
		server.SendMessage(welcomeMsg)
	}

	// 发送通知到 QQ 群
	if qq := p.ctx.GetQQ(); qq != nil {
		groups := p.ctx.GetInterwork().GetGroups()
		for _, group := range groups {
			msg := fmt.Sprintf("玩家 %s 加入了游戏", event.PlayerName)
			qq.SendGroupMessage(group.GroupID, msg)
		}
	}
}

// QQ 消息事件
func (p *ExamplePlugin) onQQMessage(event sdk.QQEvent) {
	fmt.Printf("[ExamplePlugin] 收到 QQ 消息: %s (来自群 %d)\n", event.Message, event.GroupID)

	// 示例：响应特定命令
	if event.Message == "!状态" {
		if bot := p.ctx.GetBot(); bot != nil {
			playerList := bot.GetPlayerList()
			response := fmt.Sprintf("当前在线玩家数: %d", len(playerList))

			if qq := p.ctx.GetQQ(); qq != nil {
				qq.SendGroupMessage(event.GroupID, response)
			}
		}
	}
}

// 插件导出入口（必须）
func NewPlugin() sdk.Plugin {
	return &ExamplePlugin{}
}
