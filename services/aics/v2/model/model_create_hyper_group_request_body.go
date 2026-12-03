package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateHyperGroupRequestBody struct {

	// **参数解释**: 超节点组名称。 **约束限制**: 同一集群下不可重复；只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **取值范围**: 长度1-64。
	Name string `json:"name"`

	// **参数解释**: 超节点组所属集群的 UUID。 **约束限制**: 集群必须存在且属于当前项目。 **取值范围**: UUID格式。
	ClusterId string `json:"cluster_id"`
}

func (o CreateHyperGroupRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHyperGroupRequestBody struct{}"
	}

	return strings.Join([]string{"CreateHyperGroupRequestBody", string(data)}, " ")
}
