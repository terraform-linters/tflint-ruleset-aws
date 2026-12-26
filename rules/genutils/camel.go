package genutils

import (
	"regexp"
	"strings"
)

var heading = regexp.MustCompile("(^[A-Za-z])|_([A-Za-z])")

// ToCamel converts a string to CamelCase
func ToCamel(str string) string {
	exceptions := map[string]string{
		"ami":         "AMI",
		"db":          "DB",
		"alb":         "ALB",
		"elb":         "ELB",
		"elasticache": "ElastiCache",
		"iam":         "IAM",
		"ip":          "IP",
		"sql":         "SQL",
		"vm":          "VM",
		"os":          "OS",
		"id":          "ID",
		"tls":         "TLS",
		"oauth":       "OAuth",
		"ttl":         "TTL",
		"api":         "API",
		"uri":         "URI",
		"url":         "URL",
		"http":        "HTTP",
		"ui":          "UI",
		"dns":         "DNS",
		"ssh":         "SSH",
		"acl":         "ACL",
		"xss":         "XSS",
		"docdb":       "DocDB",
		"dynamodb":    "DynamoDB",
		"memorydb":    "MemoryDB",
	}
	parts := strings.Split(str, "_")
	replaced := make([]string, len(parts))
	for i, s := range parts {
		conv, ok := exceptions[s]
		if ok {
			replaced[i] = conv
		} else {
			replaced[i] = s
		}
	}
	str = strings.Join(replaced, "_")

	return heading.ReplaceAllStringFunc(str, func(s string) string {
		return strings.ToUpper(strings.Replace(s, "_", "", -1))
	})
}
