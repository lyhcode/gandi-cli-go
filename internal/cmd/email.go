package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/lyhcode/gandi-cli-go/internal/output"
	"github.com/spf13/cobra"
)

var emailCmd = &cobra.Command{
	Use:   "email",
	Short: "Manage email forwards and mailboxes",
}

// ---- forward subcommand group ----

var emailForwardCmd = &cobra.Command{
	Use:   "forward",
	Short: "Manage email forwards",
}

var emailForwardListCmd = &cobra.Command{
	Use:   "list <domain>",
	Short: "List email forwards",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		raw, err := apiClient.Get("/email/forwards/"+domain, nil)
		if err != nil {
			return err
		}

		var forwards []map[string]any
		if err := json.Unmarshal(raw, &forwards); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		rows := make([]map[string]any, len(forwards))
		for i, f := range forwards {
			destinations := ""
			if dests, ok := f["destinations"].([]any); ok {
				parts := make([]string, len(dests))
				for j, d := range dests {
					parts[j] = fmt.Sprintf("%v", d)
				}
				destinations = strings.Join(parts, ", ")
			}
			rows[i] = map[string]any{
				"source":       f["source"],
				"destinations": destinations,
			}
		}

		columns := []output.Column{
			{Key: "source", Label: "Source"},
			{Key: "destinations", Label: "Destinations"},
		}

		output.Output(rows, outputFormat, columns, nil, fmt.Sprintf("Email Forwards for %s", domain))
		return nil
	},
}

var emailForwardCreateCmd = &cobra.Command{
	Use:   "create <domain> <source> <destinations...>",
	Short: "Create an email forward",
	Args:  cobra.MinimumNArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		source := args[1]
		destinations := args[2:]

		payload := map[string]any{
			"source":       source,
			"destinations": destinations,
		}

		_, err := apiClient.Post("/email/forwards/"+domain, nil, payload)
		if err != nil {
			return err
		}

		fmt.Printf("Forward created: %s -> %s\n", source, strings.Join(destinations, ", "))
		return nil
	},
}

var emailForwardDeleteCmd = &cobra.Command{
	Use:   "delete <domain> <source>",
	Short: "Delete an email forward",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		source := args[1]
		force, _ := cmd.Flags().GetBool("force")

		if !force {
			fmt.Printf("Are you sure you want to delete forward %s@%s? (y/N): ", source, domain)
			reader := bufio.NewReader(os.Stdin)
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("reading input: %w", err)
			}
			input = strings.TrimSpace(strings.ToLower(input))
			if input != "y" && input != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		_, err := apiClient.Delete("/email/forwards/"+domain+"/"+source, nil)
		if err != nil {
			return err
		}

		fmt.Printf("Forward deleted: %s@%s\n", source, domain)
		return nil
	},
}

// ---- mailbox subcommand group ----

var emailMailboxCmd = &cobra.Command{
	Use:   "mailbox",
	Short: "Manage mailboxes",
}

var emailMailboxListCmd = &cobra.Command{
	Use:   "list <domain>",
	Short: "List mailboxes",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		raw, err := apiClient.Get("/email/mailboxes/"+domain, nil)
		if err != nil {
			return err
		}

		var mailboxes []map[string]any
		if err := json.Unmarshal(raw, &mailboxes); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		columns := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "login", Label: "Login"},
			{Key: "address", Label: "Address"},
			{Key: "quota_used", Label: "Quota Used"},
		}

		rows := make([]map[string]any, len(mailboxes))
		for i, mb := range mailboxes {
			rows[i] = map[string]any{
				"id":         mb["id"],
				"login":      mb["login"],
				"address":    mb["address"],
				"quota_used": mb["quota_used"],
			}
		}

		output.Output(rows, outputFormat, columns, nil, fmt.Sprintf("Mailboxes for %s", domain))
		return nil
	},
}

var emailMailboxInfoCmd = &cobra.Command{
	Use:   "info <domain> <mailbox-id>",
	Short: "Show mailbox details",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		mailboxID := args[1]

		raw, err := apiClient.Get("/email/mailboxes/"+domain+"/"+mailboxID, nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "login", Label: "Login"},
			{Key: "address", Label: "Address"},
			{Key: "quota_used", Label: "Quota Used"},
			{Key: "aliases", Label: "Aliases"},
			{Key: "responder", Label: "Responder"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

func init() {
	emailForwardDeleteCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")

	emailForwardCmd.AddCommand(emailForwardListCmd)
	emailForwardCmd.AddCommand(emailForwardCreateCmd)
	emailForwardCmd.AddCommand(emailForwardDeleteCmd)

	emailMailboxCmd.AddCommand(emailMailboxListCmd)
	emailMailboxCmd.AddCommand(emailMailboxInfoCmd)

	emailCmd.AddCommand(emailForwardCmd)
	emailCmd.AddCommand(emailMailboxCmd)
}
