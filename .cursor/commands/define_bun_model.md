Define bun model go struct for following DDL with this example:
```go
type ExampleBunModel struct {
	bun.BaseModel `bun:"table:examples"`

	ID           int64           `bun:"id,pk"`
	TenantID     int64           `bun:"tenant_id,nullzero"`
	MappingID    string          `bun:"mapping_id,nullzero"`
	ExecutionTag string          `bun:"execution_tag,notnull"`
	CreatedAt    time.Time       `bun:"created_at,default:current_timestamp"`
	UpdatedAt    time.Time       `bun:"updated_at,default:current_timestamp"`
}
```

Remember using these data types:
- For primary key, use `bun:"id,pk"`
- For number field, use `int64`
- For status field, use `int32`
- For datetime field, use `time.Time`
- For boolean field, use `bool`
- For string field, use `string`
- For json field, use `json.RawMessage`
- Don't need to specify default value for datetime field

Don't define pointer for field.

If DDL has created_at field, define hook for it.
If DDL has updated_at field, define hook for it.
If DDL has created_by field, define hook for it.

```go
// === Hooks ===

func (m *ExampleBunModel) BeforeAppendModel(ctx context.Context, query bun.Query) error {
	switch q := query.(type) {
	case *bun.InsertQuery:
		m.CreatedAt = time.Now().UTC()
	case *bun.UpdateQuery:
		q.Column("updated_at")
		m.UpdatedAt = time.Now().UTC()
	}
	return nil
}

```