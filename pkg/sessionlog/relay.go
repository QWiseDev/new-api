package sessionlog

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"

	"github.com/gin-gonic/gin"
)

func CaptureRelayRequest(c *gin.Context, info *relaycommon.RelayInfo) error {
	if c == nil || info == nil {
		return nil
	}
	enabled, err := IsEnabled(info.UserId)
	if err != nil || !enabled {
		return err
	}
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		return err
	}
	body, err := storage.Bytes()
	if err != nil {
		return err
	}
	return CaptureRequest(CaptureRequestParams{
		RequestID:   info.RequestId,
		UserID:      info.UserId,
		Username:    c.GetString("username"),
		TokenID:     info.TokenId,
		TokenName:   c.GetString("token_name"),
		Method:      c.Request.Method,
		Path:        info.RequestURLPath,
		RelayFormat: string(info.RelayFormat),
		ModelName:   info.OriginModelName,
		ChannelID:   common.GetContextKeyInt(c, constant.ContextKeyChannelId),
		Group:       info.UsingGroup,
		IsStream:    info.IsStream,
		ContentType: c.GetHeader("Content-Type"),
		Body:        body,
	})
}
