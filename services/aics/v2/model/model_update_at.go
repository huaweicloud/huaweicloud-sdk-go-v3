package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateAt **参数解释**: 资源或操作的更新时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
type UpdateAt struct {
}

func (o UpdateAt) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateAt struct{}"
	}

	return strings.Join([]string{"UpdateAt", string(data)}, " ")
}
