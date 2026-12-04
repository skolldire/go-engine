package table

// SortCondition restricts the sort key. End is required only for BETWEEN.
type SortCondition struct {
	Operator   string
	Value, End any
}

// Sort operators match DynamoDB key condition expressions.
const (
	SortEqual          = "="
	SortLess           = "<"
	SortLessOrEqual    = "<="
	SortGreater        = ">"
	SortGreaterOrEqual = ">="
	SortBetween        = "BETWEEN"
	SortBeginsWith     = "begins_with"
)
