package db

// Record 是一行结果，按列名索引。
type Record map[string]any

// Result 是保持顺序的行列表。
type Result []Record
