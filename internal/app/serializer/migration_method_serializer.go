package serializer

import "github.com/Juuwe/data-migration-backend/internal/ds"

type MigrationMethod struct {
	ID                   int64    `json:"id"`
	Title                string   `json:"title"`
	Description          *string  `json:"description"`
	DescriptionEn        *string  `json:"description_en"`
	ImageURL             string   `json:"image_url"`
	VideoURL             string   `json:"video_url"`
	CreatedByCurrentUser bool     `json:"created_by_current_user"`
	LikesCount           int      `json:"likes_count"`
	TimeInGb             *float64 `json:"time_in_gb"`
	Reliability          *float64 `json:"reliability"`
}

func NewMethod(m ds.MigrationMethod, likesCount int, currentUserID int64, imageURL, videoURL string) MigrationMethod {
	return MigrationMethod{
		ID:                   m.ID,
		Title:                m.Title,
		Description:          m.Description,
		DescriptionEn:        m.DescriptionEn,
		ImageURL:             imageURL,
		VideoURL:             videoURL,
		CreatedByCurrentUser: currentUserID > 0 && m.CreatorID == currentUserID,
		LikesCount:           likesCount,
		TimeInGb:             m.TimeInGb,
		Reliability:          m.Reliability,
	}
}

type MigrationMethodLike struct {
	ID         int64 `json:"id"`
	IsMigrationMethodLiked    bool  `json:"is_liked"`
	LikesCount int   `json:"likes_count"`
}

type FeedMethod struct {
	MigrationMethod
	IsMigrationMethodLiked      bool `json:"is_liked"`
	FeedPosition int  `json:"feed_position,omitempty"`
	FeedSize     int  `json:"feed_size,omitempty"`
}

func NewLike(methodID int64, isLiked bool, likesCount int) MigrationMethodLike {
	return MigrationMethodLike{ID: methodID, IsMigrationMethodLiked: isLiked, LikesCount: likesCount}
}

type GridResponse struct {
	Methods []MigrationMethod `json:"methods"`
	MinTime float64           `json:"min_time"`
	MaxTime float64           `json:"max_time"`
	Total   int64             `json:"total"`
	Page    int               `json:"page"`
	Limit   int               `json:"limit"`
}

type FeedResponse struct {
	Method FeedMethod `json:"method"`
}

type MethodResponse struct {
	Method MigrationMethod `json:"method"`
}

type DraftResponse struct {
	Draft MigrationMethod `json:"draft"`
}

type LikeResponse struct {
	Method MigrationMethodLike `json:"method"`
}

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type" enums:"Bearer"`
	ExpiresIn   int64  `json:"expires_in"` // seconds
}

func NewUser(user ds.User) User {
	return User{ID: user.ID, Email: user.Email}
}
