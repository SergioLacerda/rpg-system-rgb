package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/SergioLacerda/rpg-system-rgb/internal/app"
)

type encounterRunOptions struct {
	File   string
	Format string
}

func runEncounter(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing encounter subcommand (want run)")
	}
	if args[0] != "run" {
		return fmt.Errorf("unknown encounter subcommand %q (want run)", args[0])
	}
	opts, err := parseEncounterRunFlags(args[1:])
	if err != nil {
		return err
	}
	out, err := app.RunEncounterFile(opts.File, opts.Format)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func parseEncounterRunFlags(args []string) (encounterRunOptions, error) {
	var opts encounterRunOptions
	flags := flag.NewFlagSet("encounter run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.File, "file", "", "path to encounter JSON file")
	flags.StringVar(&opts.Format, "format", "text", "output format: text|json")
	if err := flags.Parse(args); err != nil {
		return encounterRunOptions{}, err
	}
	if flags.NArg() != 0 {
		return encounterRunOptions{}, fmt.Errorf("unexpected encounter run arguments: %v", flags.Args())
	}
	if opts.File == "" {
		return encounterRunOptions{}, fmt.Errorf("encounter run requires --file")
	}
	if opts.Format != "text" && opts.Format != "json" {
		return encounterRunOptions{}, fmt.Errorf("unknown encounter run format %q (want text|json)", opts.Format)
	}
	return opts, nil
}
