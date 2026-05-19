package formatter

import (
	"fmt"
	"strconv"
	"time"

	"github.com/fatih/color"
	"oot.me/homelab-health/internal/checker"
)

func FormatOutput(results []checker.CheckedResult) (formattedResult string) {
	goodColor := color.New(color.FgGreen)
	badColor := color.New(color.FgRed)
	timeoutColor := color.New(color.FgYellow)
	goodServiceNo := 0

	for _, result := range results {
		code, convErr := strconv.Atoi(result.Status)
		if convErr != nil {
			formattedResult += timeoutColor.Sprintf("🟡 %s\t%s\t%s\t%s\n", result.Service.Name, result.Service.Url, result.Status, result.Latency.Round(time.Millisecond))
		} else if code >= 400 {
			formattedResult += badColor.Sprintf("🔴 %s\t%s\t%s\t%s\n", result.Service.Name, result.Service.Url, result.Status, result.Latency.Round(time.Millisecond))
		} else {
			formattedResult += goodColor.Sprintf("🟢 %s\t%s\t%s\t%s\n", result.Service.Name, result.Service.Url, result.Status, result.Latency.Round(time.Millisecond))
			goodServiceNo++
		}
	}
	formattedResult += fmt.Sprintf("\n%d/%d services UP\n", goodServiceNo, len(results))
	return formattedResult
}
