package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClientVersionStatisticsRequest Request Object
type ListClientVersionStatisticsRequest struct {
	Body *ListClientVersionStatisticsReq `json:"body,omitempty"`
}

func (o ListClientVersionStatisticsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClientVersionStatisticsRequest struct{}"
	}

	return strings.Join([]string{"ListClientVersionStatisticsRequest", string(data)}, " ")
}
