package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type BatchDeleteResourceGroupsRequestBody struct {

	// **参数解释**： 需要批量删除的资源分组ID列表。 **约束限制**： 列表长度为1到100。
	GroupIds []string `json:"group_ids"`
}

func (o BatchDeleteResourceGroupsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteResourceGroupsRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteResourceGroupsRequestBody", string(data)}, " ")
}
