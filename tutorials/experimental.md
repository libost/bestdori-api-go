# Experimental Features

This document outlines experimental features provided by this library. These features are not guaranteed to be stable or accurate and may change in future releases. Use them at your own risk.

>[!WARNING]
> Please use these features with caution, as they may contain unfinished or unstable code.

## Event Planner

The Event Planner is an experimental feature that attempts to find the best possible team for a given event song , its difficulty and an event. It searches through various combinations of available units to maximize the score.  

```go
client, err := bestdoriapi.NewClientWithLogin(ctx, &http.Client{}, "username", "password")
if err != nil {
    log.Fatal(err)
}
profiles, err := client.GetUserProfiles(ctx) // If not logged in, this will return an api.ErrLoginRequired error
if err != nil {
    log.Fatal(err)
}
profile := profiles[0].Sanitize() // Use the first profile for this example
eventPlanner, err := profile.GetEventPlan(ctx, "311", "306", api.EventLiveOpts{})
if err != nil {
    log.Fatal(err)
}
```


>[!IMPORTANT]
> This feature requires a client with a valid credential to access the possessed cards of the user. Make sure to authenticate your client before using this feature. Use `NewClientWithLogin` to create a client with login credentials. 


## Song Optimizer

The Song Optimizer is an experimental feature that attempts to find the best possible score for a given song, team, and set of optimizer options. It searches through various combinations of note judgement offsets and skill orders to maximize the score. 

```go
// This example will continue from the previous example where we have an authenticated client and a user profile.
eventSongTeam := eventPlanner.Team[0] // Use the first team from the event planner
var optimizerOpts api.OptimizerOpts
opts.SkillOrderOpts.SkillOrderSpecific = true
opts.SkillOrderOpts.SkillOrdering = [6]int{0, 1, 2, 3, 4, 0}
optimizationResult, err := profile.OptimizeSong(ctx, api.RegionJP, "306", api.DifficultyExpert, &optimizerOpts)
if err != nil {
    log.Fatal(err)
}
```

