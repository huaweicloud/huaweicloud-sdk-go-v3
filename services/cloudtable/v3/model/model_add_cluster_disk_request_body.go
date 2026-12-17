package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AddClusterDiskRequestBody **参数解释**：增加磁盘数量请求体。 **约束限制**：instance_type 与 disk_num 必填；不支持 disk_size。 **取值范围**：见各属性说明。 **默认取值**：不涉及。
type AddClusterDiskRequestBody struct {

	// **参数解释**：增加磁盘的节点类型。 **约束限制**：必填；当前仅 StarRocks 集群支持增加磁盘，只能指定 backend。 **取值范围**：backend。 **默认取值**：不涉及。
	InstanceType AddClusterDiskRequestBodyInstanceType `json:"instance_type"`

	// **参数解释**：增加后的磁盘总数。 **约束限制**：必填，必须大于当前磁盘数；单节点磁盘总数不超过 10 块，且新增磁盘数量不能超过账号云硬盘配额的可用量。 **取值范围**：1-10，实际取值受当前磁盘数与云硬盘配额约束。 **默认取值**：不涉及。
	DiskNum int32 `json:"disk_num"`
}

func (o AddClusterDiskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddClusterDiskRequestBody struct{}"
	}

	return strings.Join([]string{"AddClusterDiskRequestBody", string(data)}, " ")
}

type AddClusterDiskRequestBodyInstanceType struct {
	value string
}

type AddClusterDiskRequestBodyInstanceTypeEnum struct {
	BACKEND AddClusterDiskRequestBodyInstanceType
}

func GetAddClusterDiskRequestBodyInstanceTypeEnum() AddClusterDiskRequestBodyInstanceTypeEnum {
	return AddClusterDiskRequestBodyInstanceTypeEnum{
		BACKEND: AddClusterDiskRequestBodyInstanceType{
			value: "backend",
		},
	}
}

func (c AddClusterDiskRequestBodyInstanceType) Value() string {
	return c.value
}

func (c AddClusterDiskRequestBodyInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AddClusterDiskRequestBodyInstanceType) UnmarshalJSON(b []byte) error {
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
