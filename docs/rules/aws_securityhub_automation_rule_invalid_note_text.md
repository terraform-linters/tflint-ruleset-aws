# aws_securityhub_automation_rule_invalid_note_text

Disallow a Security Hub automation rule note text longer than 512 characters.

## Example

```hcl
resource "aws_securityhub_automation_rule" "example" {
  description = "Suppress a control"
  rule_name   = "example"
  rule_order  = 1

  actions {
    type = "FINDING_FIELDS_UPDATE"

    finding_fields_update {
      note {
        text       = "A NOTE LONGER THAN 512 CHARACTERS"
        updated_by = "terraform"
      }
    }
  }
}
```

```
$ tflint
1 issue(s) found:

Error: The note text is 662 characters long and is limited to 512 characters. (aws_securityhub_automation_rule_invalid_note_text)

  on template.tf line 11:
  11:         text       = "A NOTE LONGER THAN 512 CHARACTERS"
```

## Why

Security Hub rejects a note text longer than 512 characters with `InvalidInputException: Invalid parameter for Action field. data.Note.Text should NOT be longer than 512 characters`. The API model does not declare this limit, so neither Terraform nor the generated rules catch it, and the error only appears at `terraform apply`.

## How To Fix

Shorten the note text to 512 characters or fewer.
