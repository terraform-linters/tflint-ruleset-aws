package aws

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/logger"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// Runner is a wrapper of RPC client for inserting custom actions for AWS provider.
type Runner struct {
	tflint.Runner
	PluginConfig *Config
	AwsClients   map[string]Client

	resourceTypes map[string]bool
}

// NewRunner returns a custom AWS runner.
func NewRunner(runner tflint.Runner, config *Config, cache *clientCache) (*Runner, error) {
	clients := map[string]Client{
		"aws": nil,
	}
	if config.DeepCheck {
		credentials, err := GetCredentialsFromProvider(runner)
		if err != nil {
			return nil, err
		}
		if _, ok := credentials["aws"]; !ok {
			credentials["aws"] = Credentials{}
		}
		for k, cred := range credentials {
			client, err := cache.get(cred.Merge(config.toCredentials()))
			if err != nil {
				return nil, err
			}
			clients[k] = client
		}
	}

	return &Runner{
		Runner:       runner,
		PluginConfig: config,
		AwsClients:   clients,
	}, nil
}

// GetResourceContent returns an empty result without a round trip to the host for a resource
// type that the module does not declare.
func (r *Runner) GetResourceContent(name string, inner *hclext.BodySchema, opts *tflint.GetModuleContentOption) (*hclext.BodyContent, error) {
	if opts == nil || opts.ModuleCtx == tflint.SelfModuleCtxType {
		if r.resourceTypes == nil {
			// Unexpanded, so that no expression is evaluated and every declared resource is listed.
			content, err := r.Runner.GetModuleContent(&hclext.BodySchema{
				Blocks: []hclext.BlockSchema{
					{Type: "resource", LabelNames: []string{"type", "name"}, Body: &hclext.BodySchema{}},
				},
			}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
			if err != nil {
				return nil, err
			}
			r.resourceTypes = map[string]bool{}
			for _, resource := range content.Blocks {
				r.resourceTypes[resource.Labels[0]] = true
			}
		}
		if !r.resourceTypes[name] {
			return &hclext.BodyContent{Blocks: []*hclext.Block{}}, nil
		}
	}

	return r.Runner.GetResourceContent(name, inner, opts)
}

func (r *Runner) AwsClient(attributes hclext.Attributes) (Client, error) {
	provider := "aws"
	if attr, exists := attributes["provider"]; exists {
		providerConfigRef, diags := DecodeProviderConfigRef(attr.Expr, "provider")
		if diags.HasErrors() {
			logger.Error("parse resource provider attribute: %s", diags)
			return nil, diags
		}
		if providerConfigRef.Alias != "" {
			provider = providerConfigRef.Alias
		} else {
			provider = providerConfigRef.Name
		}
	}

	awsClient, ok := r.AwsClients[provider]
	if !ok {
		return nil, fmt.Errorf("aws provider %s isn't found", provider)
	}

	return awsClient, nil
}

// EachStringSliceExprs iterates an evaluated value and the corresponding expression
// If the given expression is a static list, get an expression for each value
// If not, the given expression is used as it is
func (r *Runner) EachStringSliceExprs(expr hcl.Expression, proc func(val string, expr hcl.Expression)) error {
	var vals []string
	err := r.EvaluateExpr(expr, func(v []string) error {
		vals = v
		return nil
	}, nil)
	if err != nil {
		return err
	}

	exprs, diags := hcl.ExprList(expr)
	if diags.HasErrors() {
		logger.Debug("Expr is not static list: %s", diags)
		for range vals {
			exprs = append(exprs, expr)
		}
	}

	for idx, val := range vals {
		proc(val, exprs[idx])
	}
	return nil
}
