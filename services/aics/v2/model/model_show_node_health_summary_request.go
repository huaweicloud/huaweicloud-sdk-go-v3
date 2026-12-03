package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowNodeHealthSummaryRequest Request Object
type ShowNodeHealthSummaryRequest struct {

	// **参数解释**: 集群唯一标识UUID。查询指定集群下节点的健康状态。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId string `json:"cluster_id"`
}

func (o ShowNodeHealthSummaryRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeHealthSummaryRequest struct{}"
	}

	return strings.Join([]string{"ShowNodeHealthSummaryRequest", string(data)}, " ")
}
