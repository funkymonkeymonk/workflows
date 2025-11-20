package workflows

import (
	"context"
	"time"

	"go.temporal.io/sdk/workflow"
)

// HelloWorldWorkflow is a sample Temporal workflow
func HelloWorldWorkflow(ctx workflow.Context, name string) (string, error) {
	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 60,
	}
	ctx = workflow.WithActivityOptions(ctx, options)

	var result string
	err := workflow.ExecuteActivity(ctx, HelloWorldActivity, name).Get(ctx, &result)
	return result, err
}

// HelloWorldActivity is a sample Temporal activity
func HelloWorldActivity(ctx context.Context, name string) (string, error) {
	return "Hello " + name + "!", nil
}