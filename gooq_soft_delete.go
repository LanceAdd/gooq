package gooq

import "fmt"

// literalCondition 是带固定 SQL 后缀的字面量条件（如 `col` = 0），不打参数。
type literalCondition struct {
	left   Expression
	suffix string
}

func (literalCondition) isExpression() {}

// SoftDeleteFilter 构造读侧软删匹配条件：时间列 IS NULL，整数列 = 0，布尔列 = false。
func SoftDeleteFilter(field Field[any], localType LocalType) (Expression, error) {
	switch localType {
	case LocalTypeDate, LocalTypeTime, LocalTypeDatetime:
		return field.IsNull(), nil
	case LocalTypeInt, LocalTypeUint, LocalTypeInt32, LocalTypeUint32,
		LocalTypeInt64, LocalTypeUint64, LocalTypeBigInt:
		return &literalCondition{left: field, suffix: " = 0"}, nil
	case LocalTypeBool:
		return &literalCondition{left: field, suffix: " = false"}, nil
	default:
		return nil, unsupportedSoftDeleteType(field.ColumnName(), localType)
	}
}

func unsupportedSoftDeleteType(column string, localType LocalType) error {
	return fmt.Errorf("gooq: soft delete column %q has unsupported type %q", column, localType)
}
