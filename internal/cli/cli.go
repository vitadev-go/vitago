package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/vitadev-go/vitago/internal/project"
	"github.com/vitadev-go/vitago/internal/vita"
)

const version = "0.1.0"

func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		usage(stderr)
		return errors.New("a command is required")
	}
	switch args[0] {
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, "vitago", version)
		return nil
	case "help", "--help", "-h":
		usage(stdout)
		return nil
	case "init":
		return initProject(args[1:], stdout)
	case "doctor":
		return doctor(args[1:], stdout, stderr)
	case "build":
		return build(args[1:], stdout, stderr)
	case "clean":
		return clean(args[1:], stdout, stderr)
	default:
		usage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage(output io.Writer) {
	fmt.Fprintln(output, "vitago builds and packages TinyGo applications for PlayStation Vita.")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Usage:")
	fmt.Fprintln(output, "  vitago init")
	fmt.Fprintln(output, "  vitago doctor [-config vitago.json]")
	fmt.Fprintln(output, "  vitago build [-v] [-config vitago.json] [package]")
	fmt.Fprintln(output, "  vitago clean [-config vitago.json]")
	fmt.Fprintln(output, "  vitago version")
}

func initProject(args []string, output io.Writer) error {
	if len(args) != 0 {
		return errors.New("usage: vitago init")
	}
	if _, err := os.Stat(project.DefaultFile); err == nil {
		return fmt.Errorf("%s already exists", project.DefaultFile)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := project.WriteStarter(project.DefaultFile); err != nil {
		return err
	}
	fmt.Fprintf(output, "Created %s. Set a unique title_id and title before building.\n", project.DefaultFile)
	return nil
}

func doctor(args []string, stdout, stderr io.Writer) error {
	set := flag.NewFlagSet("doctor", flag.ContinueOnError)
	set.SetOutput(stderr)
	configPath := set.String("config", project.DefaultFile, "project configuration file")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("usage: vitago doctor [-config vitago.json]")
	}
	config := project.Config{}
	if _, err := os.Stat(*configPath); err == nil {
		loaded, _, err := project.Load(*configPath)
		if err != nil {
			return err
		}
		config = loaded
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	chain, err := vita.ResolveToolchain(config)
	if err != nil {
		return err
	}
	return vita.CheckToolchain(config, chain, stdout)
}

func build(args []string, stdout, stderr io.Writer) error {
	set := flag.NewFlagSet("build", flag.ContinueOnError)
	set.SetOutput(stderr)
	configPath := set.String("config", project.DefaultFile, "project configuration file")
	verbose := set.Bool("v", false, "print commands as they run")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() > 1 {
		return errors.New("usage: vitago build [-v] [-config vitago.json] [package]")
	}
	config, root, err := project.Load(*configPath)
	if err != nil {
		return err
	}
	if set.NArg() == 1 {
		config.Package = set.Arg(0)
	}
	chain, err := vita.ResolveToolchain(config)
	if err != nil {
		return err
	}
	if err := vita.CheckToolchain(config, chain, stdout); err != nil {
		return err
	}
	return vita.Build(config, root, chain, *verbose, stdout)
}

func clean(args []string, stdout, stderr io.Writer) error {
	set := flag.NewFlagSet("clean", flag.ContinueOnError)
	set.SetOutput(stderr)
	configPath := set.String("config", project.DefaultFile, "project configuration file")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 0 {
		return errors.New("usage: vitago clean [-config vitago.json]")
	}
	config, root, err := project.Load(*configPath)
	if err != nil {
		return err
	}
	return vita.Clean(config, root, stdout)
}
