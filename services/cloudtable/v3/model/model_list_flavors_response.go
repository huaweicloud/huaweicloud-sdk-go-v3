package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFlavorsResponse Response Object
type ListFlavorsResponse struct {

	// **参数解释**：按引擎与版本分组的规格信息。 **约束限制**：不涉及。datastore_type 与 datastore_version 都指定时只有一个元素。 **取值范围**：数组元素个数 0-64。 **默认取值**：不涉及，无匹配数据时返回空数组。
	Datastores *[]DatastoreFlavors `json:"datastores,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListFlavorsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFlavorsResponse struct{}"
	}

	return strings.Join([]string{"ListFlavorsResponse", string(data)}, " ")
}
