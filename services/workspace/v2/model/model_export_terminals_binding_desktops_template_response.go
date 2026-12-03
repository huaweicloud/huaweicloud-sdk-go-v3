package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"io"

	"strings"
)

// ExportTerminalsBindingDesktopsTemplateResponse Response Object
type ExportTerminalsBindingDesktopsTemplateResponse struct {
	HttpStatusCode int           `json:"-"`
	Body           io.ReadCloser `json:"-" type:"stream"`
}

func (o ExportTerminalsBindingDesktopsTemplateResponse) Consume(writer io.Writer) (int64, error) {
	written, err := io.Copy(writer, o.Body)
	defer o.Body.Close()

	return written, err
}

func (o ExportTerminalsBindingDesktopsTemplateResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportTerminalsBindingDesktopsTemplateResponse struct{}"
	}

	return strings.Join([]string{"ExportTerminalsBindingDesktopsTemplateResponse", string(data)}, " ")
}
