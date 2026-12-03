package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListImagesRequest Request Object
type ListImagesRequest struct {

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// IMS镜像业务ID列表，按指定镜像批量搜索。 与id（CMCS主键ID）互斥，同时传入返回400。 1~100个IMS镜像ID。
	ImageIds *[]string `json:"image_ids,omitempty"`

	// **参数解释**: 镜像名称。 **约束限制**: 不涉及。 **取值范围**: 长度为1-128个字符，支持中文、英文、数字及下划线（_）、中划线（-）、点（.），可包含空格，但首尾不能为空格。 **默认取值**: 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释**: CPU架构，按指定架构过滤资源。 **约束限制**: 不涉及。 **取值范围**: cpu架构类型枚举值：ARM。 **默认取值**: 不涉及。
	Arch *ListImagesRequestArch `json:"arch,omitempty"`

	// **参数解释**: 超节点规格ID。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	HypernodeTypeId *string `json:"hypernode_type_id,omitempty"`

	// **参数解释**: 节点规格ID。 **约束限制**: 与 hypernode_type_id 互斥，不能同时传入。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	NodeTypeId *string `json:"node_type_id,omitempty"`

	// **参数解释**: 镜像状态。 **约束限制**: 不涉及。 **取值范围**:  - ACTIVE：镜像可用。 - INACTIVE：镜像不可用。  **默认取值**: 不涉及。
	Status *ListImagesRequestStatus `json:"status,omitempty"`
}

func (o ListImagesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListImagesRequest struct{}"
	}

	return strings.Join([]string{"ListImagesRequest", string(data)}, " ")
}

type ListImagesRequestArch struct {
	value string
}

type ListImagesRequestArchEnum struct {
	ARM ListImagesRequestArch
}

func GetListImagesRequestArchEnum() ListImagesRequestArchEnum {
	return ListImagesRequestArchEnum{
		ARM: ListImagesRequestArch{
			value: "ARM",
		},
	}
}

func (c ListImagesRequestArch) Value() string {
	return c.value
}

func (c ListImagesRequestArch) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListImagesRequestArch) UnmarshalJSON(b []byte) error {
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

type ListImagesRequestStatus struct {
	value string
}

type ListImagesRequestStatusEnum struct {
	ACTIVE   ListImagesRequestStatus
	INACTIVE ListImagesRequestStatus
}

func GetListImagesRequestStatusEnum() ListImagesRequestStatusEnum {
	return ListImagesRequestStatusEnum{
		ACTIVE: ListImagesRequestStatus{
			value: "ACTIVE",
		},
		INACTIVE: ListImagesRequestStatus{
			value: "INACTIVE",
		},
	}
}

func (c ListImagesRequestStatus) Value() string {
	return c.value
}

func (c ListImagesRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListImagesRequestStatus) UnmarshalJSON(b []byte) error {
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
