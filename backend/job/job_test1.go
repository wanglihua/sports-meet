package job

func AddTest1Job() {
	addJob("测试1", "*/3 * * * * *", func() error {
		return nil
	})
}
