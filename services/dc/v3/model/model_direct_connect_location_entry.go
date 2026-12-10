package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DirectConnectLocationEntry **参数解释：** direct-connect-location专线接入点详情 **取值范围：** 不涉及
type DirectConnectLocationEntry struct {

	// **参数解释：** 专线接入站点资源的ID **取值范围：** 长度不超过36个字符
	Id *string `json:"id,omitempty"`

	// **参数解释：** 专线接入点的名称 **取值范围：** 长度不超过64个字符
	Name *string `json:"name,omitempty"`

	// **参数解释：** Location所属Region **取值范围：** 不涉及
	RegionId *string `json:"region_id,omitempty"`

	// **参数解释：** 专线接入点对应的站点编码 **取值范围：** 长度不超过64个字符
	SiteCode *string `json:"site_code,omitempty"`

	Address *AddressBody `json:"address,omitempty"`

	Locales *LocalesBody `json:"locales,omitempty"`

	// 可支持的运营商列表。
	ProviderList *[]ProviderResponseBody `json:"provider_list,omitempty"`

	// **参数解释：** 专线接入点所属public_border_group **取值范围：** 长度不超过64个字符
	PublicBorderGroup *string `json:"public_border_group,omitempty"`

	// **参数解释：** 地理位置纬度 **取值范围：** 长度不超过36个字符
	Latitude *string `json:"latitude,omitempty"`

	// **参数解释：** 地理位置经度 **取值范围：** 长度不超过36个字符
	Longitude *string `json:"longitude,omitempty"`

	// **参数解释：** 描述信息。 **取值范围：** 长度不超过255个字符
	Description *string `json:"description,omitempty"`

	// **参数解释：** 创建时间。
	CreatedTime *sdktime.SdkTime `json:"created_time,omitempty"`

	// **参数解释：** 更新时间。
	UpdatedTime *sdktime.SdkTime `json:"updated_time,omitempty"`

	// **参数解释：** 接入点内设备可选的端口类型
	AvailablePortSpeeds *[]string `json:"available_port_speeds,omitempty"`

	// **参数解释：** 位置类型 **取值范围：** 长度不超过64个字符
	LocationType *string `json:"location_type,omitempty"`

	// **参数解释：** 城市 **取值范围：** 长度不超过64个字符
	City *string `json:"city,omitempty"`

	// **参数解释：** 支持的region类型 **取值范围：** 长度不超过64个字符
	SupportRegionType *string `json:"support_region_type,omitempty"`
}

func (o DirectConnectLocationEntry) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DirectConnectLocationEntry struct{}"
	}

	return strings.Join([]string{"DirectConnectLocationEntry", string(data)}, " ")
}
