package worker

import "time"

func calculateBackoff(
	retry int,
) time.Duration {

	return time.Second *
		time.Duration(1<<retry)
}
