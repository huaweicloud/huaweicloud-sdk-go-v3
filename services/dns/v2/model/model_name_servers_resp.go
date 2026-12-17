package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type NameServersResp struct {

	// **参数解释：** 待查询名称服务器的类型。如果为空，表示查询所有类型的名称服务器。 **取值范围：** - public：表示查询公网的名称服务器。 - private：表示查询内网的名称服务器。
	Type *string `json:"type,omitempty"`

	// **参数解释：** 待查询的region ID。当查询公网的名称服务器时，此处不填。 **取值范围：** 不涉及。
	Region *string `json:"region,omitempty"`

	// **参数解释：** 名称服务器列表。 该字段为数组，每个元素包含主机记录与DNS名称服务器地址，用于子域名委派解析。
	NsRecords *[]NsRecords `json:"ns_records,omitempty"`
}

func (o NameServersResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NameServersResp struct{}"
	}

	return strings.Join([]string{"NameServersResp", string(data)}, " ")
}
