# Fetching Event Data
In this tutorial, we will learn how to fetch event data using the Bestdori API. The Bestdori API provides a convenient way to access event information for the game BanG Dream! Girls Band Party.
>[!IMPORTANT]
> During this tutorial, we assume that you have already read the [Getting Started](getting_started.md) tutorial and have set up your Go environment.

## Get an Event map
Bestdori API provides a list of all events in the game. You can fetch this list using the `InitEvents` method.

```go
eventsMap, err := client.InitEvents(context.TODO())
if err != nil {
    panic(err)
}
```

Now you have a map of all events, here's how you can access a specific event by its ID:

```go
event, err := eventsMap.GetEvent("311") // Replace "311" with the desired event ID
if err != nil {
    panic(err)
}
if !event.IsAvailable(api.RegionEN) {
    panic("Event is not available")
} 
fmt.Println("Event Name: ", event.GetEventName(api.RegionEN)) // "Event Name: At the Crossroads, Two Stars Smile
if !event.IsAvailable(api.RegionJP) {
    panic("Event is not available")
}
fmt.Println("Event Name: ", event.GetEventName(api.RegionJP)) // "Event Name: 交差点で、ふたつの星が笑う"
```

## Get Detailed Event Information
But you may find that the information is not enough, and you want to get more details about the event. You can use the `GetEvent` method from the client to fetch detailed information about a specific event.

```go
eventDetails, err := client.GetEvent(context.TODO(), "311") // Replace "311" with the desired event ID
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

## Cutoff Prediction
For power players, it is important to know the cutoff for events. The Bestdori API provides a method to predict the cutoff for an event based on the current data.

```go
eventRate, err := eventDetails.GetRates(context.TODO(), api.RegionCN, 50)
if err != nil {
    panic(err)
}
actualCutoff, predictedCutoff, err := eventRate.GetPredictCutoff(context.TODO(), eventDetails)
if err != nil {
    panic(err)
}
// actualCutoff is the actual cutoff for the event
// predictedCutoff is the predicted cutoff for the event
```

## Event Lineups and Song Scores

Call `profile.GetEventPlan(ctx, eventID, songID, opts)` on a sanitized profile. With a song ID, it filters by the event attribute, keeps up to 50 distinct five-character lineups by band power (with the best owned item setup per lineup), and uses `EstimateScore` to shortlist up to 10 for `ExactScore`. Both stages try every center and rank by expected score, then maximum all-Perfect score. `plan.Ranking` contains the finalists, `plan.Team` mirrors the winner, and its first entry is the center. With an empty song ID, the original event-bonus selection is unchanged and no ranking is returned.

`api.EventLiveOpts{}` defaults to Expert, 100% Perfect, and solo play. Set `Difficulty` or pass a pointer to a rate in `[0, 1]` through `PerfectRate` to override those defaults. For `api.LiveCoop`, specify four teammate center skills via `Team` (skill ID and one-based level, or `ResolvedSkill`); `LastSkill` selects the Encore skill (`0` for self, `1`–`4` for teammates). Coop enables Fever and predicts personal score using your own band power, not `AvgPower` or `RoomType`. Teammate lineup conditions apply only if supplied in an already resolved skill.

The model assumes full combo, only Perfect and Great judgments, and fixed life of 1000. Unmodeled skill effects are listed in each result. Exact scoring is limited to the shortlisted teams and modeled rules; it does not guarantee a global score optimum or predict event points.

## Summary
In this tutorial, we learned how to fetch event data using the Bestdori API. We covered how to get a list of events, access specific event details, and retrieve information about the characters involved in the event. We also learned how to predict the cutoff for an event based on the current data. With this knowledge, you can now explore the Bestdori API further and integrate event data into your applications.