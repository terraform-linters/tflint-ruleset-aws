package db_instance_engines

import "testing"

func TestValid(t *testing.T) {
	for _, tc := range []struct {
		name     string
		engine   string
		expected bool
	}{
		{
			name:     "engine in the API model",
			engine:   "postgres",
			expected: true,
		},
		{
			name:     "engine missing from the API model",
			engine:   "sqlserver-dev-se",
			expected: true,
		},
		{
			name:     "retired engine",
			engine:   "oracle-se1",
			expected: true,
		},
		{
			name:     "unknown engine",
			engine:   "aurora-postgres",
			expected: false,
		},
		{
			name:     "empty",
			engine:   "",
			expected: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if result := Valid(tc.engine); result != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, result)
			}
		})
	}
}
