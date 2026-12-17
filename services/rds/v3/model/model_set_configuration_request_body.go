package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type SetConfigurationRequestBody struct {

	// 备份方式 - EBACKUP - PHYSICALBACKUP
	DefaultBackupMethod *string `json:"default_backup_method,omitempty"`

	// 是否启用备机备份 - true：启用备机备份。 - false：不启用备机备份。
	EnableStandbyBackup *bool `json:"enable_standby_backup,omitempty"`
}

func (o SetConfigurationRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SetConfigurationRequestBody struct{}"
	}

	return strings.Join([]string{"SetConfigurationRequestBody", string(data)}, " ")
}
