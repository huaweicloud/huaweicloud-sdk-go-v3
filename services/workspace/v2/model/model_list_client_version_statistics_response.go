package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClientVersionStatisticsResponse Response Object
type ListClientVersionStatisticsResponse struct {

	// 版本用户统计列表。
	Statistics     *[]ClientVersionStatistic `json:"statistics,omitempty"`
	HttpStatusCode int                       `json:"-"`
}

func (o ListClientVersionStatisticsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClientVersionStatisticsResponse struct{}"
	}

	return strings.Join([]string{"ListClientVersionStatisticsResponse", string(data)}, " ")
}
