package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShrinkClusterNodesRequestBody 缩容集群请求体。
type ShrinkClusterNodesRequestBody struct {

	// **参数解释**：缩容的节点类型。 **约束限制**：必填；取值大小写不敏感。 **取值范围**：frontend、backend、regionserver、server。 **默认取值**：不涉及。
	InstanceType ShrinkClusterNodesRequestBodyInstanceType `json:"instance_type"`

	// **参数解释**：待缩容的实例ID列表。 **约束限制**：必填且不能为空；每个实例ID必须是集群中处于可用状态的实例；一次操作最多 50 个节点；集群需处于 ACTIVE 状态。 ClickHouse 集群的节点ID需取自查询分片信息接口（GET /v3/{project_id}/clusters/{cluster_id}/shard-info）， 在该接口返回的目标逻辑集群 node_info[].node_list 中挑选待下线节点，取其 first_node_id 或 second_node_id。 **取值范围**：数组元素个数 1-50。 **默认取值**：不涉及。
	NodeList []string `json:"node_list"`

	// **参数解释**：缩容时用于替换的目标节点列表。 **约束限制**：条件必选。 - ClickHouse 集群缩容时必填，元素必须为该集群同组件的现有节点； - 双副本（dual）集群目标节点数还必须为偶数。 - 缺失或为空时请求会被拒绝。 - 其他引擎不要求。 ClickHouse 集群的节点ID同样取自查询分片信息接口（GET /v3/{project_id}/clusters/{cluster_id}/shard-info）返回的 node_info[].node_list， 与 node_list 取自同一目标逻辑集群且不得重叠，双副本按分片成对指定。 **取值范围**：数组元素个数 1-50。 **默认取值**：不涉及。
	TargetNodeList *[]string `json:"target_node_list,omitempty"`

	// **参数解释**：ClickHouse 逻辑集群名称。 **约束限制**：条件必选。 ClickHouse 集群缩容时必填， 取值来自查询分片信息接口（GET /v3/{project_id}/clusters/{cluster_id}/shard-info）返回的 node_info[].v_cluster_name； 未传或不属于允许取值时请求会被拒绝。其他引擎不涉及该参数。 **取值范围**：长度 1-255，取自查询分片信息接口返回的 node_info[].v_cluster_name， 匹配 ^[a-zA-Z0-9\\u4e00-\\u9fa5_.+= :@!#-]{0,255}$。 **默认取值**：不涉及，必填。
	VClusterName *string `json:"v_cluster_name,omitempty"`
}

func (o ShrinkClusterNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShrinkClusterNodesRequestBody struct{}"
	}

	return strings.Join([]string{"ShrinkClusterNodesRequestBody", string(data)}, " ")
}

type ShrinkClusterNodesRequestBodyInstanceType struct {
	value string
}

type ShrinkClusterNodesRequestBodyInstanceTypeEnum struct {
	FRONTEND     ShrinkClusterNodesRequestBodyInstanceType
	BACKEND      ShrinkClusterNodesRequestBodyInstanceType
	REGIONSERVER ShrinkClusterNodesRequestBodyInstanceType
	SERVER       ShrinkClusterNodesRequestBodyInstanceType
}

func GetShrinkClusterNodesRequestBodyInstanceTypeEnum() ShrinkClusterNodesRequestBodyInstanceTypeEnum {
	return ShrinkClusterNodesRequestBodyInstanceTypeEnum{
		FRONTEND: ShrinkClusterNodesRequestBodyInstanceType{
			value: "frontend",
		},
		BACKEND: ShrinkClusterNodesRequestBodyInstanceType{
			value: "backend",
		},
		REGIONSERVER: ShrinkClusterNodesRequestBodyInstanceType{
			value: "regionserver",
		},
		SERVER: ShrinkClusterNodesRequestBodyInstanceType{
			value: "server",
		},
	}
}

func (c ShrinkClusterNodesRequestBodyInstanceType) Value() string {
	return c.value
}

func (c ShrinkClusterNodesRequestBodyInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShrinkClusterNodesRequestBodyInstanceType) UnmarshalJSON(b []byte) error {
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
