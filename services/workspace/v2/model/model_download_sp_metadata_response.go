package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"io"

	"strings"
)

// DownloadSpMetadataResponse Response Object
type DownloadSpMetadataResponse struct {
	HttpStatusCode int           `json:"-"`
	Body           io.ReadCloser `json:"-" type:"stream"`
}

func (o DownloadSpMetadataResponse) Consume(writer io.Writer) (int64, error) {
	written, err := io.Copy(writer, o.Body)
	defer o.Body.Close()

	return written, err
}

func (o DownloadSpMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DownloadSpMetadataResponse struct{}"
	}

	return strings.Join([]string{"DownloadSpMetadataResponse", string(data)}, " ")
}
