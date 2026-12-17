package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"encoding/json"
	"errors"
	"fmt"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/def"
	"os"
	"reflect"

	"strings"
)

type ShowTaskRunningLogRequestBody struct {

	// **参数解释**： 算法的启动时间。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 不涉及
	StartByte *def.MultiPart `json:"start_byte,omitempty"`

	// **参数解释**： 算法的最后更新时间。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 不涉及
	EndByte *def.MultiPart `json:"end_byte,omitempty"`
}

func (o ShowTaskRunningLogRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowTaskRunningLogRequestBody struct{}"
	}

	return strings.Join([]string{"ShowTaskRunningLogRequestBody", string(data)}, " ")
}

func (o *ShowTaskRunningLogRequestBody) UnmarshalJSON(b []byte) error {
	m := make(map[string]interface{})
	err := json.Unmarshal(b, &m)
	if err != nil {
		return err
	}
	t := reflect.TypeOf(o).Elem()
	v := reflect.ValueOf(o).Elem()
	count := v.NumField()
	for i := 0; i < count; i++ {
		jsonTag := t.Field(i).Tag.Get("json")
		jsonName := strings.Split(jsonTag, ",")[0]
		if m[jsonName] == nil && strings.Contains(jsonTag, "omitempty") {
			continue
		}
		field := v.FieldByName(utils.UnderscoreToCamel(jsonName))
		switch v.Field(i).Interface().(type) {
		case *def.FilePart:
			filePath := m[jsonName].(string)
			file, err := os.Open(filePath)
			if err != nil {
				return err
			}
			field.Set(reflect.ValueOf(def.NewFilePart(file)))
		case *def.MultiPart:
			field.Set(reflect.ValueOf(def.NewMultiPart(m[jsonName])))
		default:
			return errors.New(fmt.Sprintf("unmarshal %s failed", m[jsonName]))
		}
	}
	return nil
}
