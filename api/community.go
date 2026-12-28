package api

// This file implements the community-related API endpoints for Bestdori, including fetching user information, post lists, and individual posts. It also provides methods to fetch posts related to specific entities such as characters, cards, songs, comics, events, login bonuses, missions, and gachas.
// However, it does not include methods for posting new content or interacting with existing posts (e.g., liking, commenting). We may implement those features in the future.

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrUnknownLoginErrorCode     = errors.New("unknown login error code")                         // ErrUnknownLoginErrorCode is returned when the login API returns an unknown error code.
	ErrPostListLimitNotPositive  = errors.New("limit must be greater than 0")                     // ErrPostListLimitNotPositive is returned when the limit parameter for the post list API is less than or equal to 0.
	ErrOffsetNegative            = errors.New("offset must be non-negative")                      // ErrOffsetNegative is returned when the offset parameter for the post list API is less than 0.
	ErrInvalidOrder              = errors.New("invalid order, must be 'TIME_DESC' or 'TIME_ASC'") // ErrInvalidOrder is returned when the order parameter for the post list API is not "TIME_DESC" or "TIME_ASC".
	ErrLoginRequiredForFollowing = errors.New("login required for fetching following posts")      // ErrLoginRequiredForFollowing is returned when the user tries to fetch posts from users they are following without being logged in.
	ErrEmptyTagQueryOptions      = errors.New("TagQueryOptions cannot be nil")                    // ErrEmptyTagQueryOptions is returned when the TagQueryOptions parameter for the tag query API is nil.
	ErrEmptyTagQueryType         = errors.New("TagQueryOptions.Type cannot be empty")             // ErrEmptyTagQueryType is returned when the TagQueryOptions.Type field is empty.
)

// MeResponse represents the response for the /me endpoint
type MeResponse struct {
	Result       bool        `json:"result"`
	Username     string      `json:"username,omitempty"`
	Nickname     string      `json:"nickname,omitempty"`
	Titles       []UserTitle `json:"titles,omitempty"`
	Email        string      `json:"email,omitempty"`
	MessageCount int         `json:"messageCount,omitempty"`
	Code         string      `json:"code,omitempty"`
}

// PostListResponse represents the response for the /post/list endpoint
type PostListResponse struct {
	Result bool `json:"result"`
	Count  int  `json:"count"`
	Posts  []struct {
		Id           int    `json:"id"`
		CategoryName string `json:"categoryName"`
		CategoryId   string `json:"categoryId"`
		Title        string `json:"title"`
		Song         struct {
			Type  string `json:"type"`
			Audio string `json:"audio"`
			Cover string `json:"cover"`
		} `json:"song,omitzero"` // Song field is omitted if the post is not related to a song.
		Artist  string     `json:"artist,omitempty"` // Artist field is omitted if the post is not related to a song.
		Diff    Difficulty `json:"diff,omitempty"`   // Diff is corresponding to the difficulty type of the song. Diff field is omitted if the post is not related to a song.
		Level   int        `json:"level,omitempty"`  // Level field is omitted if the post is not related to a song.
		Content []struct {
			Data   string `json:"data,omitempty"`
			Type   string `json:"type"`
			Margin string `json:"margin,omitempty"`
			Target string `json:"target,omitempty"`
		} `json:"content"`
		Time   Timestamp `json:"time"`
		Author struct {
			Username string      `json:"username"`
			Nickname string      `json:"nickname"`
			Titles   []UserTitle `json:"titles"`
		} `json:"author"`
		Likes int       `json:"likes"`
		Liked bool      `json:"liked"`
		Tags  []PostTag `json:"tags"`
	} `json:"posts"`
}

// UserTitle represents a title associated with a user
type UserTitle struct {
	Id     int    `json:"id"`
	Type   string `json:"type"`
	Server int    `json:"server"`
}

// PostTag represents a tag associated with a post
type PostTag struct {
	Type  string `json:"type"`  // Type is the type of the tag, e.g., "character", "card", "costume", "event", "gacha", "song", "logincampaign", "comic", "mission", "relationship" or "text".
	Data  string `json:"data"`  // Data is the data associated with the tag. For type "character", "card", "costume", "event", "gacha", "song", "logincampaign", "comic" or "mission", it is the ID of the entity. For type "relationship", it is string representing the characters(for example, kasumi, tae and arisa in a romantic relationship, the data should be "0_1_2_5", the first number indicates if the relationship is romantic, 0 for yes, 1 for no, the following numbers are the IDs of the characters involved). For type "text", it is the text of the tag.
	Count int    `json:"count"` // Not used for searching, it represents the number of posts that have this tag.
}

// GetMe fetches the current user's account information from the Bestdori API.
//
// This function do NOT mandate the user to be logged in, but if the user is not logged in, the response will not contain any user information.
func (a *Api) GetMe(ctx context.Context) (*MeResponse, error) {
	url := "https://bestdori.com/api/user/me"
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *MeResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetMyInfo fetches the current user's information from the Bestdori API.
//
// This function requires the user to be logged in. If the user is not logged in, it returns an ErrNotLoggedIn error.
func (a *Api) GetMyInfo(ctx context.Context) (*UserQueryResult, error) {
	if err := a.IsLoggedIn(ctx); err != nil {
		return nil, err
	}
	meResp, err := a.GetMe(ctx)
	if err != nil {
		return nil, err
	}
	username := meResp.Username
	return a.GetUser(ctx, username)
}

// PostListOptions defines the options for fetching a list of posts from the Bestdori API.
type PostListOptions struct {
	Search       string    `json:"search,omitempty"`       // Optional: If provided, fetch posts that match this search query. If not provided, fetch all posts.
	Tags         []PostTag `json:"tags,omitempty"`         // Optional: If provided, fetch posts that match these tags. If not provided, fetch all posts.
	CategoryId   string    `json:"categoryId,omitempty"`   // Optional: If provided, fetch posts for this specific category ID. If not provided, fetch posts from all categories.
	CategoryName string    `json:"categoryName,omitempty"` // Optional: If provided, fetch posts for this specific category name. If not provided, fetch posts from all categories.
	Following    bool      `json:"following"`              // Optional: If true, fetch posts from users the logged-in user is following. If false, fetch all posts. To set this option to true, the user must be logged in, otherwise an ErrLoginRequiredForFollowing error will be returned.
	Limit        int       `json:"limit"`                  // Optional: Number of posts to fetch. Default is 20. Must be greater than 0.
	Offset       int       `json:"offset"`                 // Optional: Number of posts to skip. Default is 0. Forward if Order is "TIME_DESC", backward if Order is "TIME_ASC". Must be non-negative.
	Order        string    `json:"order"`                  // Optional: "TIME_DESC" or "TIME_ASC". Default is "TIME_DESC".
	Username     string    `json:"username,omitempty"`     // Optional: If provided, fetch posts for this specific username
}

// GetPostList fetches a list of posts from the Bestdori API based on the provided options.
//
// If the Limit is less than or equal to 0, it returns an ErrPostListLimitNotPositive error.
// If the Offset is less than 0, it returns an ErrOffsetNegative error.
// If the Order is not "TIME_DESC" or "TIME_ASC", while not being empty, it returns an ErrInvalidOrder error.
// If the Following option is true and the client is not logged in, it returns an ErrLoginRequiredForFollowing error.
func (a *Api) GetPostList(ctx context.Context, options *PostListOptions) (*PostListResponse, error) {
	if options == nil {
		options = &PostListOptions{
			Following: false,
			Limit:     20,
			Offset:    0,
			Order:     "TIME_DESC",
		}
	} else {
		if options.Order != "TIME_DESC" && options.Order != "TIME_ASC" {
			if options.Order == "" {
				options.Order = "TIME_DESC"
			} else {
				return nil, ErrInvalidOrder
			}
		}
		if options.Limit <= 0 {
			return nil, ErrPostListLimitNotPositive
		}
		if options.Offset < 0 {
			return nil, ErrOffsetNegative
		}
		if options.Following {
			if err := a.IsLoggedIn(ctx); err != nil {
				return nil, ErrLoginRequiredForFollowing
			}
		}
	}
	data, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	url := "https://bestdori.com/api/post/list"
	resp, err := a.do(ctx, http.MethodPost, url, "", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *PostListResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch post list, result field is false, possibly due to invalid options or server error")
	}
	return result, nil
}

// PostResponse represents the response for the /post endpoint for a specific post.
type PostResponse struct {
	api    *Api
	Result bool `json:"result"`
	Post   struct {
		CategoryName string `json:"categoryName"`
		CategoryId   string `json:"categoryId"`
		Title        string `json:"title"`
		Content      []struct {
			Data   string `json:"data,omitempty"`
			Type   string `json:"type"`
			Margin string `json:"margin,omitempty"`
			Target string `json:"target,omitempty"`
		} `json:"content"`
		Time   Timestamp `json:"time"`
		Author struct {
			Username string      `json:"username"`
			Nickname string      `json:"nickname"`
			Titles   []UserTitle `json:"titles"`
		} `json:"author"`
		Likes int       `json:"likes"`
		Liked bool      `json:"liked"`
		Tags  []PostTag `json:"tags"`
	} `json:"post,omitzero"` // Field is omitted if the query type is "basic".
	Title  string `json:"title,omitempty"` // Field is omitted if the query type is "details".
	Author struct {
		Username string      `json:"username,omitempty"`
		Nickname string      `json:"nickname,omitempty"`
		Titles   []UserTitle `json:"titles,omitempty"`
	} `json:"author,omitzero"` // Field is omitted if the query type is "details".
}

// QueryType defines the type of query for fetching a post.
type QueryType string

const (
	QueryTypeBasic   QueryType = "basic"   // Fetches basic information about the post.
	QueryTypeDetails QueryType = "details" // Fetches detailed information about the post, including content and author details.
)

func (q QueryType) String() string {
	return string(q)
}

// GetPost fetches a post from the Bestdori API based on the provided post ID and query type.
func (a *Api) GetPost(ctx context.Context, postId int, queryType QueryType) (*PostResponse, error) {
	url := "https://bestdori.com/api/post/" + queryType.String() + "?id=" + strconv.Itoa(postId)
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *PostResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch post, post may not exist or query type is invalid")
	}
	result.api = a
	return result, nil
}

// GetCustomEmojiUrl returns the URL for a custom emoji image based on the provided emoji name.
//
// The emoji file is in PNG format.
//
// If the emoji does not exist, it returns an empty string.
//
// Check EmojiList for a list of valid emoji names.
func (a *Api) GetCustomEmojiUrl(ctx context.Context, emoji string) string {
	return getCustomEmojiUrl(ctx, a, emoji)
}

func getCustomEmojiUrl(ctx context.Context, api *Api, emoji string) string {
	if !slices.Contains(EmojiList, emoji) {
		return ""
	}
	url := "https://bestdori.com/res/emoji/" + emoji + ".png"
	if !isValidPNG(ctx, api, url) {
		return ""
	}
	return url
}

// GetCustomEmoji fetches the custom emoji image from the Bestdori API based on the provided emoji name.
//
// If the emoji does not exist, it returns an error.
//
// Check EmojiList for a list of valid emoji names.
func (a *Api) GetCustomEmoji(ctx context.Context, emoji string) ([]byte, error) {
	url := a.GetCustomEmojiUrl(ctx, emoji)
	if url == "" {
		return nil, errors.New("emoji does not exist")
	}
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// EntityPostListOptions defines the options for fetching a list of posts for a specific entity (e.g., character) from the Bestdori API.
type EntityPostListOptions struct {
	Limit  int    // Optional: Number of posts to fetch. Default is 10. Must be greater than 0.
	Offset int    // Optional: Number of posts to skip. Default is 0. Forward if Order is "desc", backward if Order is "asc". Must be non-negative.
	Order  string // Optional: "TIME_DESC" or "TIME_ASC". Default is "TIME_ASC".
}

// entityPostListOptionsInternal is an internal struct used for marshaling the options for fetching a list of posts for a specific entity.
type entityPostListOptionsInternal struct {
	CategoryId   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Limit        int    `json:"limit"`
	Offset       int    `json:"offset"`
	Order        string `json:"order"`
}

func getEntityPostList(ctx context.Context, api *Api, entityId string, entityName string, opts *EntityPostListOptions) (*PostListResponse, error) {
	if opts == nil {
		opts = &EntityPostListOptions{
			Limit:  10,
			Offset: 0,
			Order:  "TIME_ASC",
		}
	} else {
		if opts.Limit <= 0 {
			return nil, ErrPostListLimitNotPositive
		}
		if opts.Offset < 0 {
			return nil, ErrOffsetNegative
		}
		if opts.Order != "TIME_DESC" && opts.Order != "TIME_ASC" {
			if opts.Order == "" {
				opts.Order = "TIME_ASC"
			} else {
				return nil, ErrInvalidOrder
			}
		}
	}
	internalOpts := entityPostListOptionsInternal{
		CategoryId:   entityId,
		CategoryName: entityName,
		Limit:        opts.Limit,
		Offset:       opts.Offset,
		Order:        opts.Order,
	}
	data, err := json.Marshal(internalOpts)
	if err != nil {
		return nil, err
	}
	url := "https://bestdori.com/api/post/list"
	resp, err := api.do(ctx, http.MethodPost, url, "", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *PostListResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPostList fetches a list of posts for the character from the Bestdori API based on the provided options.
func (ch *Character) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, ch.api, ch.id, "CHARACTER_COMMENT", opts)
}

// GetPostList fetches a list of posts for the characters from the Bestdori API based on the provided options.
func (ch *Characters) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, ch.api, ch.id, "CHARACTER_COMMENT", opts)
}

// GetPostList fetches a list of posts for the card from the Bestdori API based on the provided options.
func (c *Card) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, c.api, c.id, "CARD_COMMENT", opts)
}

// GetPostList fetches a list of posts for the cards from the Bestdori API based on the provided options.
func (c *Cards) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, c.api, c.id, "CARD_COMMENT", opts)
}

// GetPostList fetches a list of posts for the song from the Bestdori API based on the provided options.
func (s *Song) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, s.api, s.id, "SONG_COMMENT", opts)
}

// GetPostList fetches a list of posts for the songs from the Bestdori API based on the provided options.
func (s *Songs) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, s.api, s.id, "SONG_COMMENT", opts)
}

// GetPostList fetches a list of posts for the comic from the Bestdori API based on the provided options.
func (co *Comics) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, co.api, co.id, "COMIC_COMMENT", opts)
}

// GetPostList fetches a list of posts for the event from the Bestdori API based on the provided options.
func (e *Event) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, e.api, e.id, "EVENT_COMMENT", opts)
}

// GetPostList fetches a list of posts for the events from the Bestdori API based on the provided options.
func (e *Events) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, e.api, e.id, "EVENT_COMMENT", opts)
}

// GetTrackerPostList fetches a list of tracker posts for the event from the Bestdori API based on the provided options.
//
// Unlike the other GetPostList methods, this method requires a region parameter to specify which region's tracker posts to fetch.
func (e *Event) GetTrackerPostList(ctx context.Context, region Region, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, e.api, e.id+"_"+strconv.Itoa(region.Idx()), "EVENTTRACKER_COMMENT", opts)
}

// GetTrackerPostList fetches a list of tracker posts for the events from the Bestdori API based on the provided options.
//
// Unlike the other GetPostList methods, this method requires a region parameter to specify which region's tracker posts to fetch.
func (e *Events) GetTrackerPostList(ctx context.Context, region Region, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, e.api, e.id+"_"+strconv.Itoa(region.Idx()), "EVENTTRACKER_COMMENT", opts)
}

// GetPostList fetches a list of posts for the login bonus from the Bestdori API based on the provided options.
func (lb *LoginBonus) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, lb.api, lb.id, "LOGINCAMPAIGN_COMMENT", opts)
}

// GetPostList fetches a list of posts for the login bonuses from the Bestdori API based on the provided options.
func (lbs *LoginBonuses) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, lbs.api, lbs.id, "LOGINCAMPAIGN_COMMENT", opts)
}

// GetPostList fetches a list of posts for the missions from the Bestdori API based on the provided options.
func (m *Missions) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, m.api, m.id, "MISSION_COMMENT", opts)
}

// GetPostList fetches a list of posts for the mission from the Bestdori API based on the provided options.
func (m *Mission) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, m.api, m.id, "MISSION_COMMENT", opts)
}

// GetPostList fetches a list of posts for the gacha from the Bestdori API based on the provided options.
func (g *Gacha) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, g.api, g.id, "GACHA_COMMENT", opts)
}

// GetPostList fetches a list of posts for the gachas from the Bestdori API based on the provided options.
func (g *Gachas) GetPostList(ctx context.Context, opts *EntityPostListOptions) (*PostListResponse, error) {
	return getEntityPostList(ctx, g.api, g.id, "GACHA_COMMENT", opts)
}

// GetContentAsString converts the content of a post into a human-readable string format.
// It processes different content types such as text, line breaks, links, and emojis, formatting them appropriately for display.
func (p *PostResponse) GetContentAsString(ctx context.Context) string {
	if len(p.Post.Content) == 0 {
		return ""
	}
	var content strings.Builder
	for _, c := range p.Post.Content {
		if c.Type == "text" {
			content.WriteString(c.Data)
		}
		if c.Type == "br" {
			content.WriteString("\n")
		}
		if c.Type == "link" {
			content.WriteString(c.Data)
			content.WriteString(" (")
			content.WriteString(c.Target)
			content.WriteString(")")
		}
		if c.Type == "emoji" {
			// I can't think of a better way to represent emoji in text, so I'll just use the emoji name and its link.
			content.WriteString("(")
			content.WriteString(c.Data)
			content.WriteString(" [")
			content.WriteString(getCustomEmojiUrl(ctx, p.api, c.Data))
			content.WriteString("])")
		}
	}
	return content.String()
}

type UserQueryResult struct {
	Result          bool        `json:"result,omitempty"`
	FollowingCount  int         `json:"followingCount,omitempty"`  // FollowingCount is the number of users that the user is following.
	FollowedByCount int         `json:"followedByCount,omitempty"` // FollowedByCount is the number of users that are following the user.
	Followed        bool        `json:"followed,omitempty"`        // Followed indicates whether the logged-in user is following this user.
	Nickname        string      `json:"nickname"`                  // Nickname is the nickname of the user.
	Titles          []UserTitle `json:"titles"`                    // Titles is a list of titles the user has.
	PosterCard      struct {
		Id         int     `json:"id"`         // Id is the Card ID.
		Offset     float64 `json:"offset"`     // Offset is the offset of the card image.
		TrainedArt bool    `json:"trainedArt"` // TrainedArt indicates whether the card is a trained art card.
	} `json:"posterCard"`
	SelfIntro string `json:"selfIntro"` // SelfIntro is the self-introduction of the user.
	ServerIds []struct {
		Id     int `json:"id"`     // Id is the server ID associated with the user.
		Server int `json:"server"` // Server is the region of the server associated with the user.
	} `json:"serverIds"` // ServerIds is a list of server IDs associated with the user.
	SocialMedia   string `json:"socialMedia"`   // SocialMedia is the social media link of the user.
	FavCharacters []int  `json:"favCharacters"` // FavCharacters is a list of favorite character IDs of the user.
	FavCards      []int  `json:"favCards"`      // FavCards is a list of favorite card IDs of the user.
	FavBands      []int  `json:"favBands"`      // FavBands is a list of favorite band IDs of the user.
	FavSongs      []int  `json:"favSongs"`      // FavSongs is a list of favorite song IDs of the user.
	FavCostumes   []int  `json:"favCostumes"`   // FavCostumes is a list of favorite costume IDs of the user.
}

type UserLeaderboardQueryResult struct {
	Result   bool `json:"result"`
	Accounts []struct {
		Server          Region `json:"server"`          // Server is the region of the account.
		Uid             int    `json:"uid"`             // Uid is the unique identifier of the account.
		Rank            int    `json:"rank"`            // Rank is the level of the account.
		ClearCount      int    `json:"clearCount"`      // ClearCount is the number of songs cleared by the account.
		FullComboCount  int    `json:"fullComboCount"`  // FullComboCount is the number of songs cleared with a full combo by the account.
		AllPerfectCount int    `json:"allPerfectCount"` // AllPerfectCount is the number of songs cleared with all perfects by the account.
		Hsr             int    `json:"hsr"`             // Hsr is the highest score rank of the account.
		Dtr             int    `json:"dtr"`             // Dtr is the band power of the account.
		Titles          []int  `json:"titles"`          // Titles is a list of titles the account has.
	} `json:"accounts"`
}

type UserFollowingQueryResult struct {
	Result    bool     `json:"result"`
	Following []string `json:"following"` // Following is a list of usernames that the user is following.
}

type UserFollowedByQueryResult struct {
	Result     bool     `json:"result"`
	FollowedBy []string `json:"followedBy"` // FollowedBy is a list of usernames that are following the user.
}

// GetUser fetches user information from the Bestdori API based on the provided username.
func (a *Api) GetUser(ctx context.Context, username string) (*UserQueryResult, error) {
	url := "https://bestdori.com/api/user?username=" + username
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *UserQueryResult
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch user, user may not exist")
	}
	return result, nil
}

// GetUserLeaderboard fetches the leaderboard information for a specific user from the Bestdori API based on the provided username.
func (a *Api) GetUserLeaderboard(ctx context.Context, username string) (*UserLeaderboardQueryResult, error) {
	url := "https://bestdori.com/api/user/sync?username=" + username
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *UserLeaderboardQueryResult
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch user leaderboard, user may not exist")
	}
	return result, nil
}

// GetUserFollowing fetches the list of users that a specific user is following from the Bestdori API based on the provided username.
func (a *Api) GetUserFollowing(ctx context.Context, username string) (*UserFollowingQueryResult, error) {
	url := "https://bestdori.com/api/user/following?username=" + username
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *UserFollowingQueryResult
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch user following list, user may not exist")
	}
	return result, nil
}

// GetUserFollowedBy fetches the list of users that are following a specific user from the Bestdori API based on the provided username.
func (a *Api) GetUserFollowedBy(ctx context.Context, username string) (*UserFollowedByQueryResult, error) {
	url := "https://bestdori.com/api/user/followedBy?username=" + username
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *UserFollowedByQueryResult
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch user followed by list, user may not exist")
	}
	return result, nil
}

type TagQueryResult struct {
	Result bool      `json:"result"`
	Tags   []PostTag `json:"tags"` // Tags is a list of tags that match the query.
}

type TagQueryOptions struct {
	Type  string `json:"type"`  // Type is the type of the tag, e.g., "character", "card", "costume", "event", "gacha", "song", "logincampaign", "comic", "mission", "relationship" or "text".
	Data  string `json:"data"`  // Optional: Data is the data associated with the tag. For type "character", "card", "costume", "event", "gacha", "song", "logincampaign", "comic" or "mission", it is the ID of the entity. For type "relationship", it is string representing the characters(for example, kasumi, tae and arisa in a romantic relationship, the data should be "0_1_2_5", the first number indicates if the relationship is romantic, 0 for yes, 1 for no, the following numbers are the IDs of the characters involved). For type "text", it is the text of the tag.
	Fuzzy bool   `json:"fuzzy"` // Optional: Fuzzy indicates whether to perform a fuzzy search. If true, the search will match tags that contain the specified data. If false, the search will only match tags that exactly match the specified data. This option has no effect if the Data field is empty.
}

// GetTags fetches a list of tags from the Bestdori API based on the provided options.
func (a *Api) GetTags(ctx context.Context, opts *TagQueryOptions) (*TagQueryResult, error) {
	if opts == nil {
		return nil, ErrEmptyTagQueryOptions
	}
	if opts.Type == "" {
		return nil, ErrEmptyTagQueryType
	}
	url := "https://bestdori.com/api/post/tag?type=" + opts.Type + "&data=" + opts.Data + "&fuzzy=" + strconv.FormatBool(opts.Fuzzy)
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *TagQueryResult
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to fetch tags")
	}
	return result, nil
}

type UserInfoUploadPayload struct {
	Nickname   *string      `json:"nickname"`  // Nickname is the nickname to be set for the user. If empty, the nickname will be cleared.
	Titles     []*UserTitle `json:"titles"`    // Titles is the list of titles to be set for the user. If empty, the titles will be cleared.
	SelfIntro  *string      `json:"selfIntro"` // SelfIntro is the self-introduction to be set for the user. If empty, the self-introduction will be cleared.
	PosterCard *struct {
		Id         *int     `json:"id"`         // Id is the Card ID to be set for the user's poster card. If not set, the poster card will be cleared.
		Offset     *float64 `json:"offset"`     // Offset is the vertical offset of the card image to be set for the user's poster card. If not set, the offset will be cleared.
		TrainedArt *bool    `json:"trainedArt"` // TrainedArt indicates whether the card is a trained art card to be set for the user's poster card. If not set, the trained art status will be cleared.
	} `json:"posterCard"`
	SocialMedia   *string `json:"socialMedia"`   // SocialMedia is the social media link to be set for the user. If empty, the social media link will be cleared.
	FavCharacters []*int  `json:"favCharacters"` // FavCharacters is the list of favorite character IDs to be set for the user. If empty, the favorite characters will be cleared. This field has a limitation of 5 characters. If more than 5 characters are provided, only the first 5 will be considered.
	FavCards      []*int  `json:"favCards"`      // FavCards is the list of favorite card IDs to be set for the user. If empty, the favorite cards will be cleared. This field has a limitation of 5 cards. If more than 5 cards are provided, only the first 5 will be considered.
	FavBands      []*int  `json:"favBands"`      // FavBands is the list of favorite band IDs to be set for the user. If empty, the favorite bands will be cleared. This field has a limitation of 5 bands. If more than 5 bands are provided, only the first 5 will be considered.
	FavSongs      []*int  `json:"favSongs"`      // FavSongs is the list of favorite song IDs to be set for the user. If empty, the favorite songs will be cleared. This field has a limitation of 5 songs. If more than 5 songs are provided, only the first 5 will be considered.
	FavCostumes   []*int  `json:"favCostumes"`   // FavCostumes is the list of favorite costume IDs to be set for the user. If empty, the favorite costumes will be cleared. This field has a limitation of 5 costumes. If more than 5 costumes are provided, only the first 5 will be considered.
	ServerIds     []*struct {
		Id     *int `json:"id"`     // Id is the ID of the server to be set for the user. If not set, the server will be cleared.
		Server *int `json:"server"` // Server is the region of the server to be set for the user. If not set, the server will be cleared.
	} `json:"serverIds"` // ServerIds is the list of server IDs to be set for the user. If empty, the server IDs will be cleared. This field has a limitation of 5 servers. If more than 5 servers are provided, only the first 5 will be considered.
}

// UploadUserInfo uploads the user's information to the Bestdori API based on the provided payload.
//
// This function requires the user to be logged in. If the user is not logged in, it returns an error.
//
// Best practices for using this function are to get the current user information first(use GetMyInfo), use the ConvertToUserInfoUploadPayload method to convert it to a UserInfoUploadPayload, and then modify the fields you want to change before uploading the information back to the server. Otherwise the fields that you don't specify in the payload will be cleared on the server side.
func (a *Api) UploadUserInfo(ctx context.Context, in *UserInfoUploadPayload) error {
	if err := a.IsLoggedIn(ctx); err != nil {
		return err
	}
	if err := checkUserInfoUploadPayload(ctx, a, in); err != nil {
		return err
	}
	// Sigh, the Bestdori API is so strict about the JSON format. It requires that nil slices be marshaled as JSON null, not as empty arrays. So we have to use a custom JSON marshaler to handle this.
	payload, err := json.Marshal(in, json.FormatNilSliceAsNull(true))
	if err != nil {
		return err
	}
	url := "https://bestdori.com/api/user"
	resp, err := a.do(ctx, http.MethodPost, url, "", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return errors.New("failed to upload user info: " + string(body))
	}

	type response struct {
		Result bool   `json:"result"`
		Code   string `json:"code,omitempty"`
	}
	var res response
	if err := json.UnmarshalRead(resp.Body, &res); err != nil {
		return err
	}
	if !res.Result {
		return errors.New("failed to upload user info: result is false, code: " + res.Code)
	}

	return nil
}

// ConvertToUserInfoUploadPayload converts a UserQueryResult to a UserInfoUploadPayload.
//
// This method is useful for modifying user information. You can fetch the current user information using GetMyInfo, convert it to a UserInfoUploadPayload using this method, modify the fields you want to change, and then upload the modified information back to the server using UploadUserInfo.
// Empty optional strings are represented by nil pointers, and nil list fields marshal as JSON null.
func (u *UserQueryResult) ConvertToUserInfoUploadPayload() *UserInfoUploadPayload {
	payload := &UserInfoUploadPayload{
		Nickname: func() *string {
			if u.Nickname == "" {
				return nil
			}
			return &u.Nickname
		}(),
		Titles: func() []*UserTitle {
			result := make([]*UserTitle, len(u.Titles))
			for i, v := range u.Titles {
				result[i] = &v
			}
			return result
		}(),
		SelfIntro: func() *string {
			if u.SelfIntro == "" {
				return nil
			}
			return &u.SelfIntro
		}(),
		PosterCard: func() *struct {
			Id         *int     `json:"id"`
			Offset     *float64 `json:"offset"`
			TrainedArt *bool    `json:"trainedArt"`
		} {
			if u.PosterCard.Id == 0 {
				return nil
			}
			id := u.PosterCard.Id
			offset := u.PosterCard.Offset
			trainedArt := u.PosterCard.TrainedArt
			return &struct {
				Id         *int     `json:"id"`
				Offset     *float64 `json:"offset"`
				TrainedArt *bool    `json:"trainedArt"`
			}{
				Id:         &id,
				Offset:     &offset,
				TrainedArt: &trainedArt,
			}
		}(),
		SocialMedia: func() *string {
			if u.SocialMedia == "" {
				return nil
			}
			return &u.SocialMedia
		}(),
		FavCharacters: func() []*int {
			result := make([]*int, len(u.FavCharacters))
			for i, v := range u.FavCharacters {
				result[i] = &v
			}
			return result
		}(),
		FavCards: func() []*int {
			result := make([]*int, len(u.FavCards))
			for i, v := range u.FavCards {
				result[i] = &v
			}
			return result
		}(),
		FavBands: func() []*int {
			result := make([]*int, len(u.FavBands))
			for i, v := range u.FavBands {
				result[i] = &v
			}
			return result
		}(),
		FavSongs: func() []*int {
			result := make([]*int, len(u.FavSongs))
			for i, v := range u.FavSongs {
				result[i] = &v
			}
			return result
		}(),
		FavCostumes: func() []*int {
			result := make([]*int, len(u.FavCostumes))
			for i, v := range u.FavCostumes {
				result[i] = &v
			}
			return result
		}(),
		ServerIds: func() []*struct {
			Id     *int `json:"id"`
			Server *int `json:"server"`
		} {
			result := make([]*struct {
				Id     *int `json:"id"`
				Server *int `json:"server"`
			}, len(u.ServerIds))
			for i, v := range u.ServerIds {
				id := v.Id
				server := v.Server
				result[i] = &struct {
					Id     *int `json:"id"`
					Server *int `json:"server"`
				}{
					Id:     &id,
					Server: &server,
				}
			}
			return result
		}(),
	}
	if len(payload.Titles) == 0 {
		payload.Titles = nil
	}
	if len(payload.FavCharacters) == 0 {
		payload.FavCharacters = nil
	}
	if len(payload.FavCards) == 0 {
		payload.FavCards = nil
	}
	if len(payload.FavBands) == 0 {
		payload.FavBands = nil
	}
	if len(payload.FavSongs) == 0 {
		payload.FavSongs = nil
	}
	if len(payload.FavCostumes) == 0 {
		payload.FavCostumes = nil
	}
	if len(payload.ServerIds) == 0 {
		payload.ServerIds = nil
	}
	return payload
}

// EmojiList is a list of all the custom emoji names that are available on Bestdori.
var EmojiList = []string{
	"KasumiYay", "ArisaJii", "KasumiCry", "Ranguish", "NotLikeKasumi", "Tae", "TomoeDrool", "TaeHuh", "TaeSpook", "KokoroYay", "RimiBoo", "RimiDrool", "HagumiAngry", "HagumiCry",
	"HagumiXD", "KanonFuee", "KanonHurt", "RimiShook", "KanonLove", "MichelleDab", "MisakiSleeper", "MisakiWoah", "AyaWow", "SaayaMelt", "ChisatoJii", "ChisatoWorry", "SaayaWhat",
	"ChisatoWTF", "MayaBomb", "MayaShook", "MayaThink", "SaayaXD", "Eve", "ArisaAngery", "EveBushido", "ArisaHuh", "NotLikeEve", "YukinaShrug", "RanBlush", "YukinaYay", "Yukinya",
	"SayoAngery", "RanPat", "SayoBruh", "SayoPensive", "LisaMelt", "LisaSmug", "LisaSparkle", "Mocappa", "AkoCop", "AkoFuee", "AkoPanic", "MocaSmirk", "RinkoDed", "RinkoSparkle",
	"MocaThink", "RinkoWhat", "MashiroJii", "HimariLewd", "MashiroGlasses", "HimariLul", "MashiroSweat", "HimariPout", "ToukoNya", "ToukoJii", "TomoeEmbarassed", "TomoeSmug", "ToukoCheer",
	"NanamiVibin", "NotLikeTsugu", "NanamiJii", "NanamiWink", "TsukushiFidget", "TsukushiShook", "Tsugu", "TsukushiShock", "RuiPerfect", "RuiFuee", "RuiThink", "Tsugurific", "KokoroPeek",
	"KokoroSlain", "LayerBliss", "LayerShock", "LayerSit", "LockBliss", "LockScared", "LockSleeper", "MaskingGlare", "MaskingJii", "MaskingPensive", "PareoJii", "PareoThink", "PareoXD",
	"Chu2Peek", "Chu2Ping", "Chu2Pog", "KasumiToyama", "TaeHanazono", "KaoruBrag", "RimiUshigome", "SayaYamabuki", "ArisaIchigaya", "RanMitake", "MocaAoba", "KaoruFiget", "HimariUehara",
	"TomoeUdagawa", "TsugumiHazawa", "KokoroTsurumaki", "KaoruShrug", "KaoruSeta", "HagumiKitazawa", "KanonMatsubara", "MisakiOkusawa", "AyaMaruyama", "HinaHikawa", "ChisatoShirasagi",
	"MayaYamato", "EveWakamiya", "YukinaMinato", "SayoHikawa", "LisaImai", "AkoUdagawa", "RinkoShirokane", "MashiroKurata", "ToukoKirigaya", "NanamiHiromachi", "TsukushiFutaba", "RuiYashio",
	"ReiWakana", "RokkaAsahi", "MasukiSato", "ReonaNyubara", "ChiyuTamade", "PoPiPa", "Afterglow", "HaroHapi", "PasuPare", "Roselia", "Morfonica", "RAS", "Power", "Cool", "Happy",
	"Pure", "AyaDed", "AyaJii", "HinaAAA", "HinaSmug", "HinaYay",
}

type PostPostResponse struct {
	Result bool   `json:"result"`
	Id     int    `json:"id,omitempty"`   // Id is the ID of the newly created post.
	Code   string `json:"code,omitempty"` // Code is the error code if the post creation failed.
}

type PostPostPayload struct {
	Title   string `json:"title"` // Title is the title of the post.
	Content []struct {
		Type   string `json:"type"`             // Type is the type of the content, e.g., "text", "link", "emoji", "br".
		Data   string `json:"data,omitempty"`   // Data is the data associated with the content. For type "text", it is the text of the content. For type "link", it is the URL of the link. For type "emoji", it is the name of the emoji. For type "br", it is ignored.
		Target string `json:"target,omitempty"` // Target is the target of the content. For type "link", it is the URL of the link. For other types, it is ignored.
		Margin string `json:"margin,omitempty"` // Margin is the margin of the content. For type "text", it is the margin of the text. For other types, it is ignored.
	} `json:"content"` // Content is the content of the post.
	CategoryId   string    `json:"categoryId"`   // CategoryId is the ID of the category to which the post belongs.
	CategoryName string    `json:"categoryName"` // CategoryName is the name of the category to which the post belongs.
	Tags         []PostTag `json:"tags"`         // Tags is the list of tags associated with the post. This field is optional.
}

// PostPost creates a new post on the Bestdori API based on the provided payload.
//
// This function requires the user to be logged in. If the user is not logged in, it returns an error.
//
// The payload must include a title, content, category ID, and category name. Tags are optional.
//
// Be aware that once a post is created, it can NOT be deleted.
//
// Experimental: This function is marked as experimental due to lack of testing.
func (a *Api) PostPost(ctx context.Context, payload *PostPostPayload) (*PostPostResponse, error) {
	if err := a.IsLoggedIn(ctx); err != nil {
		return nil, err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	url := "https://bestdori.com/api/post"
	resp, err := a.do(ctx, http.MethodPost, url, "", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result *PostPostResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return nil, err
	}
	if !result.Result {
		return nil, errors.New("failed to post post, code: " + result.Code)
	}
	return result, nil
}

// LikePost likes or unlikes a post on the Bestdori API based on the provided post ID and like value.
//
// This function requires the user to be logged in. If the user is not logged in, it returns an error.
//
// The like parameter should be true to like the post and false to unlike the post.
//
// Experimental: This function is marked as experimental due to lack of testing.
func (a *Api) LikePost(ctx context.Context, postId int, like bool) error {
	type likePostPayload struct {
		Id    int  `json:"id"`    // Id is the ID of the post to like or unlike.
		Value bool `json:"value"` // Value is true to like the post, false to unlike the post.
	}
	payload := &likePostPayload{
		Id:    postId,
		Value: like,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := "https://bestdori.com/api/post/like"
	resp, err := a.do(ctx, http.MethodPost, url, "", data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	type likePostResponse struct {
		Result bool   `json:"result"`
		Code   string `json:"code,omitempty"` // Code is the error code if the like/unlike operation failed.
	}
	var result *likePostResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return err
	}
	if !result.Result {
		return errors.New("failed to like/unlike post, code: " + result.Code)
	}
	return nil
}

func checkUserInfoUploadPayload(ctx context.Context, api *Api, payload *UserInfoUploadPayload) error {
	cardMap, err := api.InitCards(ctx)
	if err != nil {
		return err
	}
	if payload.PosterCard.Id != nil {

		if _, ok := cardMap.GetCard(strconv.Itoa(*payload.PosterCard.Id)); ok != nil {
			return errors.New("invalid poster card ID")
		}
		if payload.PosterCard.Offset != nil && (*payload.PosterCard.Offset < 0 || *payload.PosterCard.Offset > 1) {
			return errors.New("poster card offset must be between 0 and 1")
		}
		card, _ := cardMap.GetCard(strconv.Itoa(*payload.PosterCard.Id))
		var region Region
		for _, regionSelect := range []Region{RegionJP, RegionEN, RegionKR, RegionTW} {
			if card.IsAvailable(regionSelect) {
				region = regionSelect
				break
			}
		}
		if *payload.PosterCard.TrainedArt {
			if card.GetArtsURL(ctx, region, CardStatusAfterTraining) == "" {
				return errors.New("poster card trained art is set to true, but the card does not have a trained art version")
			}
		}
		if !*payload.PosterCard.TrainedArt {
			if card.GetArtsURL(ctx, region, CardStatusNormal) == "" {
				return errors.New("poster card trained art is set to false, but the card does not have a before training art version")
			}
		}
	}
	if len(payload.FavCharacters) > 5 {
		return errors.New("favorite characters list cannot exceed 5 characters")
	} else if len(payload.FavCharacters) > 0 {
		for _, charId := range payload.FavCharacters {
			if *charId < 1 || *charId > 40 {
				return errors.New("invalid favorite character ID: " + strconv.Itoa(*charId) + ", must be between 1 and 40")
			}
		}
	}
	if len(payload.FavCards) > 5 {
		return errors.New("favorite cards list cannot exceed 5 cards")
	} else if len(payload.FavCards) > 0 {
		for _, cardId := range payload.FavCards {
			if _, ok := cardMap.GetCard(strconv.Itoa(*cardId)); ok != nil {
				return errors.New("invalid favorite card ID: " + strconv.Itoa(*cardId))
			}
		}
	}
	if len(payload.FavBands) > 5 {
		return errors.New("favorite bands list cannot exceed 5 bands")
	} else if len(payload.FavBands) > 0 {
		for _, bandId := range payload.FavBands {
			if *bandId < 1 || *bandId > 45 {
				return errors.New("invalid favorite band ID: " + strconv.Itoa(*bandId) + ", must be between 1 and 45")
			}
			if bandFrames[*bandId-1] == "" {
				return errors.New("invalid favorite band ID: " + strconv.Itoa(*bandId) + ", band does not exist")
			}
		}
	}
	if len(payload.FavSongs) > 5 {
		return errors.New("favorite songs list cannot exceed 5 songs")
	} else if len(payload.FavSongs) > 0 {
		songMap, err := api.InitSongs(ctx)
		if err != nil {
			return err
		}
		for _, songId := range payload.FavSongs {
			if _, ok := songMap.GetSong(strconv.Itoa(*songId)); ok != nil {
				return errors.New("invalid favorite song ID: " + strconv.Itoa(*songId))
			}
		}
	}
	if len(payload.FavCostumes) > 5 {
		return errors.New("favorite costumes list cannot exceed 5 costumes")
	} else if len(payload.FavCostumes) > 0 {
		costumeMap, err := api.InitCostumes(ctx)
		if err != nil {
			return err
		}
		for _, costumeId := range payload.FavCostumes {
			if _, ok := costumeMap.GetCostume(strconv.Itoa(*costumeId)); ok != nil {
				return errors.New("invalid favorite costume ID: " + strconv.Itoa(*costumeId))
			}
		}
	}

	return nil
}
