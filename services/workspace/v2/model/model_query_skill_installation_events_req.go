package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// QuerySkillInstallationEventsReq 查询技能安装事件流水请求。
type QuerySkillInstallationEventsReq struct {

	// 实例ID，查询该实例上所有技能的安装事件。
	InstanceId *string `json:"instance_id,omitempty"`

	// 技能ID，查询该技能在所有实例上的安装事件。
	SkillId *string `json:"skill_id,omitempty"`

	// 技能包ID，同时匹配 from_package_id 和 to_package_id。
	PackageId *string `json:"package_id,omitempty"`

	// 操作类型过滤。枚举值：INSTALL-安装，UNINSTALL-卸载，UPGRADE-升级，ROLLBACK-回滚
	Action *QuerySkillInstallationEventsReqAction `json:"action,omitempty"`

	// 操作结果过滤。枚举值：SUCCESS-成功，FAILED-失败
	Result *QuerySkillInstallationEventsReqResult `json:"result,omitempty"`

	// 操作发起时间起始（ISO8601格式，UTC时区）。
	StartTime *string `json:"start_time,omitempty"`

	// 操作发起时间截止（ISO8601格式，UTC时区）。
	EndTime *string `json:"end_time,omitempty"`

	// 偏移量，默认0。
	Offset *int32 `json:"offset,omitempty"`

	// 分页大小，默认20，最大100。
	Limit *int32 `json:"limit,omitempty"`
}

func (o QuerySkillInstallationEventsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "QuerySkillInstallationEventsReq struct{}"
	}

	return strings.Join([]string{"QuerySkillInstallationEventsReq", string(data)}, " ")
}

type QuerySkillInstallationEventsReqAction struct {
	value string
}

type QuerySkillInstallationEventsReqActionEnum struct {
	INSTALL   QuerySkillInstallationEventsReqAction
	UNINSTALL QuerySkillInstallationEventsReqAction
	UPGRADE   QuerySkillInstallationEventsReqAction
	ROLLBACK  QuerySkillInstallationEventsReqAction
}

func GetQuerySkillInstallationEventsReqActionEnum() QuerySkillInstallationEventsReqActionEnum {
	return QuerySkillInstallationEventsReqActionEnum{
		INSTALL: QuerySkillInstallationEventsReqAction{
			value: "INSTALL",
		},
		UNINSTALL: QuerySkillInstallationEventsReqAction{
			value: "UNINSTALL",
		},
		UPGRADE: QuerySkillInstallationEventsReqAction{
			value: "UPGRADE",
		},
		ROLLBACK: QuerySkillInstallationEventsReqAction{
			value: "ROLLBACK",
		},
	}
}

func (c QuerySkillInstallationEventsReqAction) Value() string {
	return c.value
}

func (c QuerySkillInstallationEventsReqAction) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *QuerySkillInstallationEventsReqAction) UnmarshalJSON(b []byte) error {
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

type QuerySkillInstallationEventsReqResult struct {
	value string
}

type QuerySkillInstallationEventsReqResultEnum struct {
	SUCCESS QuerySkillInstallationEventsReqResult
	FAILED  QuerySkillInstallationEventsReqResult
}

func GetQuerySkillInstallationEventsReqResultEnum() QuerySkillInstallationEventsReqResultEnum {
	return QuerySkillInstallationEventsReqResultEnum{
		SUCCESS: QuerySkillInstallationEventsReqResult{
			value: "SUCCESS",
		},
		FAILED: QuerySkillInstallationEventsReqResult{
			value: "FAILED",
		},
	}
}

func (c QuerySkillInstallationEventsReqResult) Value() string {
	return c.value
}

func (c QuerySkillInstallationEventsReqResult) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *QuerySkillInstallationEventsReqResult) UnmarshalJSON(b []byte) error {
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
