package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/lyhcode/gandi-cli-go/internal/config"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Save API token to config",
	RunE: func(cmd *cobra.Command, args []string) error {
		token, _ := cmd.Flags().GetString("token")

		if token == "" {
			fmt.Print("Enter your Gandi Personal Access Token: ")
			reader := bufio.NewReader(os.Stdin)
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("reading token: %w", err)
			}
			token = strings.TrimSpace(input)
		}

		if token == "" {
			return fmt.Errorf("token cannot be empty")
		}

		cfg := config.LoadConfig()
		cfg.Auth.PAT = token
		if err := config.SaveConfig(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		fmt.Printf("Token saved to %s\n", config.GetConfigPath())
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove API token from config",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.LoadConfig()
		cfg.Auth.PAT = ""
		if err := config.SaveConfig(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		fmt.Println("Token removed from config.")
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current authentication status",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()

		maskedToken := "(not set)"
		if cfg.Auth.PAT != "" {
			t := cfg.Auth.PAT
			if len(t) > 8 {
				maskedToken = t[:4] + strings.Repeat("*", len(t)-8) + t[len(t)-4:]
			} else {
				maskedToken = strings.Repeat("*", len(t))
			}
		}

		outFmt := cfg.Defaults.Output
		if outFmt == "" {
			outFmt = "table"
		}

		sid := cfg.Defaults.SharingID
		if sid == "" {
			sid = "(not set)"
		}

		fmt.Printf("Config path : %s\n", config.GetConfigPath())
		fmt.Printf("Token       : %s\n", maskedToken)
		fmt.Printf("Sharing ID  : %s\n", sid)
		fmt.Printf("Output      : %s\n", outFmt)
	},
}

var authSetOrgCmd = &cobra.Command{
	Use:   "set-org <org-id>",
	Short: "Set default organization sharing ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.LoadConfig()
		cfg.Defaults.SharingID = args[0]
		if err := config.SaveConfig(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		fmt.Printf("Default sharing ID set to %s\n", args[0])
		return nil
	},
}

func init() {
	authLoginCmd.Flags().StringP("token", "t", "", "API token (will prompt if not provided)")

	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authSetOrgCmd)
}
