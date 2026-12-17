package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateCloudConnection 创建云连接实例的详细信息。
type CreateCloudConnection struct {

	// 实例名称。
	Name string `json:"name"`

	// 实例描述。不支持 <>。
	Description *string `json:"description,omitempty"`

	// 实例所属企业项目ID。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// - 参数解释：云连接实例的使用场景，用于标识云连接实例主要服务的业务类型。 - 约束限制：不涉及。 - 取值范围：   - vpc: 虚拟私有云，用于连接VPC网络，实现跨区域VPC互联   - er: 企业路由器 - 默认取值：vpc。
	UsedScene *CreateCloudConnectionUsedScene `json:"used_scene,omitempty"`

	// 实例标签。
	Tags *[]Tag `json:"tags,omitempty"`

	// - 参数解释：云连接实例的同步标签，用于标识需要同步的资源类型。 - 约束限制：不涉及。 - 取值范围：   - gcb: 同步全域互联带宽 - 默认取值：无。
	SyncTag *[]CreateCloudConnectionSyncTag `json:"sync_tag,omitempty"`
}

func (o CreateCloudConnection) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateCloudConnection struct{}"
	}

	return strings.Join([]string{"CreateCloudConnection", string(data)}, " ")
}

type CreateCloudConnectionUsedScene struct {
	value string
}

type CreateCloudConnectionUsedSceneEnum struct {
	VPC CreateCloudConnectionUsedScene
	ER  CreateCloudConnectionUsedScene
}

func GetCreateCloudConnectionUsedSceneEnum() CreateCloudConnectionUsedSceneEnum {
	return CreateCloudConnectionUsedSceneEnum{
		VPC: CreateCloudConnectionUsedScene{
			value: "vpc",
		},
		ER: CreateCloudConnectionUsedScene{
			value: "er",
		},
	}
}

func (c CreateCloudConnectionUsedScene) Value() string {
	return c.value
}

func (c CreateCloudConnectionUsedScene) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateCloudConnectionUsedScene) UnmarshalJSON(b []byte) error {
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

type CreateCloudConnectionSyncTag struct {
	value string
}

type CreateCloudConnectionSyncTagEnum struct {
	GCB CreateCloudConnectionSyncTag
}

func GetCreateCloudConnectionSyncTagEnum() CreateCloudConnectionSyncTagEnum {
	return CreateCloudConnectionSyncTagEnum{
		GCB: CreateCloudConnectionSyncTag{
			value: "gcb",
		},
	}
}

func (c CreateCloudConnectionSyncTag) Value() string {
	return c.value
}

func (c CreateCloudConnectionSyncTag) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateCloudConnectionSyncTag) UnmarshalJSON(b []byte) error {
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
