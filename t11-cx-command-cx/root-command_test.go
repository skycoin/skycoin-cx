package cx

import (
	"bytes"
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// commandHelpFlagArguments returns the ways to give the help flag helpFlag a
// value on the command line, the long name with one and with two dashes,
// with the value apart and after =, and the short form.
func commandHelpFlagArguments(helpFlag *pflag.Flag) [][]string {
	value := "1"
	if helpFlag.Value.Type() == "bool" {
		return [][]string{{"-" + helpFlag.Name}, {"--" + helpFlag.Name}, {"-" + helpFlag.Name + "=true"}, {"--" + helpFlag.Name + "=true"}}
	}
	spellings := [][]string{
		{"-" + helpFlag.Name, value}, {"--" + helpFlag.Name, value},
		{"-" + helpFlag.Name + "=" + value}, {"--" + helpFlag.Name + "=" + value},
	}
	if helpFlag.Shorthand != "" {
		spellings = append(spellings, []string{"-" + helpFlag.Shorthand, value})
	}
	return spellings
}

// Every flag the help of cx shows, and every alias, parses in every
// spelling cx took before its help came from cobra: -name, --name,
// -name=value and the short form.
func TestFunctionalRootCommandFlagsParse(t *testing.T) {
	flagCount := 0
	RootCommand().Flags().VisitAll(func(helpFlag *pflag.Flag) {
		if helpFlag.Name == "help" {
			return
		}
		flagCount++
		for _, spelling := range commandHelpFlagArguments(helpFlag) {
			options := defaultCmdFlags()
			goFlags := flag.NewFlagSet("cx", flag.ContinueOnError)
			goFlags.SetOutput(io.Discard)
			flagsDefine(goFlags, &options)
			args := append(spelling, "prog.cx")
			if err := goFlags.Parse(args); err != nil {
				t.Errorf("cx %s: %v", strings.Join(args, " "), err)
				continue
			}
			if rest := goFlags.Args(); len(rest) != 1 || rest[0] != "prog.cx" {
				t.Errorf("cx %s left %q, want only prog.cx", strings.Join(args, " "), rest)
			}
		}
	})
	for _, alias := range flagAliases {
		options := defaultCmdFlags()
		goFlags := flag.NewFlagSet("cx", flag.ContinueOnError)
		goFlags.SetOutput(io.Discard)
		flagsDefine(goFlags, &options)
		if goFlags.Lookup(alias.flagAliasName) == nil {
			t.Errorf("alias -%s of -%s is not defined", alias.flagAliasName, alias.flagAliasTarget)
		}
	}
	options := defaultCmdFlags()
	goFlags := flag.NewFlagSet("cx", flag.ContinueOnError)
	flagsDefine(goFlags, &options)
	defined := 0
	goFlags.VisitAll(func(*flag.Flag) { defined++ })
	if flagCount != defined-len(flagAliases) {
		t.Fatalf("the help shows %d flags of cx, want %d", flagCount, defined-len(flagAliases))
	}
}

// The single dash aliases set the flag they name.
func TestFunctionalRootCommandAliasesSetTheirFlag(t *testing.T) {
	options := defaultCmdFlags()
	goFlags := flag.NewFlagSet("cx", flag.ContinueOnError)
	flagsDefine(goFlags, &options)
	if err := goFlags.Parse([]string{"-Dp", "5", "-Df", "-hi", "1M", "-hm=2M", "-ss", "3M", "-l", "-r", "-v", "-ast"}); err != nil {
		t.Fatal(err)
	}
	if options.debugProfile != 5 || !options.debugFileAccess || options.initialHeap != "1M" || options.maxHeap != "2M" ||
		options.stackSizeText != "3M" || !options.tokenizeMode || !options.replMode || !options.printVersion || !options.printAST {
		t.Fatalf("aliases gave %+v", options)
	}
}

// Every flag the help of cx build and cx chain shows is a flag their own
// parsers take, not a source file or a call argument. cx build may still
// refuse a flag that needs another one.
func TestFunctionalRootCommandSubcommandFlagsParse(t *testing.T) {
	root := RootCommand()
	for _, name := range []string{buildCommand, chainCommand} {
		command, _, err := root.Find([]string{name})
		if err != nil || command.Name() != name {
			t.Fatalf("cx %s: %v", name, err)
		}
		command.Flags().VisitAll(func(helpFlag *pflag.Flag) {
			for _, spelling := range commandHelpFlagArguments(helpFlag) {
				if helpFlag.Name == "target" {
					spelling[len(spelling)-1] = strings.Replace(spelling[len(spelling)-1], "1", buildTargetCore, 1)
				}
				switch name {
				case buildCommand:
					options, problem := buildOptionsParse(spelling)
					if len(options.buildOptionsCompile) != 0 || strings.Contains(problem, "needs a value") {
						t.Errorf("cx build %s: problem %q, compile arguments %q", strings.Join(spelling, " "), problem, options.buildOptionsCompile)
					}
				case chainCommand:
					options, problem := chainOptionsParse(spelling)
					if problem != "" || len(options.chainOptionsRest) != 0 {
						t.Errorf("cx chain %s: problem %q, rest %q", strings.Join(spelling, " "), problem, options.chainOptionsRest)
					}
				}
			}
		})
	}
}

// The help of cx has the banner, the version line, the commands and the
// flags with their short forms.
func TestFunctionalRootCommandHelp(t *testing.T) {
	var help bytes.Buffer
	root := RootCommand()
	root.SetOut(&help)
	if err := root.Help(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		commandVersionLine(), " built with go", "Usage:\n  cx [flags] [source-files]", "Available Commands:",
		"\n  build ", "\n  chain ", "\n  shell ", "\n  help ",
		"-l, --lexer", "-v, --version", "-r, --repl", "-h, --help", "--heap-max string", "Also -hm.", "Also -Dp.",
	} {
		if !strings.Contains(help.String(), want) {
			t.Errorf("cx --help has no %q:\n%s", want, help.String())
		}
	}
	if strings.Contains(help.String(), "[=true|false]") || strings.Contains(help.String(), "alias for") {
		t.Errorf("cx --help lists the aliases or the bool values as flags:\n%s", help.String())
	}
}

// Another program can add the cx tree under its own root, as skywire adds
// the skycoin tree, and the paths of its commands start with that root.
func TestFunctionalRootCommandMounts(t *testing.T) {
	parent := &cobra.Command{Use: "skywire"}
	parent.AddCommand(RootCommand())
	command, _, err := parent.Find([]string{"cx", "build", "-o", "x", "prog.cx"})
	if err != nil || command.CommandPath() != "skywire cx build" {
		t.Fatalf("found %v, %v", command, err)
	}
	var help bytes.Buffer
	command.SetOut(&help)
	if err := command.Help(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help.String(), "skywire cx build [cx flags]") {
		t.Fatalf("help of the mounted cx build:\n%s", help.String())
	}
}

// skywire cx --help and skywire cx version --help print the help of the
// mounted root, whose usage starts with skywire, not that of a new cx root.
func TestFunctionalRootCommandMountedHelpFlag(t *testing.T) {
	t.Cleanup(func() { commandRootRunning = nil })
	parent := &cobra.Command{Use: "skywire"}
	parent.AddCommand(RootCommand())
	for _, args := range [][]string{{"cx"}, {"cx", "version"}, {"cx", "build"}} {
		command, _, err := parent.Find(args)
		if err != nil {
			t.Fatal(err)
		}
		commandRootRunning = commandRootOf(command)
		var help bytes.Buffer
		commandRootRunning.SetOut(&help)
		commandHelpPrint()
		if !strings.Contains(help.String(), "skywire cx [flags] [source-files]") {
			t.Errorf("help of skywire %s --help:\n%s", strings.Join(args, " "), help.String())
		}
	}
}
