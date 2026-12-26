# Tutorials for Bestdori

This directory contains tutorials for using the Bestdori API.

[简体中文](README_zh.md)

## Index
- [Getting Started](getting_started.md)
- [Fetching Card Data](fetching_card_data.md)
- [Fetching Song Data](fetching_song_data.md)
- [Fetching Event Data](fetching_event_data.md)
- [Fetching Gacha Data](fetching_gacha_data.md)
- [Advanced Usage](advanced_usage.md)
- [Experimental Features](experimental.md)

## Login or not?
Some API endpoints require the user to be logged in, if you attempt access these APIs without being logged in, you will receive an ErrLoginRequired error.  
Every API that requires login will be noted in the documentation.  
You can always check if you are logged in by calling the `IsLoggedIn()` method on the API client.

## Still Confused?
If you're still confused after reading the tutorials, feel free to reach out to us on our [GitHub Issues page](https://github.com/libost/bestdori-api-go/issues). We are happy to help you with any reasonable questions or concerns you may have.

>[!IMPORTANT]
>This project is maintained by volunteers, and we may not be able to respond to all issues in a timely manner. We are not affiliated with the official BanG Dream! Girls Band Party game or the website [Bestdori](https://bestdori.com) or their developers. Please use this API responsibly and respect the website's terms of service.