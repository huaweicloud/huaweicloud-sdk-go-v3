package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExportImagesRequest Request Object
type ExportImagesRequest struct {

	// 产品镜像的操作系统类型，如Windows。
	OsType *string `json:"os_type,omitempty"`

	// 产品镜像的操作系统版本，如Windows 11。
	OsVersion *string `json:"os_version,omitempty"`

	// 镜像类型。 -public  公共镜像 -private  私有镜像
	ImageType string `json:"image_type"`

	// 镜像用途。 -CloudApps 云应用 -Desktop  云桌面 -Both  云应用和云桌面
	BusinessType *string `json:"business_type,omitempty"`

	// 镜像系统类型,如Windows。
	Platform *string `json:"platform,omitempty"`

	// 镜像架构：x86。
	Architecture *string `json:"architecture,omitempty"`

	// 套餐系列。
	PackageType *string `json:"package_type,omitempty"`

	// 镜像名称。
	Name *string `json:"name,omitempty"`

	// 镜像Id。
	Id *string `json:"id,omitempty"`

	// 镜像组ID。
	ImageGroupId *string `json:"image_group_id,omitempty"`

	// 镜像id列表。
	ImageIds *string `json:"image_ids,omitempty"`

	// 镜像状态。
	Status *string `json:"status,omitempty"`

	// 企业项目。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// 周期类型。
	PeriodType *int32 `json:"period_type,omitempty"`

	// 是否是GPU类型的规格。
	IsGpu *bool `json:"is_gpu,omitempty"`

	// 支持的GPU类型。
	SupportGpuType *string `json:"support_gpu_type,omitempty"`

	// 是否为vdi模式。
	IsVdi *bool `json:"is_vdi,omitempty"`

	// 市场镜像的产品id。
	ProductId *string `json:"product_id,omitempty"`

	// 市场镜像的产品code。
	ProductCode *string `json:"product_code,omitempty"`

	// 规格ID。
	FlavorId *string `json:"flavor_id,omitempty"`

	// 每页数量，范围0-100，默认100。
	Limit *int32 `json:"limit,omitempty"`

	// 偏移量,默认0。
	Offset *int32 `json:"offset,omitempty"`

	// Agent版本，支持按照Agent版本筛选镜像。
	AgentVersion *string `json:"agent_version,omitempty"`

	// 用于排序，表示按照哪个字段排序。取值为镜像属性name、created_at字段，默认为name。
	SortField *string `json:"sort_field,omitempty"`

	// 用于排序，表示升序还是降序，取值为asc和desc。与sort_field一起组合使用，默认为升序asc。
	SortType *string `json:"sort_type,omitempty"`

	// 语言类型。 * `zh-cn` - 中文 * `en-us` - 英文
	Language *ExportImagesRequestLanguage `json:"language,omitempty"`
}

func (o ExportImagesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportImagesRequest struct{}"
	}

	return strings.Join([]string{"ExportImagesRequest", string(data)}, " ")
}

type ExportImagesRequestLanguage struct {
	value string
}

type ExportImagesRequestLanguageEnum struct {
	ZH_CN ExportImagesRequestLanguage
	EN_US ExportImagesRequestLanguage
}

func GetExportImagesRequestLanguageEnum() ExportImagesRequestLanguageEnum {
	return ExportImagesRequestLanguageEnum{
		ZH_CN: ExportImagesRequestLanguage{
			value: "zh-cn",
		},
		EN_US: ExportImagesRequestLanguage{
			value: "en-us",
		},
	}
}

func (c ExportImagesRequestLanguage) Value() string {
	return c.value
}

func (c ExportImagesRequestLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExportImagesRequestLanguage) UnmarshalJSON(b []byte) error {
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
