package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strconv"
)

var (
	ErrUnknownLoginErrorCode     = errors.New("unknown login error code")                         // ErrUnknownLoginErrorCode is returned when the login API returns an unknown error code.
	ErrPostListLimitNotPositive  = errors.New("limit must be greater than 0")                     // ErrPostListLimitNotPositive is returned when the limit parameter for the post list API is less than or equal to 0.
	ErrOffsetNegative            = errors.New("offset must be non-negative")                      // ErrOffsetNegative is returned when the offset parameter for the post list API is less than 0.
	ErrInvalidOrder              = errors.New("invalid order, must be 'TIME_DESC' or 'TIME_ASC'") // ErrInvalidOrder is returned when the order parameter for the post list API is not "TIME_DESC" or "TIME_ASC".
	ErrLoginRequiredForFollowing = errors.New("login required for fetching following posts")      // ErrLoginRequiredForFollowing is returned when the user tries to fetch posts from users they are following without being logged in.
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
	} `json:"posts"`
}

// UserTitle represents a title associated with a user
type UserTitle struct {
	Id     int    `json:"id"`
	Type   string `json:"type"`
	Server Region `json:"server"`
}

// PostTag represents a tag associated with a post
type PostTag struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

// GetMe fetches the current user's information from the Bestdori API.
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

// PostListOptions defines the options for fetching a list of posts from the Bestdori API.
type PostListOptions struct {
	Following bool   `json:"following"`          // Optional: If true, fetch posts from users the logged-in user is following. If false, fetch all posts. To set this option to true, the user must be logged in, otherwise an ErrLoginRequiredForFollowing error will be returned.
	Limit     int    `json:"limit"`              // Optional: Number of posts to fetch. Default is 20. Must be greater than 0.
	Offset    int    `json:"offset"`             // Optional: Number of posts to skip. Default is 0. Forward if Order is "TIME_DESC", backward if Order is "TIME_ASC". Must be non-negative.
	Order     string `json:"order"`              // Optional: "TIME_DESC" or "TIME_ASC". Default is "TIME_DESC".
	Username  string `json:"username,omitempty"` // Optional: If provided, fetch posts for this specific username
}

// GetPostList fetches a list of posts from the Bestdori API based on the provided options.
//
// If the client does not have cookies, it returns an ErrLoginRequired error.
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

type PostResponse struct {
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
	return result, nil
}

func (a *Api) GetCustomEmojiUrl(emoji string) string {
	return "https://bestdori.com/res/emoji/" + emoji + ".png"
}

func (a *Api) GetCustomEmoji(ctx context.Context, emoji string) ([]byte, error) {
	url := a.GetCustomEmojiUrl(emoji)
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
