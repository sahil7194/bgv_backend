package resources

import (
	"bytes"
	"encoding/json"
)

// ChildResource renders a master row with its parent nested under ParentKey,
// e.g. {"id":1,"name":"L1","is_active":true,"team":{"id":1,"name":"T"},...}.
type ChildResource struct {
	ID        int32
	Name      string
	IsActive  bool
	ParentKey string
	Parent    *IDName
	CreatedAt string
	UpdatedAt string
	DeletedAt *string
	// Settings is included only when set (lots).
	Settings json.RawMessage
}

func (c ChildResource) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	fields := []struct {
		key string
		val any
	}{
		{"id", c.ID},
		{"name", c.Name},
		{"is_active", c.IsActive},
		{c.ParentKey, c.Parent},
		{"created_at", c.CreatedAt},
		{"updated_at", c.UpdatedAt},
		{"deleted_at", c.DeletedAt},
	}
	if c.Settings != nil {
		fields = append(fields, struct {
			key string
			val any
		}{"settings", c.Settings})
	}
	for i, f := range fields {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(f.key)
		v, err := json.Marshal(f.val)
		if err != nil {
			return nil, err
		}
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}
