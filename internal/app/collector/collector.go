package collector

import "context"

/***************************************
 * Using strategy pattern for different
 * collectors for screen monitor
****************************************/
type ICollector interface {
	Collect(ctx context.Context) error
}
