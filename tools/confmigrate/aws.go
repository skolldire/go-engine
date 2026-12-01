package main

import (
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

var awsServices = map[string]string{
	"s3": "storage", "sqs": "queue", "sns": "pubsub",
	"ses": "mail", "ssm": "secrets", "dynamodb": "table",
}

func nestAWS(root *yaml.Node, report io.Writer) (bool, error) {
	var aws *yaml.Node
	changed := false
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value != "aws" {
			continue
		}
		aws = root.Content[i+1]
		if aws.Kind != yaml.MappingNode {
			return false, fmt.Errorf("aws settings must be a map")
		}
		if !isNestedAWS(aws) {
			aws = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{scalar("session"), aws}}
			root.Content[i+1] = aws
			changed = true
		}
		break
	}
	pairs := root.Content[:0]
	for i := 0; i < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		service, ok := awsServices[key.Value]
		if !ok {
			pairs = append(pairs, key, value)
			continue
		}
		if aws == nil {
			aws = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		if mapValue(aws, service) != nil {
			return false, fmt.Errorf("section collision: aws.%s", service)
		}
		key.Value = service
		aws.Content = append(aws.Content, key, value)
		_, _ = fmt.Fprintln(report, "moved AWS instances to aws."+service)
		changed = true
	}
	root.Content = pairs
	if aws != nil && mapValue(root, "aws") == nil {
		root.Content = append(root.Content, scalar("aws"), aws)
	}
	return changed, nil
}

func isNestedAWS(n *yaml.Node) bool {
	for _, section := range []string{"session", "storage", "queue", "pubsub", "mail", "secrets", "table", "auth", "function"} {
		if mapValue(n, section) != nil {
			return true
		}
	}
	return false
}
