// Command rgb is the unified CLI entrypoint for RGB System V2: it
// dispatches to the validate, generate, and bundle use cases exposed by
// internal/app. With no subcommand, it reports scaffold status.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SergioLacerda/rpg-system-rgb/internal/app"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var repoRootCommands = map[string]func(string) error{
	"validate": app.ValidateDocs,
	"generate": app.GenerateProjections,
	"bundle":   app.BuildBundle,
}

func run(args []string) error {
	if len(args) < 1 {
		fmt.Println(app.Hello())
		return nil
	}

	if fn, ok := repoRootCommands[args[0]]; ok {
		return fn(optionalRepoRoot(args[1:]))
	}

	switch args[0] {
	case "release":
		return runRelease(args[1:])
	case "docs":
		return runDocs(args[1:])
	case "maker":
		return runMaker(args[1:])
	case "encounter":
		return runEncounter(args[1:])
	default:
		return fmt.Errorf("unknown subcommand %q (want validate|generate|bundle|release|docs|maker|encounter)", args[0])
	}
}

func optionalRepoRoot(args []string) string {
	if len(args) >= 1 {
		return args[0]
	}
	return "."
}

//nolint:gocyclo // Mirrors the top-level CLI dispatch shape for docs subcommands.
func runDocs(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing docs subcommand (want pdf|skill|check)")
	}
	switch args[0] {
	case "pdf":
		options, err := parsePDFFlags(args[1:])
		if err != nil {
			return err
		}
		return app.PublishPDFs(options)
	case "skill":
		options, err := parseSkillFlags(args[1:])
		if err != nil {
			return err
		}
		return app.PackageSkill(options)
	case "check":
		options, err := parseDocsCheckFlags(args[1:])
		if err != nil {
			return err
		}
		return app.CheckPublication(options)
	default:
		return fmt.Errorf("unknown docs subcommand %q (want pdf|skill|check)", args[0])
	}
}

func parsePDFFlags(args []string) (app.PDFOptions, error) {
	var options app.PDFOptions
	flags := flag.NewFlagSet("docs pdf", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.PublicDir, "public-dir", "generated/downloads", "public downloads directory")
	flags.StringVar(&options.Basename, "basename", "rgb-system-core-v2", "release artifact basename")
	flags.StringVar(&options.Version, "version", "v2.0", "release version")
	flags.StringVar(&options.SourceEN, "source-en", "", "reviewed English PDF source")
	flags.StringVar(&options.SourcePT, "source-pt-br", "", "reviewed Portuguese PDF source")
	if err := flags.Parse(args); err != nil {
		return app.PDFOptions{}, err
	}
	if flags.NArg() != 0 {
		return app.PDFOptions{}, fmt.Errorf("unexpected docs pdf arguments: %v", flags.Args())
	}
	return options, nil
}

func parseSkillFlags(args []string) (app.SkillOptions, error) {
	var options app.SkillOptions
	flags := flag.NewFlagSet("docs skill", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.SourceDir, "source", "", "skill package source directory")
	flags.StringVar(&options.OutDir, "out", "build/downloads", "skill packages directory")
	flags.StringVar(&options.Name, "name", "", "skill package name")
	flags.StringVar(&options.Version, "version", "", "skill package version")
	if err := flags.Parse(args); err != nil {
		return app.SkillOptions{}, err
	}
	if flags.NArg() != 0 {
		return app.SkillOptions{}, fmt.Errorf("unexpected docs skill arguments: %v", flags.Args())
	}
	return options, nil
}

func parseDocsCheckFlags(args []string) (app.PublicationCheckOptions, error) {
	var options app.PublicationCheckOptions
	flags := flag.NewFlagSet("docs check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.LibraryDir, "library", "build/site", "generated site directory")
	flags.StringVar(&options.PublicDir, "public-dir", "generated/downloads", "public downloads directory")
	flags.StringVar(&options.Basename, "basename", "rgb-system-core-v2", "release artifact basename")
	flags.StringVar(&options.Version, "version", "v2.0", "release version")
	if err := flags.Parse(args); err != nil {
		return app.PublicationCheckOptions{}, err
	}
	if flags.NArg() != 0 {
		return app.PublicationCheckOptions{}, fmt.Errorf("unexpected docs check arguments: %v", flags.Args())
	}
	return options, nil
}

//nolint:gocyclo // Mirrors the top-level CLI dispatch shape for release subcommands.
func runRelease(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing release subcommand (want publish|verify|skill-manifest|skill-check)")
	}
	switch args[0] {
	case "publish":
		cfg, err := parsePDFReleaseConfigFlags("release publish", args[1:])
		if err != nil {
			return err
		}
		return app.PublishPDFRelease(cfg)
	case "verify":
		cfg, err := parsePDFReleaseConfigFlags("release verify", args[1:])
		if err != nil {
			return err
		}
		return app.VerifyPDFRelease(cfg)
	case "skill-manifest":
		paths, err := parseSkillReleaseFlags("release skill-manifest", args[1:])
		if err != nil {
			return err
		}
		return app.WriteSkillManifest(paths)
	case "skill-check":
		paths, err := parseSkillReleaseFlags("release skill-check", args[1:])
		if err != nil {
			return err
		}
		return app.CheckSkillManifest(paths)
	default:
		return fmt.Errorf("unknown release subcommand %q (want publish|verify|skill-manifest|skill-check)", args[0])
	}
}

func parsePDFReleaseConfigFlags(name string, args []string) (app.PDFReleaseConfig, error) {
	cfg := app.DefaultPDFReleaseConfig()
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&cfg.PublicDir, "public-dir", cfg.PublicDir, "public downloads directory")
	flags.StringVar(&cfg.Basename, "basename", cfg.Basename, "release artifact basename")
	flags.StringVar(&cfg.Version, "version", cfg.Version, "release version")
	flags.StringVar(&cfg.SourceEN, "source-en", "", "curated English PDF path")
	flags.StringVar(&cfg.SourcePT, "source-pt-br", "", "curated PT-br PDF path")
	if err := flags.Parse(args); err != nil {
		return app.PDFReleaseConfig{}, err
	}
	if flags.NArg() != 0 {
		return app.PDFReleaseConfig{}, fmt.Errorf("unexpected release arguments: %v", flags.Args())
	}
	return cfg, nil
}

func parseSkillReleaseFlags(name string, args []string) (app.SkillManifestPaths, error) {
	var paths app.SkillManifestPaths
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&paths.PublicDir, "public-dir", "", "public downloads directory")
	flags.StringVar(&paths.Name, "name", "", "skill package name")
	flags.StringVar(&paths.Version, "version", "", "skill package version")
	flags.StringVar(&paths.Manifest, "manifest", "", "skill manifest path")
	flags.StringVar(&paths.Checksums, "checksums", "", "skill SHA256SUMS path")
	if err := flags.Parse(args); err != nil {
		return app.SkillManifestPaths{}, err
	}
	if flags.NArg() != 0 {
		return app.SkillManifestPaths{}, fmt.Errorf("unexpected release arguments: %v", flags.Args())
	}
	return paths, nil
}
