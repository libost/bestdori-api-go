# Bestdori API for Go
[![Go Reference](https://pkg.go.dev/badge/github.com/libost/bestdori-api-go.svg)](https://pkg.go.dev/github.com/libost/bestdori-api-go)
[![Go Version](https://img.shields.io/badge/Go-1.27-blue.svg)](go.mod)
![GitHub Tag](https://img.shields.io/github/v/tag/libost/bestdori-api-go)

一个用于与 Bestdori API 交互的 Go 库。

>[!IMPORTANT]
> 此库仍在开发中，尚未准备好用于生产环境。

>[!IMPORTANT]
> 此库与官方 Bestdori API 或其开发者无关。请自行承担使用风险，因为 API 可能会在没有通知的情况下更改，而此库可能不会相应更新。

## 使用方法
- 导入包：

```go
go get github.com/libost/bestdori-api-go
```

## 示例
>[!NOTE]
> 更多使用示例请参见 [example](example) 目录。

```go
package main

import (
	"context"
	"fmt"

	bestdoriapi "github.com/libost/bestdori-api-go"
	"github.com/libost/bestdori-api-go/api"
)

func main() {
	client := bestdoriapi.NewClient(nil)

	card, err := client.GetCard(context.TODO(), "947")
	if err != nil {
		panic(err)
	}
	if !card.IsAvailable(api.RegionCN) {
		fmt.Println("Card is not available in CN region")
		return
	}
	fmt.Println("Card is available in CN region")
	fmt.Println(card.GetCardName(api.RegionCN))
}
```

## 特性
- 零依赖，仅使用标准库。
- 易于使用且文档齐全。
- 不仅仅是一个 API 包装器，它还提供了额外的功能，例如 [活动分数线预测](tutorials/fetching_event_data_zh.md#档线预测)、[抽卡模拟](tutorials/fetching_gacha_data_zh.md#模拟抽卡) 等。

## 支持的 API 端点
- 卡牌：完全支持。
- 服装：完全支持。不包括 Live2D 显示，但支持将Live2D模型打包为外部应用可用的tar包。
- 活动：完全支持，包括分数线预测。
- 抽卡：完全支持，包括抽卡模拟。
- 登录奖励：完全支持。
- 社区：部分支持。仅支持查看和获取帖子。创建和点赞帖子是实验性的，可能无法正常工作。
- 技能：完全支持。
- 歌曲：完全支持，包括元数据。
- 任务：完全支持。
- 漫画：完全支持。
- 队伍构建器：部分支持。目前标记为实验性。
- 歌曲优化器：部分支持。目前标记为实验性。
- 动态数据：完全支持，包括获取活动、抽卡、歌曲和登录奖励数据。
- 排行榜：不支持。正在进行中。
- 游戏：不支持。由于潜在的法律风险，我们不会支持此端点。

## 教程
不知道如何使用此库？请参阅 [教程](tutorials) 目录中的教程，了解如何获取歌曲、活动、卡牌和抽卡信息，以及如何获取这些内容的详细信息。

## 许可
此项目采用 MIT 许可证 - 有关详细信息，请参阅 [LICENSE](LICENSE) 文件。

## 鸣谢
此项目包含一个移植自 [Tsugu BangDream Bot](https://github.com/Yamamoto-2/tsugu-bangdream-bot) 的算法。
有关详细信息，请参阅 [NOTICE](NOTICE) 。