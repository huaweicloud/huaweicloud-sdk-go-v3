package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListHypernodesRequest Request Object
type ListHypernodesRequest struct {

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点组唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HyperGroupId *string `json:"hyper_group_id,omitempty"`

	// **参数解释**: 超节点ID列表，按指定超节点ID批量搜索。 **约束限制**: 与hypernode_id（单值）互斥，同时传入返回400。传空数组（[]）返回400 Bad Request。 **取值范围**: 1~100个超节点ID。 **默认取值**: 不涉及。
	HypernodeIds *[]string `json:"hypernode_ids,omitempty"`

	// **参数解释**: 超节点规格。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	HypernodeType *string `json:"hypernode_type,omitempty"`

	// **参数解释**: 超节点名称。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释**: CPU架构，按指定架构过滤资源。 **约束限制**: 不涉及。 **取值范围**: cpu架构类型枚举值：ARM。 **默认取值**: 不涉及。
	Arch *ListHypernodesRequestArch `json:"arch,omitempty"`

	// **参数解释**: 规格代次，按指定代次过滤资源。 **约束限制**: 不涉及。 **取值范围**: 规格（芯片）代次枚举值：A5（Ascend5）。 **默认取值**: 不涉及。
	Generation *ListHypernodesRequestGeneration `json:"generation,omitempty"`

	// **参数解释** : 超节点状态，按状态过滤查询。 **约束限制** : 不涉及。 **取值范围**:  - PROVISIONING：超节点创建请求已被接受，但是仍在创建过程中。 - ACTIVE：超节点处于活动状态，其资源可被使用。 - ERROR：超节点创建失败。 - TERMINATING：超节点资源释放中。 - TERMINATE_ERROR：超节点资源释放失败。  **默认取值**: 不涉及。
	Status *ListHypernodesRequestStatus `json:"status,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`
}

func (o ListHypernodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodesRequest struct{}"
	}

	return strings.Join([]string{"ListHypernodesRequest", string(data)}, " ")
}

type ListHypernodesRequestArch struct {
	value string
}

type ListHypernodesRequestArchEnum struct {
	ARM ListHypernodesRequestArch
}

func GetListHypernodesRequestArchEnum() ListHypernodesRequestArchEnum {
	return ListHypernodesRequestArchEnum{
		ARM: ListHypernodesRequestArch{
			value: "ARM",
		},
	}
}

func (c ListHypernodesRequestArch) Value() string {
	return c.value
}

func (c ListHypernodesRequestArch) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodesRequestArch) UnmarshalJSON(b []byte) error {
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

type ListHypernodesRequestGeneration struct {
	value string
}

type ListHypernodesRequestGenerationEnum struct {
	A5 ListHypernodesRequestGeneration
}

func GetListHypernodesRequestGenerationEnum() ListHypernodesRequestGenerationEnum {
	return ListHypernodesRequestGenerationEnum{
		A5: ListHypernodesRequestGeneration{
			value: "A5",
		},
	}
}

func (c ListHypernodesRequestGeneration) Value() string {
	return c.value
}

func (c ListHypernodesRequestGeneration) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodesRequestGeneration) UnmarshalJSON(b []byte) error {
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

type ListHypernodesRequestStatus struct {
	value string
}

type ListHypernodesRequestStatusEnum struct {
	PROVISIONING    ListHypernodesRequestStatus
	ACTIVE          ListHypernodesRequestStatus
	ERROR           ListHypernodesRequestStatus
	TERMINATING     ListHypernodesRequestStatus
	TERMINATE_ERROR ListHypernodesRequestStatus
}

func GetListHypernodesRequestStatusEnum() ListHypernodesRequestStatusEnum {
	return ListHypernodesRequestStatusEnum{
		PROVISIONING: ListHypernodesRequestStatus{
			value: "PROVISIONING",
		},
		ACTIVE: ListHypernodesRequestStatus{
			value: "ACTIVE",
		},
		ERROR: ListHypernodesRequestStatus{
			value: "ERROR",
		},
		TERMINATING: ListHypernodesRequestStatus{
			value: "TERMINATING",
		},
		TERMINATE_ERROR: ListHypernodesRequestStatus{
			value: "TERMINATE_ERROR",
		},
	}
}

func (c ListHypernodesRequestStatus) Value() string {
	return c.value
}

func (c ListHypernodesRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodesRequestStatus) UnmarshalJSON(b []byte) error {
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
