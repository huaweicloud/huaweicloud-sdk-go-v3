package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFeatureConfigsRequest Request Object
type ListFeatureConfigsRequest struct {
}

func (o ListFeatureConfigsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFeatureConfigsRequest struct{}"
	}

	return strings.Join([]string{"ListFeatureConfigsRequest", string(data)}, " ")
}
