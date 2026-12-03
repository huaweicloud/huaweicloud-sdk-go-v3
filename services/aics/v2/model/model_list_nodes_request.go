package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListNodesRequest Request Object
type ListNodesRequest struct {

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点组唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HyperGroupId *string `json:"hyper_group_id,omitempty"`

	// **参数解释**: 超节点唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 超节点ID列表，按指定超节点ID批量搜索。 **约束限制**: 与hypernode_id（单值）互斥，同时传入返回400。传空数组（[]）返回400 Bad Request。 **取值范围**: 1~100个超节点ID。 **默认取值**: 不涉及。
	HypernodeIds *[]string `json:"hypernode_ids,omitempty"`

	// **参数解释**: 节点ID列表，按指定节点ID批量搜索。 **约束限制**: 与node_id（单值）互斥，同时传入返回400。传空数组（[]）返回400 Bad Request。 **取值范围**: 1~100个节点ID。 **默认取值**: 不涉及。
	NodeIds *[]string `json:"node_ids,omitempty"`

	// **参数解释** : 节点规格。 **约束限制** : 不涉及。 **取值范围** : 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值** : 不涉及。
	NodeType *string `json:"node_type,omitempty"`

	// **参数解释** : 节点名称。 **约束限制** : 不涉及。 **取值范围** : 长度1-128，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值** : 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释** : 节点所属可用区。 **约束限制** : 不涉及。 **取值范围** : 长度1-128，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值** : 不涉及。
	AvailabilityZoneId *string `json:"availability_zone_id,omitempty"`

	// **参数解释** : 节点状态。 **约束限制** : 不涉及。 **取值范围**:  - PROVISIONING：节点发放中。 - RUNNING：节点运行中。 - STOPPING：节点停止中。 - TERMINATING：节点删除中。 - STOPPED：节点已停止。 - STARTING：节点启动中。 - ERROR：错误，需要运维人员干预。 - REBOOTING：节点重启中。 - REIMAGING：节点切换镜像中。 - REINSTALLING：节点重装中。 - REDEPLOYING：节点重部署中。  **默认取值**: 不涉及。
	Status *ListNodesRequestStatus `json:"status,omitempty"`

	// **参数解释** : 节点标签，格式为tags=key,value&tags=key1,value1。 **约束限制** : 1~20个。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	Tags *[]string `json:"tags,omitempty"`

	// **参数解释**: CPU架构，按指定架构过滤资源。 **约束限制**: 不涉及。 **取值范围**: cpu架构类型枚举值：ARM。 **默认取值**: 不涉及。
	Arch *ListNodesRequestArch `json:"arch,omitempty"`

	// **参数解释**: 规格代次，按指定代次过滤资源。 **约束限制**: 不涉及。 **取值范围**: 规格（芯片）代次枚举值：A5（Ascend5）。 **默认取值**: 不涉及。
	Generation *ListNodesRequestGeneration `json:"generation,omitempty"`

	// **参数解释**: 节点类别，默认所有均查询。 **约束限制**: 不涉及。 **取值范围**:  - NODE: 单节点（非超节点下节点）。 - HYPERNODE_NODE: 超节点下的节点。  **默认取值**: 不涉及。
	NodeCategory *ListNodesRequestNodeCategory `json:"node_category,omitempty"`
}

func (o ListNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNodesRequest struct{}"
	}

	return strings.Join([]string{"ListNodesRequest", string(data)}, " ")
}

type ListNodesRequestStatus struct {
	value string
}

type ListNodesRequestStatusEnum struct {
	PROVISIONING ListNodesRequestStatus
	RUNNING      ListNodesRequestStatus
	STOPPING     ListNodesRequestStatus
	TERMINATING  ListNodesRequestStatus
	STOPPED      ListNodesRequestStatus
	STARTING     ListNodesRequestStatus
	ERROR        ListNodesRequestStatus
	REBOOTING    ListNodesRequestStatus
	REIMAGING    ListNodesRequestStatus
	REINSTALLING ListNodesRequestStatus
	REDEPLOYING  ListNodesRequestStatus
}

func GetListNodesRequestStatusEnum() ListNodesRequestStatusEnum {
	return ListNodesRequestStatusEnum{
		PROVISIONING: ListNodesRequestStatus{
			value: "PROVISIONING",
		},
		RUNNING: ListNodesRequestStatus{
			value: "RUNNING",
		},
		STOPPING: ListNodesRequestStatus{
			value: "STOPPING",
		},
		TERMINATING: ListNodesRequestStatus{
			value: "TERMINATING",
		},
		STOPPED: ListNodesRequestStatus{
			value: "STOPPED",
		},
		STARTING: ListNodesRequestStatus{
			value: "STARTING",
		},
		ERROR: ListNodesRequestStatus{
			value: "ERROR",
		},
		REBOOTING: ListNodesRequestStatus{
			value: "REBOOTING",
		},
		REIMAGING: ListNodesRequestStatus{
			value: "REIMAGING",
		},
		REINSTALLING: ListNodesRequestStatus{
			value: "REINSTALLING",
		},
		REDEPLOYING: ListNodesRequestStatus{
			value: "REDEPLOYING",
		},
	}
}

func (c ListNodesRequestStatus) Value() string {
	return c.value
}

func (c ListNodesRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodesRequestStatus) UnmarshalJSON(b []byte) error {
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

type ListNodesRequestArch struct {
	value string
}

type ListNodesRequestArchEnum struct {
	ARM ListNodesRequestArch
}

func GetListNodesRequestArchEnum() ListNodesRequestArchEnum {
	return ListNodesRequestArchEnum{
		ARM: ListNodesRequestArch{
			value: "ARM",
		},
	}
}

func (c ListNodesRequestArch) Value() string {
	return c.value
}

func (c ListNodesRequestArch) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodesRequestArch) UnmarshalJSON(b []byte) error {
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

type ListNodesRequestGeneration struct {
	value string
}

type ListNodesRequestGenerationEnum struct {
	A5 ListNodesRequestGeneration
}

func GetListNodesRequestGenerationEnum() ListNodesRequestGenerationEnum {
	return ListNodesRequestGenerationEnum{
		A5: ListNodesRequestGeneration{
			value: "A5",
		},
	}
}

func (c ListNodesRequestGeneration) Value() string {
	return c.value
}

func (c ListNodesRequestGeneration) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodesRequestGeneration) UnmarshalJSON(b []byte) error {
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

type ListNodesRequestNodeCategory struct {
	value string
}

type ListNodesRequestNodeCategoryEnum struct {
	NODE           ListNodesRequestNodeCategory
	HYPERNODE_NODE ListNodesRequestNodeCategory
}

func GetListNodesRequestNodeCategoryEnum() ListNodesRequestNodeCategoryEnum {
	return ListNodesRequestNodeCategoryEnum{
		NODE: ListNodesRequestNodeCategory{
			value: "NODE",
		},
		HYPERNODE_NODE: ListNodesRequestNodeCategory{
			value: "HYPERNODE_NODE",
		},
	}
}

func (c ListNodesRequestNodeCategory) Value() string {
	return c.value
}

func (c ListNodesRequestNodeCategory) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodesRequestNodeCategory) UnmarshalJSON(b []byte) error {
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
