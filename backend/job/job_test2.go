package job

func AddTest2Job() {
	addJob("测试2", "*/10 * * * * *", func() error {
		return nil
	})
}
