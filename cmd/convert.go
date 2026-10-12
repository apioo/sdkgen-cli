package cmd

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/apioo/sdkgen-cli/sdk"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(convertCmd)
}

var convertCmd = &cobra.Command{
	Use:   "convert SCHEMA_FILE",
	Short: "Reads a schema file and converts it to the latest TypeAPI specification format",
	Long:  `Reads the provided schema file and converts it to the latest TypeAPI specification format, more information about TypeAPI at https://typeapi.org/`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var client = sdkClient.GetClient()

		var schemaFile = args[0]

		targetFile, err := filepath.Abs(schemaFile)
		if err != nil {
			log.Fatal(err)
		}

		jsonFile, err := readFile(targetFile)
		if err != nil {
			log.Fatal(err)
		}

		var schema = json.RawMessage{}
		err = json.Unmarshal(jsonFile, &schema)
		if err != nil {
			log.Fatal(err)
		}

		payload := sdk.Passthru{}
		payload["raw"] = schema

		var config = make(map[string]any)
		jsonConfig, err := json.Marshal(config)
		if err != nil {
			log.Fatal(err)
		}

		var base64Config = base64.StdEncoding.EncodeToString(jsonConfig)

		response := tryToGenerate(client, "spec-typeapi", payload, "", base64Config, "", 0)

		if response.Output == "" {
			fmt.Println("Could not convert specification")
			os.Exit(1)
		}

		var rawOutput = []byte(response.Output)

		if !json.Valid(rawOutput) {
			fmt.Println("Conversion returned invalid JSON: " + response.Output)
			os.Exit(1)
		}

		err = os.WriteFile(targetFile, rawOutput, 0644)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Conversion successful!")
		os.Exit(0)
	},
}
