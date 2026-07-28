package models

type User struct {
	ID          int64
	Provider    string
	ProviderUID string
	Email       string
	DisplayName string
	CreatedAt   int64
}

type Photo struct {
	ID          int64
	UploaderID  int64
	Title       string
	Location    string
	TakenOn     string
	Description string
	R2Key       string
	CreatedAt   int64
	IsNew       bool
	ImageURL    string
}

type Video struct {
	ID           int64
	UploaderID   int64
	Title        string
	Location     string
	TakenOn      string
	Description  string
	StreamUID    string
	StreamStatus string
	CreatedAt    int64
	IsNew        bool
	ThumbnailGIF    string
	ThumbnailPoster string
	PlayerURL       string
}

type SearchHit struct {
	Kind        string
	ID          int64
	Title       string
	Location    string
	TakenOn     string
	Description string
	R2Key       string
	StreamUID   string
	CreatedAt   int64
	ImageURL    string
}

type SearchPage struct {
	Query      string
	Hits       []SearchHit
	Page       int
	PageSize   int
	Total      int
	TotalPages int
}

type PageData struct {
	User                  *User
	AuthBaseURL           string
	AppBaseURL            string
	StreamCustomerSubdomain string
	SearchQuery           string
	SearchPage            *SearchPage
	Photos                []Photo
	Videos                []Video
	FlashMessage          string
	ContentPage           string
}
