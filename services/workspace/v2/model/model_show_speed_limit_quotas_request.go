package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowSpeedLimitQuotasRequest Request Object
type ShowSpeedLimitQuotasRequest struct {

	// 站点ID，不传则查询所有站点。
	SiteId *string `json:"site_id,omitempty"`

	// 排序字段，支持site_id、create_time、update_time、upload_speed_limit、download_speed_limit、enabled。
	SortKey *ShowSpeedLimitQuotasRequestSortKey `json:"sort_key,omitempty"`

	// 排序方向 desc降序 asc升序
	SortDir *ShowSpeedLimitQuotasRequestSortDir `json:"sort_dir,omitempty"`

	// 用于分页查询，查询的起始记录序号，从0开始。
	Offset *int32 `json:"offset,omitempty"`

	// 用于分页查询，返回数量限制。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ShowSpeedLimitQuotasRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowSpeedLimitQuotasRequest struct{}"
	}

	return strings.Join([]string{"ShowSpeedLimitQuotasRequest", string(data)}, " ")
}

type ShowSpeedLimitQuotasRequestSortKey struct {
	value string
}

type ShowSpeedLimitQuotasRequestSortKeyEnum struct {
	SITE_ID              ShowSpeedLimitQuotasRequestSortKey
	CREATE_TIME          ShowSpeedLimitQuotasRequestSortKey
	UPDATE_TIME          ShowSpeedLimitQuotasRequestSortKey
	UPLOAD_SPEED_LIMIT   ShowSpeedLimitQuotasRequestSortKey
	DOWNLOAD_SPEED_LIMIT ShowSpeedLimitQuotasRequestSortKey
	ENABLED              ShowSpeedLimitQuotasRequestSortKey
}

func GetShowSpeedLimitQuotasRequestSortKeyEnum() ShowSpeedLimitQuotasRequestSortKeyEnum {
	return ShowSpeedLimitQuotasRequestSortKeyEnum{
		SITE_ID: ShowSpeedLimitQuotasRequestSortKey{
			value: "site_id",
		},
		CREATE_TIME: ShowSpeedLimitQuotasRequestSortKey{
			value: "create_time",
		},
		UPDATE_TIME: ShowSpeedLimitQuotasRequestSortKey{
			value: "update_time",
		},
		UPLOAD_SPEED_LIMIT: ShowSpeedLimitQuotasRequestSortKey{
			value: "upload_speed_limit",
		},
		DOWNLOAD_SPEED_LIMIT: ShowSpeedLimitQuotasRequestSortKey{
			value: "download_speed_limit",
		},
		ENABLED: ShowSpeedLimitQuotasRequestSortKey{
			value: "enabled",
		},
	}
}

func (c ShowSpeedLimitQuotasRequestSortKey) Value() string {
	return c.value
}

func (c ShowSpeedLimitQuotasRequestSortKey) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowSpeedLimitQuotasRequestSortKey) UnmarshalJSON(b []byte) error {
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

type ShowSpeedLimitQuotasRequestSortDir struct {
	value string
}

type ShowSpeedLimitQuotasRequestSortDirEnum struct {
	ASC  ShowSpeedLimitQuotasRequestSortDir
	DESC ShowSpeedLimitQuotasRequestSortDir
}

func GetShowSpeedLimitQuotasRequestSortDirEnum() ShowSpeedLimitQuotasRequestSortDirEnum {
	return ShowSpeedLimitQuotasRequestSortDirEnum{
		ASC: ShowSpeedLimitQuotasRequestSortDir{
			value: "asc",
		},
		DESC: ShowSpeedLimitQuotasRequestSortDir{
			value: "desc",
		},
	}
}

func (c ShowSpeedLimitQuotasRequestSortDir) Value() string {
	return c.value
}

func (c ShowSpeedLimitQuotasRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowSpeedLimitQuotasRequestSortDir) UnmarshalJSON(b []byte) error {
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
