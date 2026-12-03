package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// VolumeProductInfo 磁盘产品信息。
type VolumeProductInfo struct {

	// 产品ID。
	ResourceSpecCode *string `json:"resource_spec_code,omitempty"`

	// 磁盘类型： - SATA: 普通IO磁盘 - SAS：高IO磁盘 - SSD：超高IO磁盘
	VolumeType *string `json:"volume_type,omitempty"`

	// 产品类型：workspace。
	VolumeProductType *string `json:"volume_product_type,omitempty"`

	// 磁盘套餐可用性状态： - CREATE_AND_EXPAND: 支持创建和扩容 - EXPAND_ONLY: 仅支持扩容（不允许新创建） - NONE: 不可用（已下架）
	SupportMode *VolumeProductInfoSupportMode `json:"support_mode,omitempty"`

	// 资源类型。
	ResourceType *string `json:"resource_type,omitempty"`

	// 云服务类型。
	CloudServiceType *string `json:"cloud_service_type,omitempty"`

	// 该磁盘支持的专有域id（domainId）。
	DomainIds *[]string `json:"domain_ids,omitempty"`

	// 磁盘名称。
	Name *[]I18nLanguage `json:"name,omitempty"`

	// 产品状态，normal：正常、sellout：售空。
	Status *string `json:"status,omitempty"`

	Iops *Iops `json:"iops,omitempty"`

	Throughput *Throughput `json:"throughput,omitempty"`
}

func (o VolumeProductInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "VolumeProductInfo struct{}"
	}

	return strings.Join([]string{"VolumeProductInfo", string(data)}, " ")
}

type VolumeProductInfoSupportMode struct {
	value string
}

type VolumeProductInfoSupportModeEnum struct {
	CREATE_AND_EXPAND VolumeProductInfoSupportMode
	EXPAND_ONLY       VolumeProductInfoSupportMode
	NONE              VolumeProductInfoSupportMode
}

func GetVolumeProductInfoSupportModeEnum() VolumeProductInfoSupportModeEnum {
	return VolumeProductInfoSupportModeEnum{
		CREATE_AND_EXPAND: VolumeProductInfoSupportMode{
			value: "CREATE_AND_EXPAND",
		},
		EXPAND_ONLY: VolumeProductInfoSupportMode{
			value: "EXPAND_ONLY",
		},
		NONE: VolumeProductInfoSupportMode{
			value: "NONE",
		},
	}
}

func (c VolumeProductInfoSupportMode) Value() string {
	return c.value
}

func (c VolumeProductInfoSupportMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *VolumeProductInfoSupportMode) UnmarshalJSON(b []byte) error {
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
