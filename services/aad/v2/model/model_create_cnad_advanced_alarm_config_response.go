package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateCnadAdvancedAlarmConfigResponse Response Object
type CreateCnadAdvancedAlarmConfigResponse struct {

	// SMN的topic urn
	TopicUrn       *string `json:"topic_urn,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateCnadAdvancedAlarmConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateCnadAdvancedAlarmConfigResponse struct{}"
	}

	return strings.Join([]string{"CreateCnadAdvancedAlarmConfigResponse", string(data)}, " ")
}
