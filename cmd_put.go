package main

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
)

func cmdPut(ctx context.Context, args []string) error {
	fs := newFlagSet("put")
	optQuery := fs.String("query", "", "path/to/query.yaml, which must have name and query")
	fs.Parse(args)

	if *optQuery == "" {
		return fmt.Errorf("--query must be specified")
	}

	def, err := LoadQueryDefinitionFile(*optQuery)
	if err != nil {
		return err
	}

	cfg, err := loadAWSConfig(ctx)
	if err != nil {
		return err
	}
	clLogs := cloudwatchlogs.NewFromConfig(cfg)

	existing, err := resolveQueryDefinition(ctx, clLogs, def)
	if err != nil {
		return err
	}

	in := &cloudwatchlogs.PutQueryDefinitionInput{
		Name:          aws.String(def.Name),
		QueryString:   aws.String(def.Query),
		LogGroupNames: def.LogGroups,
	}
	action := "created"
	if existing != nil {
		in.QueryDefinitionId = existing.QueryDefinitionId
		action = "updated"
		if old := aws.ToString(existing.Name); old != def.Name {
			log.Printf("renaming query definition %q to %q", old, def.Name)
		}
	}

	out, err := clLogs.PutQueryDefinition(ctx, in)
	if err != nil {
		return fmt.Errorf("PutQueryDefinition: %w", err)
	}

	log.Printf("%s query definition %q", action, def.Name)
	fmt.Println(aws.ToString(out.QueryDefinitionId))
	return nil
}
