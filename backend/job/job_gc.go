package job

import "runtime"

func AddGcJob() {
	addJob("golang GC", "0 0 */1 * * *", func() error {
		runtime.GC()
		return nil
	})
}
