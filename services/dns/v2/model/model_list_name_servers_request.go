package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNameServersRequest Request Object
type ListNameServersRequest struct {

	// **参数解释：** 待查询名称服务器的类型。 搜索模式精确搜索。 为空时表示查询所有类型的名称服务器。 **约束限制：** 不涉及。 **取值范围：** - public：查询公网的名称服务器。 - private：查询内网的名称服务器。  **默认取值：** 不涉及。
	Type *string `json:"type,omitempty"`

	// **参数解释：** 待查询的region ID。 获取方式：通过查询区域列表接口或参见地区和终端节点获取。 搜索模式精确搜索。 **约束限制：** 当查询公网的名称服务器时，此处不填。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Region *string `json:"region,omitempty"`
}

func (o ListNameServersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNameServersRequest struct{}"
	}

	return strings.Join([]string{"ListNameServersRequest", string(data)}, " ")
}
