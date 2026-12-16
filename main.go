package main

import (
	"flag"
	"fmt"
	"os"
)

// see Makefile
var Version = "dev"

type Input struct {
	TemplateBody   []byte
	TagsBody       []byte
	AcceptDefaults bool
	NoPrevious     bool
	ParametersCLI  []string
	ParametersYAML []byte
	Parameters     map[string]string
}

func main() {
	input := &Input{}
	var tplFile, paramFile, tagFile string

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "cfparams %s\n\n", Version)
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [Key=value ...]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Produces JSON suitable for `aws cloudformation` CLI.\n\n")
		flag.PrintDefaults()
	}
	flag.StringVar(&tplFile, "template", "", "CloudFormation YAML template path")
	flag.StringVar(&paramFile, "parameters", "", "Parameters YAML file")
	flag.StringVar(&tagFile, "tags", "", "Tags YAML file")
	flag.BoolVar(&input.AcceptDefaults, "accept-defaults", false, "Accept defaults from CloudFormation template, omit from JSON")
	flag.BoolVar(&input.NoPrevious, "no-previous", false, "Disable UsePreviousValue, fail if a parameter has no default and is not specified")
	flag.Parse()

	input.ParametersCLI = flag.Args()
	j, err := jsonFromFiles(input, tplFile, paramFile, tagFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	_, err = os.Stdout.Write(j)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}

	_, err = os.Stdout.Write([]byte("\n"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}

func jsonFromFiles(input *Input, tplFile, paramFile, tagFile string) ([]byte, error) {
	switch {
	case tagFile != "":
		data, err := os.ReadFile(tagFile)
		if err != nil {
			return nil, fmt.Errorf("cannot read tags file: %s", tagFile)
		}
		input.TagsBody = data
	case tplFile != "":
		data, err := os.ReadFile(tplFile)
		if err != nil {
			return nil, fmt.Errorf("cannot read CloudFormation template: %s", tplFile)
		}
		input.TemplateBody = data
	default:
		return nil, fmt.Errorf("CloudFormation template or tags file required\n    e.g: --template=cloudformation.yaml\n    e.g: --tags=tags-foo.yaml")
	}

	if paramFile != "" {
		data, err := os.ReadFile(paramFile)
		if err != nil {
			return nil, fmt.Errorf("cannot read parameters file: %s", paramFile)
		}
		input.ParametersYAML = data
	}

	j, err := getJsonForInput(input)
	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}
	return j, nil
}

func getJsonForInput(input *Input) ([]byte, error) {
	if len(input.TagsBody) > 0 {
		return getJsonForInputTags(input) // tags.go
	} else {
		return getJsonForInputParams(input) // parameters.go
	}
}
