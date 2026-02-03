package repo

import (
	"errors"
	"strings"

	drivermysql "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// repo 层统一错误（service/handler 可依赖这些做状态码映射）
var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
)

// IsNotFound：统一判断“记录不存在”
func IsNotFound(err error) bool {
	return err != nil && (errors.Is(err, ErrNotFound) || errors.Is(err, gorm.ErrRecordNotFound))
}

// IsDuplicateKeyError：判断唯一键冲突（MySQL 1062 / SQLSTATE 23000）
func IsDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}

	// 优先走驱动类型（更准确）
	var me *drivermysql.MySQLError
	if errors.As(err, &me) {
		// 1062 = ER_DUP_ENTRY
		if me.Number == 1062 {
			return true
		}
		// SQLState 是 [5]byte
		st := strings.TrimRight(string(me.SQLState[:]), "\x00")
		if st == "23000" {
			return true
		}
	}

	// 兜底：字符串匹配（避免某些包装错误丢类型）
	msg := err.Error()
	return strings.Contains(msg, "Duplicate entry") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "Error 1062") ||
		strings.Contains(msg, "SQLSTATE 23000")
}
