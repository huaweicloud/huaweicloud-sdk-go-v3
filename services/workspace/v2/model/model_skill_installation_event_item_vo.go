package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SkillInstallationEventItemVo 技能安装事件流水列表项。
type SkillInstallationEventItemVo struct {

	// 事件ID。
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

	// 操作类型：INSTALL/UNINSTALL/UPGRADE/ROLLBACK。
	Action *string `json:"action,omitempty"`

	// 操作结果：SUCCESS/FAILED。
	Result *string `json:"result,omitempty"`

	// 原技能包ID（升级/回滚时有值）。
	FromPackageId *string `json:"from_package_id,omitempty"`

	// 原技能包版本号。
	FromVersion *string `json:"from_version,omitempty"`

	// 目标技能包ID。
	ToPackageId *string `json:"to_package_id,omitempty"`

	// 目标技能包版本号。
	Version *string `json:"version,omitempty"`

	// 失败时的错误信息。
	ErrorMessage *string `json:"error_message,omitempty"`

	// 操作人。
	OperatedBy *string `json:"operated_by,omitempty"`

	// 操作人角色：COMMON/TENANT。
	OperatedRole *string `json:"operated_role,omitempty"`

	// 操作发起时间（ISO8601格式，UTC时区）。
	OperatedAt *string `json:"operated_at,omitempty"`

	// 操作完成时间（ISO8601格式，UTC时区）。
	FinishedAt *string `json:"finished_at,omitempty"`
}

func (o SkillInstallationEventItemVo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SkillInstallationEventItemVo struct{}"
	}

	return strings.Join([]string{"SkillInstallationEventItemVo", string(data)}, " ")
}
