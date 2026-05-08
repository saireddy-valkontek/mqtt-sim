package metrics

import (
	"fmt"
	"strings"
)

func ClassifyError(err error) {

	if err == nil {
		return
	}

	msg := strings.ToLower(err.Error())

	switch {

	case strings.Contains(msg, "not authorized"):
		fmt.Println("[AUTH ERROR]", err)

	case strings.Contains(msg, "timeout"):
		fmt.Println("[TIMEOUT]", err)

	case strings.Contains(msg, "connection lost"):
		fmt.Println("[NETWORK]", err)

	case strings.Contains(msg, "broken pipe"):
		fmt.Println("[SOCKET]", err)

	default:
		fmt.Println("[UNKNOWN]", err)
	}
}