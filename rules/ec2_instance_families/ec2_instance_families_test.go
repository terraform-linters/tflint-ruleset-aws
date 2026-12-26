package ec2_instance_families

import "testing"

func TestPreviousGeneration(t *testing.T) {
	for _, tc := range []struct {
		name         string
		instanceType string
		expected     bool
	}{
		{
			name:         "family on the documentation page",
			instanceType: "m4.large",
			expected:     true,
		},
		{
			name:         "family that AWS removed from the page",
			instanceType: "cc2.8xlarge",
			expected:     true,
		},
		{
			name:         "current generation family",
			instanceType: "m5.large",
			expected:     false,
		},
		{
			name:         "current generation family with a previous generation variant",
			instanceType: "p3.2xlarge",
			expected:     false,
		},
		{
			name:         "previous generation variant",
			instanceType: "p3dn.24xlarge",
			expected:     true,
		},
		{
			name:         "empty",
			instanceType: "",
			expected:     false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if result := PreviousGeneration(tc.instanceType); result != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, result)
			}
		})
	}
}
