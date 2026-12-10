# 获取活动数据
在本教程中，我们将学习如何使用 Bestdori API 获取活动数据。Bestdori API 提供了一种方便的方式来访问 BanG Dream! Girls Band Party 游戏的活动信息。
>[!IMPORTANT]
> 在本教程中，我们假设您已经阅读了 [入门](getting_started.md) 教程，并且已经设置好了 Go 环境。

## 获取活动列表
Bestdori API 提供了游戏中所有活动的列表。您可以使用 `InitEvents` 方法来获取此列表。

```go
eventsMap, err := client.InitEvents(context.TODO())
if err != nil {
    panic(err)
}
```

现在您已经拥有了所有活动的映射，以下是如何通过活动 ID 访问特定活动的方法：

```go
event, err := eventsMap.GetEvent("311") // 将 "311" 替换为所需的活动 ID
if err != nil {
    panic(err)
}
if !event.IsAvailable(api.RegionEN) {
    panic("Event is not available")
} 
// 总是检查活动是否在您想要访问的地区可用，然后再获取其详细信息。
fmt.Println("Event Name: ", event.GetEventName(api.RegionEN)) // "Event Name: At the Crossroads, Two Stars Smile
if !event.IsAvailable(api.RegionJP) {
    panic("Event is not available")
}
fmt.Println("Event Name: ", event.GetEventName(api.RegionJP)) // "Event Name: 交差点で、ふたつの星が笑う"
```

## 获取详细的活动信息
但您可能会发现这些信息还不够，想要获取更多关于活动的详细信息。您可以使用client的 `GetEvent` 方法来获取特定活动的详细信息。

```go
eventDetails, err := client.GetEvent(context.TODO(), "311") // 将 "311" 替换为所需的活动 ID
if err != nil {
    panic(err)
}
eventChars := eventDetails.GetEventCharacters()
if len(eventChars) == 0 {
    panic("No characters found for this event")
}
for _, char := range eventChars {
    character, err := char.GetCharacter(context.TODO())
    if err != nil {
        panic(err)
    }
    fmt.Println("Character Name: ", character.GetCharacterName(api.RegionEN))
} 
/* 
"Character Name: Aya Maruyama" 
"Character Name: Hina Hikawa"
"Character Name: Yukina Minato"
"Character Name: Sayo Hikawa"
"Character Name: Lisa Imai"
*/
```

## 档线预测
对于高水平玩家来说，了解活动的档线是非常重要的。Bestdori API 提供了一种方法，可以根据当前数据预测活动的档线。

```go
eventRate, err := eventDetails.GetRates(context.TODO(), api.RegionCN, 50)
if err != nil {
    panic(err)
}
actualCutoff, predictedCutoff, err := eventRate.GetPredictCutoff(context.TODO(), eventDetails)
if err != nil {
    panic(err)
}
// actualCutoff 是活动的实际档线
// predictedCutoff 是根据当前数据预测的档线
```

## 活动组队与歌曲排名

从 `Profile.Sanitize()` 获得 `profile` 后，可以用指定谱面预测个人得分：

```go
perfectRate := 0.95
plan, err := profile.GetEventPlan(ctx, eventID, songID, api.EventLiveOpts{
    Difficulty:  api.DifficultyExpert,
    PerfectRate: &perfectRate,
})
if err != nil {
    return err
}
for _, row := range plan.Ranking {
    fmt.Println(row.Team, row.AverageScore, row.MaxAPScore)
}
```

传入 `songID` 时，仍按活动属性过滤卡池，且每队必须有五名不同角色。每个卡组仅保留综合力最高的自有道具配置；取综合力前 50 个卡组粗算，只对粗算前 10 个进行逐音符精算。粗算和精算都比较五种队长选择，并按期望平均分、最高 AP 分依次排序。顶层队伍对应榜首，`Team[0]` 为队长。传空 `songID` 时，仍按活动加成、综合力选队，不返回榜单。

- 默认是自由演出、Expert、100% Perfect。设置 `LiveType: api.LiveCoop` 会启用 Fever，需在 `Team` 中指定四位队友的技能：提供 Bestdori 技能 ID `Skill` 和从 1 开始的 `Level`，或直接提供已解析的 `ResolvedSkill`。仅提供 ID 时不会应用队友的卡组条件加成。`LastSkill` 为 `0` 时 Encore 由自己发动，`1`–`4` 对应队友。协力个人分用自身综合力，`AvgPower` 和 `RoomType` 不参与计分。
- 模型假设全连，只模拟 Perfect 和 Great；血线固定为 1000。逐 Perfect 增幅、部分技能对 Great 的扣分等未建模效果会列在 `UnmodeledSkillEffects` 中。精算只针对入围卡组和已建模规则，不保证找到全卡池最高分，也不预测活动点数。

## 总结
在本教程中，我们学习了如何使用 Bestdori API 获取活动数据。我们介绍了如何获取活动列表、访问特定活动的详细信息，以及如何预测活动的档线。通过这些知识，您现在可以进一步探索 Bestdori API 中可用的活动数据，并将其集成到您的应用程序中。