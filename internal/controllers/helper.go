package controllers

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func getUserIDFromCtx(c *fiber.Ctx) (string, bool) {
	if c == nil {
		return "", false
	}
	v := c.Locals("user_id")
	if v == nil {
		return "", false
	}
	// common cases: string, []byte, numeric (float64/int)
	switch t := v.(type) {
	case string:
		if t == "" {
			return "", false
		}
		return t, true
	case []byte:
		s := string(t)
		if s == "" {
			return "", false
		}
		return s, true
	case int:
		return strconv.Itoa(t), true
	case int64:
		return strconv.FormatInt(t, 10), true
	case float64:
		// jwt lib sometimes decodes numbers as float64 for numeric sub
		return strconv.FormatInt(int64(t), 10), true
	default:
		// fallback: try fmt.Sprintf
		s := fmt.Sprintf("%v", v)
		if s == "" || s == "<nil>" {
			return "", false
		}
		return s, true
	}
}
