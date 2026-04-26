package sessionlog

type CaptureTarget struct {
	Id           int   `json:"id"`
	UserID       int   `json:"user_id" gorm:"uniqueIndex;not null"`
	Enabled      bool  `json:"enabled" gorm:"index;not null;default:true"`
	MaxBodyBytes int   `json:"max_body_bytes" gorm:"not null;default:60000"`
	ExpiresAt    int64 `json:"expires_at" gorm:"bigint;index;default:0"`
	CreatedBy    int   `json:"created_by" gorm:"index;default:0"`
	CreatedAt    int64 `json:"created_at" gorm:"bigint;index"`
	UpdatedAt    int64 `json:"updated_at" gorm:"bigint;index"`
}

func (CaptureTarget) TableName() string {
	return "session_log_targets"
}

type RequestLog struct {
	Id                int    `json:"id"`
	RequestID         string `json:"request_id" gorm:"type:varchar(64);index;default:''"`
	UserID            int    `json:"user_id" gorm:"index;not null"`
	Username          string `json:"username" gorm:"index;default:''"`
	TokenID           int    `json:"token_id" gorm:"index;default:0"`
	TokenName         string `json:"token_name" gorm:"index;default:''"`
	Method            string `json:"method" gorm:"type:varchar(16);default:''"`
	Path              string `json:"path" gorm:"type:varchar(512);index;default:''"`
	RelayFormat       string `json:"relay_format" gorm:"type:varchar(64);index;default:''"`
	ModelName         string `json:"model_name" gorm:"index;default:''"`
	ChannelID         int    `json:"channel_id" gorm:"index;default:0"`
	Group             string `json:"group" gorm:"index;default:''"`
	IsStream          bool   `json:"is_stream" gorm:"default:false"`
	ContentType       string `json:"content_type" gorm:"type:varchar(255);default:''"`
	RequestBody       string `json:"request_body" gorm:"type:text"`
	RequestBodySize   int64  `json:"request_body_size" gorm:"bigint;default:0"`
	RequestBodySha256 string `json:"request_body_sha256" gorm:"type:varchar(64);default:''"`
	Truncated         bool   `json:"truncated" gorm:"default:false"`
	CapturedAt        int64  `json:"captured_at" gorm:"bigint;index"`
}

func (RequestLog) TableName() string {
	return "session_request_logs"
}
