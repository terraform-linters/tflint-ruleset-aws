package aws

import (
	"sync/atomic"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

func Test_NewRunner_sharesClientsAcrossRunners(t *testing.T) {
	// Three providers, two distinct credentials (default + alias "west" share
	// us-east-1, alias "other" uses us-west-2).
	content := `
provider "aws" {
  region     = "us-east-1"
  access_key = "AKID"
  secret_key = "SECRET"
}

provider "aws" {
  alias      = "west"
  region     = "us-east-1"
  access_key = "AKID"
  secret_key = "SECRET"
}

provider "aws" {
  alias      = "other"
  region     = "us-west-2"
  access_key = "AKID"
  secret_key = "SECRET"
}
`

	cases := []struct {
		name      string
		config    *Config
		wantCalls int64
	}{
		{
			name:      "deep check shares clients by credential across runners",
			config:    &Config{DeepCheck: true},
			wantCalls: 2,
		},
		{
			name:      "deep check disabled never builds clients",
			config:    &Config{DeepCheck: false},
			wantCalls: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var count int64
			cache := newClientCache(func(Credentials) (Client, error) {
				atomic.AddInt64(&count, 1)
				return &AwsClient{}, nil
			})

			for range 2 {
				runner := helper.TestRunner(t, map[string]string{"providers.tf": content})
				if _, err := NewRunner(runner, tc.config, cache); err != nil {
					t.Fatalf("unexpected error: %s", err)
				}
			}

			if got := atomic.LoadInt64(&count); got != tc.wantCalls {
				t.Fatalf("expected factory to be called %d times, got %d", tc.wantCalls, got)
			}
		})
	}
}

type contentCallCounter struct {
	tflint.Runner
	moduleContentCalls   int
	resourceContentCalls int
}

func (r *contentCallCounter) GetModuleContent(schema *hclext.BodySchema, opts *tflint.GetModuleContentOption) (*hclext.BodyContent, error) {
	r.moduleContentCalls++
	return r.Runner.GetModuleContent(schema, opts)
}

func (r *contentCallCounter) GetResourceContent(name string, schema *hclext.BodySchema, opts *tflint.GetModuleContentOption) (*hclext.BodyContent, error) {
	r.resourceContentCalls++
	return r.Runner.GetResourceContent(name, schema, opts)
}

func Test_Runner_GetResourceContent(t *testing.T) {
	files := map[string]string{"main.tf": `
resource "aws_instance" "web" {
  instance_type = "t2.micro"
}

resource "aws_s3_bucket" "unused" {
  count  = 0
  bucket = "foo"
}
`}
	schema := &hclext.BodySchema{Attributes: []hclext.AttributeSchema{{Name: "instance_type"}}}

	cases := []struct {
		name          string
		resourceType  string
		opts          *tflint.GetModuleContentOption
		wantHostCalls int
	}{
		{
			name:          "declared type",
			resourceType:  "aws_instance",
			wantHostCalls: 1,
		},
		{
			name:          "type declared with count = 0",
			resourceType:  "aws_s3_bucket",
			wantHostCalls: 1,
		},
		{
			name:          "undeclared type",
			resourceType:  "aws_db_instance",
			wantHostCalls: 0,
		},
		{
			name:          "undeclared type in the root module context",
			resourceType:  "aws_db_instance",
			opts:          &tflint.GetModuleContentOption{ModuleCtx: tflint.RootModuleCtxType},
			wantHostCalls: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, err := helper.TestRunner(t, files).GetResourceContent(tc.resourceType, schema, tc.opts)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			host := &contentCallCounter{Runner: helper.TestRunner(t, files)}
			runner, err := NewRunner(host, &Config{}, newClientCache(NewClient))
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			got, err := runner.GetResourceContent(tc.resourceType, schema, tc.opts)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(hclext.Attribute{}, "Expr")); diff != "" {
				t.Fatalf("content differs from the host's: %s", diff)
			}
			if host.resourceContentCalls != tc.wantHostCalls {
				t.Fatalf("GetResourceContent reached the host %d times, want %d", host.resourceContentCalls, tc.wantHostCalls)
			}
		})
	}
}

func Test_Runner_GetResourceContent_listsResourceTypesOnce(t *testing.T) {
	host := &contentCallCounter{Runner: helper.TestRunner(t, map[string]string{"main.tf": `
resource "aws_instance" "web" {}
`})}
	runner, err := NewRunner(host, &Config{}, newClientCache(NewClient))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	for _, resourceType := range []string{"aws_instance", "aws_db_instance", "aws_s3_bucket"} {
		if _, err := runner.GetResourceContent(resourceType, &hclext.BodySchema{}, nil); err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
	}

	if host.moduleContentCalls != 1 {
		t.Fatalf("GetModuleContent was called %d times, want 1", host.moduleContentCalls)
	}
}
