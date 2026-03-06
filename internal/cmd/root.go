package cmd

import (
	"fmt"
	"os"

	"github.com/lyhcode/gandi-cli-go/internal/client"
	"github.com/lyhcode/gandi-cli-go/internal/config"
	"github.com/spf13/cobra"
)

var (
	outputFormat string
	apiToken     string
	sharingID    string
	useSandbox   bool
	apiClient    *client.Client
	appConfig    config.Config
)

var rootCmd = &cobra.Command{
	Use:   "gandi",
	Short: "Gandi CLI - Manage your Gandi resources",
	Long:  "A command-line interface for managing Gandi domains, DNS, certificates, email, and organizations.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load config file
		appConfig = config.LoadConfig()

		// Resolve token: flag > env > config
		if apiToken == "" {
			apiToken = os.Getenv("GANDI_PAT")
		}
		if apiToken == "" {
			apiToken = appConfig.Auth.PAT
		}

		// Resolve sharing ID: flag > env > config
		if sharingID == "" {
			sharingID = os.Getenv("GANDI_SHARING_ID")
		}
		if sharingID == "" {
			sharingID = appConfig.Defaults.SharingID
		}

		// Resolve output format: flag > config
		if !cmd.Flags().Changed("output") {
			if appConfig.Defaults.Output != "" {
				outputFormat = appConfig.Defaults.Output
			}
		}

		// Create API client (token may be empty for auth commands)
		apiClient = client.NewClient(apiToken, sharingID, useSandbox)

		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, plain")
	rootCmd.PersistentFlags().StringVar(&apiToken, "token", "", "Gandi API token (env: GANDI_PAT)")
	rootCmd.PersistentFlags().StringVar(&sharingID, "sharing-id", "", "Organization sharing ID (env: GANDI_SHARING_ID)")
	rootCmd.PersistentFlags().BoolVar(&useSandbox, "sandbox", false, "Use Gandi Sandbox API")

	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(domainCmd)
	rootCmd.AddCommand(dnsCmd)
	rootCmd.AddCommand(certCmd)
	rootCmd.AddCommand(emailCmd)
	rootCmd.AddCommand(orgCmd)
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// requireToken checks that an API token is set and returns an error if not.
func requireToken() error {
	if apiToken == "" {
		return fmt.Errorf("API token required. Set via --token, GANDI_PAT env var, or run 'gandi auth login'")
	}
	return nil
}
