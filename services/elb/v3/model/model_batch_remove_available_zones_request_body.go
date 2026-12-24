package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type BatchRemoveAvailableZonesRequestBody struct {

	// **参数解释**： 可用区编码，如az1、az2等，可通过查询负载均衡器详情接口获取当前负载均衡器所在的可用区列表。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	AvailabilityZoneList []string `json:"availability_zone_list"`
}

func (o BatchRemoveAvailableZonesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchRemoveAvailableZonesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchRemoveAvailableZonesRequestBody", string(data)}, " ")
}
