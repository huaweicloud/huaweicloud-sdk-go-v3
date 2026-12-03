package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListNodeHealthRequest Request Object
type ListNodeHealthRequest struct {

	// **参数解释**: 集群唯一标识UUID。查询指定集群下节点的健康状态。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 节点类别。 **约束限制**: 不涉及。 **取值范围**:  - NODE：单节点（非超节点下节点）。 - HYPERNODE_NODE：超节点下的节点。  **默认取值**: 不传则查询所有类别。
	NodeCategory *ListNodeHealthRequestNodeCategory `json:"node_category,omitempty"`

	// **参数解释**: 超节点唯一标识UUID。查询指定超节点下节点的健康状态。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId *string `json:"hypernode_id,omitempty"`
}

func (o ListNodeHealthRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNodeHealthRequest struct{}"
	}

	return strings.Join([]string{"ListNodeHealthRequest", string(data)}, " ")
}

type ListNodeHealthRequestNodeCategory struct {
	value string
}

type ListNodeHealthRequestNodeCategoryEnum struct {
	NODE           ListNodeHealthRequestNodeCategory
	HYPERNODE_NODE ListNodeHealthRequestNodeCategory
}

func GetListNodeHealthRequestNodeCategoryEnum() ListNodeHealthRequestNodeCategoryEnum {
	return ListNodeHealthRequestNodeCategoryEnum{
		NODE: ListNodeHealthRequestNodeCategory{
			value: "NODE",
		},
		HYPERNODE_NODE: ListNodeHealthRequestNodeCategory{
			value: "HYPERNODE_NODE",
		},
	}
}

func (c ListNodeHealthRequestNodeCategory) Value() string {
	return c.value
}

func (c ListNodeHealthRequestNodeCategory) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodeHealthRequestNodeCategory) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
