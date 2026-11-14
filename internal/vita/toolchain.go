package vita

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/vitadev-go/vitago/internal/project"
)

type Toolchain struct {
	VitaSDK string
	TinyGo  string
	NM      string
	Tools   map[string]string
}

func ResolveToolchain(config project.Config) (Toolchain, error) {
	sdk := config.VitaSDK
	if sdk == "" {
		sdk = os.Getenv("VITASDK")
	}
	if sdk == "" {
		return Toolchain{}, errors.New("VITASDK is not set; set it to the VitaSDK installation directory")
	}
	absSDK, err := filepath.Abs(sdk)
	if err != nil {
		return Toolchain{}, err
	}
	tinyGo := config.TinyGo
	if tinyGo == "" {
		tinyGo = os.Getenv("VITAGO_TINYGO")
	}
	if tinyGo == "" {
		tinyGo = "tinygo"
	}
	resolvedTinyGo, err := resolveExecutable(tinyGo, "")
	if err != nil {
		return Toolchain{}, fmt.Errorf("TinyGo: %w", err)
	}
	preferredDir := filepath.Join(absSDK, "bin")
	nm, err := resolveExecutable("arm-vita-eabi-nm", preferredDir)
	if err != nil {
		return Toolchain{}, fmt.Errorf("arm-vita-eabi-nm: %w", err)
	}
	toolNames := []string{"vita-elf-create", "vita-make-fself", "vita-mksfoex", "vita-pack-vpk"}
	tools := make(map[string]string, len(toolNames))
	for _, name := range toolNames {
		path, err := resolveExecutable(name, preferredDir)
		if err != nil {
			return Toolchain{}, fmt.Errorf("%s: %w", name, err)
		}
		tools[name] = path
	}
	return Toolchain{VitaSDK: absSDK, TinyGo: resolvedTinyGo, NM: nm, Tools: tools}, nil
}

func CheckToolchain(config project.Config, chain Toolchain, output io.Writer) error {
	libDir := filepath.Join(chain.VitaSDK, "arm-vita-eabi", "lib")
	if info, err := os.Stat(libDir); err != nil || !info.IsDir() {
		return fmt.Errorf("VitaSDK stub library directory not found: %s", libDir)
	}
	fmt.Fprintf(output, "VitaSDK: %s\nTinyGo:  %s\n", chain.VitaSDK, chain.TinyGo)
	for _, name := range []string{"vita-elf-create", "vita-make-fself", "vita-mksfoex", "vita-pack-vpk"} {
		fmt.Fprintf(output, "%-17s %s\n", name+":", chain.Tools[name])
	}
	fmt.Fprintf(output, "%-17s %s\n", "arm-vita-eabi-nm:", chain.NM)
	if config.Title != "" {
		for _, library := range allLibraries(config) {
			archive := filepath.Join(libDir, "lib"+library+".a")
			if _, err := os.Stat(archive); err != nil {
				return fmt.Errorf("VitaSDK library %q not found: %s", library, archive)
			}
		}
	}
	return nil
}

func resolveExecutable(name, preferredDir string) (string, error) {
	if filepath.IsAbs(name) || strings.ContainsRune(name, filepath.Separator) {
		path, err := filepath.Abs(name)
		if err != nil {
			return "", err
		}
		if isExecutable(path) {
			return path, nil
		}
		return "", fmt.Errorf("executable not found: %s", path)
	}
	if preferredDir != "" {
		candidate := filepath.Join(preferredDir, name)
		if isExecutable(candidate) {
			return candidate, nil
		}
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return path, nil
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}
