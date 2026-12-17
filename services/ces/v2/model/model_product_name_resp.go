package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ProductNameResp **参数解释**： 当资源层级为云产品时的云产品名称，一般由\"服务命名空间，服务首层维度名称\"组成，如\"SYS.ECS,instance_id\"。 **取值范围**： 长度为0到128个字符。
type ProductNameResp struct {
}

func (o ProductNameResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ProductNameResp struct{}"
	}

	return strings.Join([]string{"ProductNameResp", string(data)}, " ")
}
