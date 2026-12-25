# 实验性功能

本文档概述了本程序库所提供的实验性功能。这些功能不保证稳定或准确，且在未来的版本中可能会有所变动。使用这些功能需自行承担风险。

>[!WARNING]
> 请谨慎使用这些功能，因为它们可能包含未完成或不稳定的代码。

## 组队助手

组队助手是一项实验性功能，旨在针对特定的活动歌曲、难度及活动本身，找出最理想的队伍配置。它会遍历可用单元的各种组合，以实现得分最大化。

```go
client, err := bestdoriapi.NewClientWithLogin(ctx, &http.Client{}, "username", "password")
if err != nil {
    log.Fatal(err)
}
profiles, err := client.GetUserProfiles(ctx) // 如果未登录，将返回 api.ErrLoginRequired 错误
if err != nil {
    log.Fatal(err)
}
profile := profiles[0].Sanitize() // 使用第一个配置文件
eventPlanner, err := profile.GetEventPlan(ctx, "311", "306", api.EventLiveOpts{})
if err != nil {
    log.Fatal(err)
}
```

>[!IMPORTANT]
> 此功能需要使用具有有效凭证的客户端，以访问用户所拥有的卡牌。请确保在使用此功能之前对客户端进行身份验证。使用 `NewClientWithLogin` 方法创建带有登录凭证的客户端。

## 歌曲最佳化

歌曲最佳化是一项实验性功能，旨在针对特定的歌曲、队伍及优化器选项，寻求可能达到的最高得分。它会通过尝试各种音符判定偏移量与技能触发顺序的组合，以实现得分最大化。


```go
// 此示例将继续使用前一个示例中已验证的客户端和用户配置文件。
eventSongTeam := eventPlanner.Team[0] // 使用组队助手中的第一个队伍
var optimizerOpts api.OptimizerOpts
opts.SkillOrderOpts.SkillOrderSpecific = true
opts.SkillOrderOpts.SkillOrdering = [6]int{0, 1, 2, 3, 4, 0}
optimizationResult, err := profile.OptimizeSong(ctx, api.RegionJP, "306", api.DifficultyExpert, &optimizerOpts)
if err != nil {
    log.Fatal(err)
}
```