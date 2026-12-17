package model

import (
	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"strings"
)

// CloudConnection 云连接实例。
type CloudConnection struct {

	// 实例ID。
	Id string `json:"id"`

	// 实例名称。
	Name string `json:"name"`

	// 实例描述。不支持 <>。
	Description *string `json:"description,omitempty"`

	// 实例所属账号ID。
	DomainId string `json:"domain_id"`

	// 实例所属企业项目ID。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// 实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
	CreatedAt *sdktime.SdkTime `json:"created_at"`

	// 实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
	UpdatedAt *sdktime.SdkTime `json:"updated_at"`

	// 实例标签。
	Tags *[]Tag `json:"tags,omitempty"`

	// - 参数解释：云连接实例的使用场景，用于标识云连接实例主要服务的业务类型。 - 约束限制：不涉及。 - 取值范围：   - vpc: 虚拟私有云，用于连接VPC网络，实现跨区域VPC互联   - er: 企业路由器 - 默认取值：vpc。
	UsedScene *CloudConnectionUsedScene `json:"used_scene,omitempty"`

	// - 参数解释：云连接实例的同步标签，用于标识需要同步的资源类型。 - 约束限制：不涉及。 - 取值范围：   - gcb: 同步全域互联带宽 - 默认取值：无。
	SyncTag *[]CloudConnectionSyncTag `json:"sync_tag,omitempty"`

	// 云连接实例的状态。ACTIVE：表示状态可用。
	Status *CloudConnectionStatus `json:"status,omitempty"`

	// 云连接实例的管理状态。
	AdminStateUp *bool `json:"admin_state_up,omitempty"`

	// 云连接实例关联网络实例的个数。
	NetworkInstanceNumber *int32 `json:"network_instance_number,omitempty"`

	// 云连接实例关联带宽包的个数。
	BandwidthPackageNumber *int32 `json:"bandwidth_package_number,omitempty"`

	// 云连接实例关联域间带宽的个数。
	InterRegionBandwidthNumber *int32 `json:"inter_region_bandwidth_number,omitempty"`
}

func (o CloudConnection) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CloudConnection struct{}"
	}

	return strings.Join([]string{"CloudConnection", string(data)}, " ")
}

type CloudConnectionUsedScene struct {
	value string
}

type CloudConnectionUsedSceneEnum struct {
	VPC CloudConnectionUsedScene
	ER  CloudConnectionUsedScene
}

func GetCloudConnectionUsedSceneEnum() CloudConnectionUsedSceneEnum {
	return CloudConnectionUsedSceneEnum{
		VPC: CloudConnectionUsedScene{
			value: "vpc",
		},
		ER: CloudConnectionUsedScene{
			value: "er",
		},
	}
}

func (c CloudConnectionUsedScene) Value() string {
	return c.value
}

func (c CloudConnectionUsedScene) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CloudConnectionUsedScene) UnmarshalJSON(b []byte) error {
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

type CloudConnectionSyncTag struct {
	value string
}

type CloudConnectionSyncTagEnum struct {
	GCB CloudConnectionSyncTag
}

func GetCloudConnectionSyncTagEnum() CloudConnectionSyncTagEnum {
	return CloudConnectionSyncTagEnum{
		GCB: CloudConnectionSyncTag{
			value: "gcb",
		},
	}
}

func (c CloudConnectionSyncTag) Value() string {
	return c.value
}

func (c CloudConnectionSyncTag) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CloudConnectionSyncTag) UnmarshalJSON(b []byte) error {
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

type CloudConnectionStatus struct {
	value string
}

type CloudConnectionStatusEnum struct {
	ACTIVE CloudConnectionStatus
}

func GetCloudConnectionStatusEnum() CloudConnectionStatusEnum {
	return CloudConnectionStatusEnum{
		ACTIVE: CloudConnectionStatus{
			value: "ACTIVE",
		},
	}
}

func (c CloudConnectionStatus) Value() string {
	return c.value
}

func (c CloudConnectionStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CloudConnectionStatus) UnmarshalJSON(b []byte) error {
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
