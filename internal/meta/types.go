package meta

import "encoding/json"

type MetaErrorResponse struct {
	Error struct {
		Message        string `json:"message"`
		Type           string `json:"type"`
		Code           int    `json:"code"`
		Subcode        int    `json:"error_subcode"`
		IsTransient    bool   `json:"is_transient"`
		ErrorUserTitle string `json:"error_user_title"`
		ErrorUserMsg   string `json:"error_user_msg"`
	} `json:"error"`
}

type GraphResponse struct {
	Data   json.RawMessage `json:"data,omitempty"`
	Paging *struct {
		Cursors struct {
			Before string `json:"before"`
			After  string `json:"after"`
		} `json:"cursors"`
		Next string `json:"next,omitempty"`
	} `json:"paging,omitempty"`
}

type Post struct {
	ID                   string           `json:"id"`
	Message              string           `json:"message"`
	CreatedTime          string           `json:"created_time"`
	UpdatedTime          string           `json:"updated_time"`
	PermalinkURL         string           `json:"permalink_url"`
	IsPublished          bool             `json:"is_published"`
	ScheduledPublishTime *int64           `json:"scheduled_publish_time,omitempty"`
	Attachments          *PostAttachments `json:"attachments,omitempty"`
	Reactions            *PostReactions   `json:"reactions,omitempty"`
	CommentsCount        int              `json:"comments_count,omitempty"`
	SharesCount          int              `json:"shares_count,omitempty"`
	From                 *PostFrom        `json:"from,omitempty"`
}

type PostFrom struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PostAttachments struct {
	Data []PostAttachment `json:"data"`
}

type PostAttachment struct {
	Title       string `json:"title,omitempty"`
	URL         string `json:"url,omitempty"`
	Description string `json:"description,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
	TargetURL   string `json:"target_url,omitempty"`
}

type PostReactions struct {
	Summary PostReactionsSummary `json:"summary"`
}

type PostReactionsSummary struct {
	TotalCount    int    `json:"total_count"`
	ViewerReaction string `json:"viewer_reaction,omitempty"`
}

type PostsResult struct {
	Data []Post `json:"data"`
	Paging *struct {
		Cursors struct {
			Before string `json:"before"`
			After  string `json:"after"`
		} `json:"cursors"`
		Next string `json:"next,omitempty"`
	} `json:"paging,omitempty"`
}
