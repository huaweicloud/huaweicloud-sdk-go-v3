package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SkillInstallationItemVo 技能安装状态列表项。
type SkillInstallationItemVo struct {

	// 安装记录ID。
	Id *string `json:"id,omitempty"`

	// 实例ID。
	InstanceId *string `json:"instance_id,omitempty"`

	// 实例名称。
	InstanceName *string `json:"instance_name,omitempty"`

	// 技能ID。
	SkillId *string `json:"skill_id,omitempty"`

	// 技能名称。
	DisplayName *string `json:"display_name,omitempty"`

	// 技能slug。
	Slug *string `json:"slug,omitempty"`

	// 已安装的技能包ID。
	PackageId *string `json:"package_id,omitempty"`

	// 已安装的技能包版本号。
	Version *string `json:"version,omitempty"`

	InstallStatus *InstallStatusEnum `json:"install_status,omitempty"`

	// 安装时间（ISO8601格式，UTC时区）。
	InstalledAt *string `json:"installed_at,omitempty"`

	// 最近一次错误信息。
	LastError *string `json:"last_error,omitempty"`

	// 是否启用。当前版本固定返回 null，启用/禁用能力由独立特性提供。
	Enabled *bool `json:"enabled,omitempty"`
}

func (o SkillInstallationItemVo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SkillInstallationItemVo struct{}"
	}

	return strings.Join([]string{"SkillInstallationItemVo", string(data)}, " ")
}
