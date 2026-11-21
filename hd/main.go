package main

import (
	"fmt"
	"os"
	"strings"

	"hd/build"
	"hd/core"
	"hd/gen"
)

// go build -o ..\backend\

func main() {
	var err = core.LoadEnvFile()
	if err != nil {
		panic(err)
	}

	var runBuild = false

	if len(os.Args) <= 1 {
		runBuild = true
	}

	var action = ""
	if len(os.Args) >= 2 {
		action = strings.ToLower(os.Args[1])
		if action == "publish" || action == "pub" || action == "p" || action == "build" || action == "b" || action == "dev" || action == "d" {
			runBuild = true
		}
	}

	// 运行开发时编译或者发布编译
	if runBuild {
		build.Build(action)
		return
	}

	var runGen = false
	if len(os.Args) >= 2 && (os.Args[1] == "gen" || os.Args[1] == "g") {
		runGen = true
	}

	var justTableComment = false
	if len(os.Args) >= 2 && (os.Args[1] == "comment" || os.Args[1] == "c") {
		runGen = true
		justTableComment = true
	}

	// 运行代码生成
	if runGen {
		gen.Gen(justTableComment)
		return
	}

	// 不知道运行啥
	panic(fmt.Errorf("未知的命令参数格式"))
}
