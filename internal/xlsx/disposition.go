package xlsx

import "server/internal/attach"

func Disposition(fileName string) string {
	return attach.Disposition(fileName, ".xlsx")
}
