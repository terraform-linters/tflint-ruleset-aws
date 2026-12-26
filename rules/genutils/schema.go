package genutils

import (
	"fmt"

	tfjson "github.com/hashicorp/terraform-json"
)

const awsProvider = "registry.terraform.io/hashicorp/aws"

// LoadProviderSchema reads the schema of the AWS provider from the output of
// terraform providers schema.
func LoadProviderSchema(path string) (*tfjson.ProviderSchema, error) {
	schemas, err := ReadJSON[tfjson.ProviderSchemas](path)
	if err != nil {
		return nil, err
	}
	schema, ok := schemas.Schemas[awsProvider]
	if !ok {
		return nil, fmt.Errorf("no schema for %s in %s", awsProvider, path)
	}

	return schema, nil
}
