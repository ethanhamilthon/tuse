package widget

import (
	"fmt"
	"strconv"
	"strings"

	"tusev3/internal/entities"
)

const (
	thousand    = 1000
	million     = 1000000
	unknownHit  = "h—"
	inMark      = "↑"
	outMark     = "↓"
	contextMark = "c"
)

func Tokens(n int64) string {
	scale, suffix := int64(thousand), "k"
	if n < scale {
		return strconv.FormatInt(n, 10)
	}
	if n >= million {
		scale, suffix = million, "m"
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/float64(scale)), ".0") + suffix
}

func UsageFields(u entities.Usage, models map[string]entities.ModelInfo, model string) []string {
	hit := unknownHit
	if !u.CacheUnknown && u.In > 0 {
		hit = fmt.Sprintf("h%.0f%%", 100*float64(u.Cached)/float64(u.In))
	}
	fields := []string{inMark + Tokens(u.In), outMark + Tokens(u.Out), hit}
	if spent, ok := u.Price(models, model); ok {
		fields = append(fields, fmt.Sprintf("$%.2f", spent))
	}
	return fields
}

func ContextField(n, limit int64) string {
	field := contextMark + Tokens(n)
	if limit > 0 {
		field += "/" + Tokens(limit)
	}
	return field
}
