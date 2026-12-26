# Bestdori API教程
此目录包含了使用 Bestdori API 的教程。

## 目录
- [入门](getting_started_zh.md)
- [获取卡牌数据](fetching_card_data_zh.md)
- [获取歌曲数据](fetching_song_data_zh.md)
- [获取活动数据](fetching_event_data_zh.md)
- [获取抽卡数据](fetching_gacha_data_zh.md)
- [高级用法](advanced_usage_zh.md)
- [实验性功能](experimental_zh.md)

## 关于是否需要登录

本库中的部分 API 需要登录才能使用。 如果您尝试访问这些 API 而没有登录，您将收到一个 `ErrLoginRequired` 错误。  
这些 API 会在文档中明确标注。  
您随时可以使用 `IsLoggedIn()` 方法检查当前客户端是否已登录。

## 仍然困惑？
如果在阅读教程后仍然困惑，请随时在我们的 [GitHub Issues 页面](https://github.com/libost/bestdori-api-go/issues) 提出问题。 我们很乐意帮助您解决任何合理的问题或疑虑。

>[!IMPORTANT]
> 该项目由志愿者维护，我们可能无法及时回复所有问题。 我们与官方 BanG Dream！Girls Band Party 游戏或网站 [Bestdori](https://bestdori.com) 或其开发人员无关。 请负责任地使用此 API，并遵守网站的服务条款。