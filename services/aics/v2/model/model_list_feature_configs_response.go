package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFeatureConfigsResponse Response Object
type ListFeatureConfigsResponse struct {

	// **参数解释**: 特性配置列表。 **取值范围**: 不涉及。
	Configs *[]FeatureConfigInfo `json:"configs,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListFeatureConfigsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFeatureConfigsResponse struct{}"
	}

	return strings.Join([]string{"ListFeatureConfigsResponse", string(data)}, " ")
}
