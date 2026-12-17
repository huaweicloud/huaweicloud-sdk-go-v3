package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListInstancesRequestBody **参数解释：** 查询资源实例请求，包含维度名称、资源ID列表及标签过滤条件。 **约束限制：** 不涉及。
type ListInstancesRequestBody struct {

	// **参数解释：** DNS批量查询接口支持查询的维度。 该字段为字符串数组，每个元素为一个维度名称，用于按维度筛选监控实例。支持的维度取值： - dns_public_zone_id：公网域名ID - dns_public_recordset_id：公网记录集ID，需与dns_public_zone_id组合使用 - dns_private_zone_id：内网域名ID - vpc_id：VPC ID，需与dns_private_zone_id组合使用  **约束限制：** 不涉及。
	DimName []string `json:"dim_name"`

	// **参数解释：** DNS上报的资源ID列表。二维数组，外层数组每个元素为一个资源ID组合，内层子数组的元素顺序与dim_name中的维度顺序一一对应。 获取方式：通过查询公网域名列表（ListPublicZones）或内网域名列表（ListPrivateZones）接口获取。 **约束限制：** 当dim_name为组合维度（如dns_public_zone_id与dns_public_recordset_id）时，每个内层子数组需按dim_name的维度顺序提供对应数量的ID。
	Ids [][]string `json:"ids"`
}

func (o ListInstancesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListInstancesRequestBody struct{}"
	}

	return strings.Join([]string{"ListInstancesRequestBody", string(data)}, " ")
}
