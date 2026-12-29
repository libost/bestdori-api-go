# Bestdori API for Go
[![Go Reference](https://pkg.go.dev/badge/github.com/libost/bestdori-api-go.svg)](https://pkg.go.dev/github.com/libost/bestdori-api-go)
[![Go Version](https://img.shields.io/badge/Go-1.27-blue.svg)](go.mod)
![GitHub Tag](https://img.shields.io/github/v/tag/libost/bestdori-api-go)


A Go library for interacting with the Bestdori API.

[简体中文](README_zh.md)

>[!IMPORTANT]
> This is a work in progress and not yet ready for production use.

>[!IMPORTANT]
> This library is not affiliated with the official Bestdori API or its developers. Use at your own risk, as the API may change without notice and this library may not be updated accordingly.

## Usage

- Import the package:

```go
go get github.com/libost/bestdori-api-go
```

## Example
>[!NOTE]
> See the [example](example) directory for more usage examples.  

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

## Features

- Zero dependencies, only the standard library is used.
- Easy to use and well-documented.
- More than an API wrapper, it provides additional features such as [event cutoff prediction](tutorials/fetching_event_data.md#Cutoff-Prediction), [gacha emulation](tutorials/fetching_gacha_data.md#Gacha-Emulation), and more.

## Supported API Endpoints
- Cards: Full support.
- Costumes: Full support. Except Live2D Display. Supports packaging Live2D models into tar packages for external application use.
- Events: Full support, including cutoff prediction.
- Gacha: Full support, including gacha emulation.
- Login Bonus: Full support.
- Community: Partial support. Only supports viewing and fetching posts. Creating and liking posts is experimental and may not work as expected.
- Skills: Full support.
- Songs: Full support, including metadata.
- Missions: Full support.
- Comics: Full support.
- Team Builder: Partial support. Currently marked as experimental.
- Song Optimizer: Partial support. Currently marked as experimental.
- Dynamics: Full support, including fetching events, gacha, songs and login bonus data.
- Leaderboard: No support. Work in progress.
- Games: No support. We will NOT be supporting this endpoint due to potential legal risks.

## Tutorials

Have no idea where to start? Check out the [tutorials](tutorials) directory for step-by-step guides on how to use the Bestdori API.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgements

This project contains an algorithm ported from [Tsugu BangDream Bot](https://github.com/Yamamoto-2/tsugu-bangdream-bot).
See the [NOTICE](NOTICE) file for details.