package cmd

import (
	"context"
	"os"
	"regexp"

	"github.com/Nadim147c/fang"
	"github.com/Nadim147c/go-carve/pkg/carve"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var rootCmd = &cobra.Command{
	Use:   "carve",
	Short: "Generate enum for golang",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath := args[0]

		file, err := os.Open(configPath)
		if err != nil {
			return err
		}
		defer file.Close()

		var config carve.Config
		if err := yaml.NewDecoder(file).Decode(&config); err != nil {
			return err
		}

		text, err := carve.Generate(config)
		if err != nil {
			return err
		}

		re := regexp.MustCompile(`\.ya?ml$`)
		outPath := re.ReplaceAllString(configPath, ".go")
		if len(args) > 2 {
			outPath = args[1]
		}

		return os.WriteFile(outPath, text, 0o644)
	},
}

func Execute(v string) {
	err := fang.Execute(
		context.Background(),
		rootCmd,
		fang.WithVersion(v),
		fang.WithoutManpage(),
		fang.WithoutCompletions(),
	)
	if err != nil {
		os.Exit(1)
	}
}
