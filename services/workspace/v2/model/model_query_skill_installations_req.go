package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// QuerySkillInstallationsReq 查询技能安装状态请求。
type QuerySkillInstallationsReq struct {

	// 实例ID，查询该实例上所有技能的安装状态。
	InstanceId *string `json:"instance_id,omitempty"`

	// 技能ID，查询该技能在所有实例上的安装状态。
	SkillId *string `json:"skill_id,omitempty"`

	// 技能包ID，精确匹配已安装的技能包。
	PackageId *string `json:"package_id,omitempty"`

	InstallStatus *InstallStatusEnum `json:"install_status,omitempty"`

	// 安装时间起始（ISO8601格式，UTC时区，如 2026-05-01T00:00:00Z）。
	StartTime *string `json:"start_time,omitempty"`

	// 安装时间截止（ISO8601格式，UTC时区，如 2026-05-31T23:59:59Z）。
	EndTime *string `json:"end_time,omitempty"`

	// 偏移量，默认0。
	Offset *int32 `json:"offset,omitempty"`

	// 分页大小，默认20，最大100。
	Limit *int32 `json:"limit,omitempty"`
}

func (o QuerySkillInstallationsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "QuerySkillInstallationsReq struct{}"
	}

	return strings.Join([]string{"QuerySkillInstallationsReq", string(data)}, " ")
}
