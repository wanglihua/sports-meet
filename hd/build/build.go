package build

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

// exeName is the file produced by `go build` and executed by this runner.
const exeName = "sport.exe"
const goBuildDir = "d:/Projects/sport/backend"
const pnpmBuildDir = "d:/Projects/sport/frontend"

func Build(action string) {
	var dev = action == "" || action == "dev" || action == "d"
	var build = action == "build" || action == "b"
	var pub = action == "publish" || action == "pub" || action == "p"

	exePath := filepath.Join(goBuildDir, exeName)
	runPath := exePath
	if !filepath.IsAbs(runPath) && !strings.ContainsRune(runPath, filepath.Separator) {
		runPath = "." + string(filepath.Separator) + runPath
	}

	// build or publish
	if pub || build {
		var appVersion = time.Now().Format("200601021504")
		var appConfigFile = filepath.Join(goBuildDir, "config", "app_cfg.go")
		var appConfigTemplate = `package config

const appVersion = "%s"
const appMode = "%s"
`
		// appVersion 测试开发时的值是 debug, 发布时是具体的 发布时间戳

		// appMode 可能的值有 test debug release
		// test    用于运行单元测试
		// debug   用于调试开发
		// release 用户正式发布

		var appConfigContentRelease = fmt.Sprintf(appConfigTemplate, appVersion, "release")
		err := os.WriteFile(appConfigFile, []byte(appConfigContentRelease), 0644)
		if err != nil {
			panic(err)
		}

		if !pnpmBuild(pnpmBuildDir) {
			fmt.Println("pnpm build failed")
		}

		if !goBuild(goBuildDir) {
			fmt.Println("go build failed")
		}

		var appConfigContentDebug = fmt.Sprintf(appConfigTemplate, "debug", "test")
		err = os.WriteFile(appConfigFile, []byte(appConfigContentDebug), 0644)
		if err != nil {
			panic(err)
		}

		if pub == false && build == true {
			fmt.Println("pnpm and go build success")
		}

		if pub {
			var pubFileName = fmt.Sprintf("sport_%s.7z", appVersion)
			cmd := exec.Command("7z", "a", pubFileName, exePath)
			cmd.Dir = goBuildDir
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				fmt.Printf("7z compress error, %v\n", err)
				return
			}

			fmt.Printf("publish file ready: %s\n", pubFileName)
		}

		return
	}

	if dev {
		fmt.Println("[dev build tool] commands: r = rebuild & restart, q = quit")

		commands := make(chan string, 2)
		go readCommands(commands)

		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, os.Interrupt)

		for {
			if !goBuild(goBuildDir) {
				fmt.Println("go build failed; press r to rebuild, q to quit")
				if !waitForCommand(commands) {
					return
				}
				continue
			}

			app := startApp(runPath)
			if app == nil {
				fmt.Println("[dev build tool] press r to retry, q to quit")
				if !waitForCommand(commands) {
					return
				}
				continue
			}
			fmt.Println("[dev build tool] running; press r to rebuild & restart, q to quit")

		restartLoop:
			for {
				select {
				case err := <-app.done:
					if err != nil {
						fmt.Printf("[dev build tool] %s exited: %v\n", exeName, err)
					} else {
						fmt.Printf("[dev build tool] %s exited\n", exeName)
					}
				case cmd := <-commands:
					switch strings.ToLower(cmd) {
					case "r":
						stopApp(app)
						break restartLoop
					case "q":
						stopApp(app)
						return
					case "":
						// blank line, ignore
					default:
						fmt.Println("[dev build tool] unknown command (r = restart, q = quit)")
					}
				case <-interrupt:
					stopApp(app)
					return
				}
			}
		}
	}
}

// goBuild runs `go build -ldflags "-s -w -H windowsgui" -o cube.exe .` in dir and reports whether it succeeded.
func goBuild(buildDir string) bool {
	start := time.Now()

	// -trimpath -ldflags "-s -w -H windowsgui" -H windowsgui 做 windows 窗口时很有用
	cmd := exec.Command("go", "build", "-tags", "nomsgpack", "-trimpath", "-ldflags", "-s -w", "-o", exeName, ".")
	cmd.Dir = buildDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("[go build] FAILED after %v: %v\n", time.Since(start).Round(time.Millisecond), err)
		return false
	}
	fmt.Printf("[go build] OK after %v\n", time.Since(start).Round(time.Millisecond))
	return true
}

// appProc tracks a running build result.
type appProc struct {
	cmd    *exec.Cmd
	done   chan error    // receives Wait()'s result exactly once
	exited chan struct{} // closed once Wait() has returned
}

// startApp starts exe and returns a handle to it, or nil if it failed.
func startApp(exe string) *appProc {
	cmd := exec.Command(exe)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// cmd.Stdin is left nil on purpose: the built program reads from the null
	// device so the runner keeps full control of the console for r/q.
	c := &appProc{cmd: cmd, done: make(chan error, 1), exited: make(chan struct{})}
	if err := cmd.Start(); err != nil {
		fmt.Printf("[dev build tool] failed to start %s: %v\n", exe, err)
		return nil
	}
	go func() {
		err := cmd.Wait()
		c.done <- err
		close(c.exited)
	}()
	return c
}

// stopApp terminates the child and blocks until it is fully reaped, so the
// exe file is no longer locked (important on Windows) before a rebuild.
func stopApp(c *appProc) {
	if c == nil || c.cmd.Process == nil {
		return
	}
	_ = c.cmd.Process.Kill()
	<-c.exited
}

func pnpmBuild(buildDir string) bool {
	start := time.Now()
	cmd := exec.Command("pnpm", "build")
	cmd.Dir = buildDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("[pnpm build] FAILED after %v: %v\n", time.Since(start).Round(time.Millisecond), err)
		return false
	}
	fmt.Printf("[pnpm build] OK after %v\n", time.Since(start).Round(time.Millisecond))
	return true
}

// readCommands forwards console lines to commands until stdin reaches EOF,
// after which it queues a quit so scripted input ends cleanly.
func readCommands(commands chan<- string) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var err = scanner.Err()
		if err != nil {
			panic(err)
		}

		commands <- strings.TrimSpace(scanner.Text())
	}
	select {
	case commands <- "q":
	default:
	}
}

// waitForCommand blocks until the user types r (returns true) or q (returns false).
func waitForCommand(commands <-chan string) bool {
	for {
		switch strings.ToLower(<-commands) {
		case "r":
			return true
		case "q":
			return false
		}
	}
}
