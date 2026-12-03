package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"io"

	"strings"
)

// DownloadMetadataResponse Response Object
type DownloadMetadataResponse struct {
	HttpStatusCode int           `json:"-"`
	Body           io.ReadCloser `json:"-" type:"stream"`
}

func (o DownloadMetadataResponse) Consume(writer io.Writer) (int64, error) {
	written, err := io.Copy(writer, o.Body)
	defer o.Body.Close()

	return written, err
}

func (o DownloadMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DownloadMetadataResponse struct{}"
	}

	return strings.Join([]string{"DownloadMetadataResponse", string(data)}, " ")
}
