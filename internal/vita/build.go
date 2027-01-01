package vita

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vitadev-go/vitago/internal/project"
)

var runtimeSymbols = []string{
	"sceIoWrite", "sceIoRead", "sceKernelGetProcessTimeWide",
	"sceKernelDelayThread", "sceKernelExitProcess",
	"sceKernelAllocMemBlock", "sceKernelGetMemBlockBase",
	"sceKernelFreeMemBlock", "sceKernelGetThreadId",
	"sceKernelGetThreadInfo", "memcpy", "memmove", "memset",
}

var runtimeLibraries = []string{
	"SceIofilemgr_stub", "SceLibKernel_stub", "SceKernelThreadMgr_stub",
	"SceSysmem_stub", "SceLibc_stub",
}

func Build(config project.Config, root string, chain Toolchain, verbose bool, output io.Writer) error {
	buildDir := filepath.Join(root, config.BuildDir)
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	elfPath := filepath.Join(buildDir, config.Output+".elf")
	velfPath := filepath.Join(buildDir, config.Output+".velf")
	ebootPath := filepath.Join(buildDir, "eboot.bin")
	sfoPath := filepath.Join(buildDir, "param.sfo")
	vpkPath := filepath.Join(buildDir, config.Output+".vpk")
	ldflags, err := tinyGoLinkFlags(config, chain)
	if err != nil {
		return err
	}
	tinyGoArgs := []string{"build", "-buildvcs=false", "-target=" + config.Target, "-ldflags=" + ldflags, "-o", elfPath, config.Package}
	env := environmentWithVitaSDK(chain.VitaSDK)
	if err := runCommand(chain.TinyGo, tinyGoArgs, root, env, verbose, output); err != nil {
		return fmt.Errorf("TinyGo build: %w", err)
	}
	if err := runCommand(chain.Tools["vita-elf-create"], []string{elfPath, velfPath}, root, env, verbose, output); err != nil {
		return err
	}
	if err := runCommand(chain.Tools["vita-make-fself"], []string{velfPath, ebootPath}, root, env, verbose, output); err != nil {
		return err
	}
	if err := runCommand(chain.Tools["vita-mksfoex"], []string{"-s", "TITLE_ID=" + config.TitleID, "-s", "APP_VER=" + config.Version, config.Title, sfoPath}, root, env, verbose, output); err != nil {
		return err
	}
	packArgs := []string{"-s", sfoPath, "-b", ebootPath}
	for _, file := range config.Files {
		sourcePath := filepath.Join(root, filepath.FromSlash(file.Source))
		if _, err := os.Stat(sourcePath); err != nil {
			return fmt.Errorf("VPK file source %q: %w", file.Source, err)
		}
		packArgs = append(packArgs, "-a", sourcePath+"="+file.Destination)
	}
	packArgs = append(packArgs, vpkPath)
	if err := runCommand(chain.Tools["vita-pack-vpk"], packArgs, root, env, verbose, output); err != nil {
		return err
	}
	fmt.Fprintf(output, "Built %s\n", vpkPath)
	return nil
}

func Clean(config project.Config, root string, output io.Writer) error {
	buildPath := filepath.Join(root, config.BuildDir)
	if err := os.RemoveAll(buildPath); err != nil {
		return err
	}
	fmt.Fprintf(output, "Removed %s\n", buildPath)
	return nil
}

func tinyGoLinkFlags(config project.Config, chain Toolchain) (string, error) {
	libDir := filepath.Join(chain.VitaSDK, "arm-vita-eabi", "lib")
	external := []string{"-L", libDir}
	appSymbols, err := symbolsFromLibraries(config.Libraries, libDir, chain.NM)
	if err != nil {
		return "", err
	}
	for _, symbol := range unique(append(append([]string{}, runtimeSymbols...), appSymbols...)) {
		external = append(external, "-u", symbol)
	}
	for _, library := range allLibraries(config) {
		external = append(external, "-l"+library)
	}
	external = append(external, config.LinkerFlags...)
	quoted := make([]string, len(external))
	for i, arg := range external {
		if strings.ContainsAny(arg, "'\"\n\r") {
			return "", fmt.Errorf("cannot quote linker argument %q", arg)
		}
		if strings.ContainsAny(arg, " \t") {
			quoted[i] = "\"" + arg + "\""
		} else {
			quoted[i] = arg
		}
	}
	return "-extldflags '" + strings.Join(quoted, " ") + "'", nil
}

func symbolsFromLibraries(libraries []string, libDir, nm string) ([]string, error) {
	var symbols []string
	for _, library := range libraries {
		archive := filepath.Join(libDir, "lib"+library+".a")
		command := exec.Command(nm, "-g", "--defined-only", archive)
		output, err := command.Output()
		if err != nil {
			return nil, fmt.Errorf("read symbols from %s: %w", archive, err)
		}
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			typeCode, symbol := fields[len(fields)-2], fields[len(fields)-1]
			if len(typeCode) == 1 && strings.ContainsRune("TtWw", rune(typeCode[0])) {
				symbols = append(symbols, symbol)
			}
		}
	}
	return unique(symbols), nil
}

func allLibraries(config project.Config) []string {
	return unique(append(append([]string{}, runtimeLibraries...), config.Libraries...))
}

func unique(items []string) []string {
	seen := make(map[string]bool, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}

func environmentWithVitaSDK(sdk string) []string {
	env := os.Environ()
	path := filepath.Join(sdk, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
	return setEnvironment(env, "VITASDK", sdk, "PATH", path)
}

func setEnvironment(env []string, keyValues ...string) []string {
	for i := 0; i+1 < len(keyValues); i += 2 {
		key, value := keyValues[i], keyValues[i+1]
		prefix := key + "="
		found := false
		for j, item := range env {
			if strings.HasPrefix(item, prefix) {
				env[j] = prefix + value
				found = true
				break
			}
		}
		if !found {
			env = append(env, prefix+value)
		}
	}
	return env
}

func runCommand(name string, args []string, dir string, env []string, verbose bool, output io.Writer) error {
	if verbose {
		quoted := []string{strconv.Quote(name)}
		for _, arg := range args {
			quoted = append(quoted, strconv.Quote(arg))
		}
		fmt.Fprintln(output, "$", strings.Join(quoted, " "))
	}
	command := exec.Command(name, args...)
	command.Dir = dir
	command.Env = env
	command.Stdout = output
	command.Stderr = output
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return nil
}
