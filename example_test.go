package health_test

import (
	"context"
	"fmt"

	health "github.com/spatie/laravel-health-go"
)

func ExampleCheckFunc() {
	check := health.CheckFunc(func(ctx context.Context) (health.Result, error) {
		return health.Result{Status: health.OK, ShortSummary: "Index is up to date"}, nil
	})
	result, err := check.Run(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Status, result.Summary())
	// Output: ok Index is up to date
}
