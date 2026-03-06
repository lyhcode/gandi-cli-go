package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/lyhcode/gandi-cli-go/internal/output"
	"github.com/spf13/cobra"
)

var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "Manage organizations",
}

var orgListCmd = &cobra.Command{
	Use:   "list",
	Short: "List organizations",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		q := url.Values{}
		if name, _ := cmd.Flags().GetString("name"); name != "" {
			q.Set("name", name)
		}
		if page, _ := cmd.Flags().GetInt("page"); page > 0 {
			q.Set("page", fmt.Sprintf("%d", page))
		}
		if perPage, _ := cmd.Flags().GetInt("per-page"); perPage > 0 {
			q.Set("per_page", fmt.Sprintf("%d", perPage))
		}

		raw, err := apiClient.Get("/organization/organizations", q)
		if err != nil {
			return err
		}

		var orgs []map[string]any
		if err := json.Unmarshal(raw, &orgs); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		columns := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "name", Label: "Name"},
			{Key: "type", Label: "Type"},
			{Key: "sharing_id", Label: "Sharing ID"},
		}

		rows := make([]map[string]any, len(orgs))
		for i, o := range orgs {
			rows[i] = map[string]any{
				"id":         o["id"],
				"name":       o["name"],
				"type":       o["type"],
				"sharing_id": o["sharing_id"],
			}
		}

		output.Output(rows, outputFormat, columns, nil, "Organizations")
		return nil
	},
}

var orgInfoCmd = &cobra.Command{
	Use:   "info <org-id>",
	Short: "Show organization details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		raw, err := apiClient.Get("/organization/organizations/"+args[0], nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "name", Label: "Name"},
			{Key: "type", Label: "Type"},
			{Key: "sharing_id", Label: "Sharing ID"},
			{Key: "orgname", Label: "Org Name"},
			{Key: "firstname", Label: "First Name"},
			{Key: "lastname", Label: "Last Name"},
			{Key: "email", Label: "Email"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

var orgWhoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show current user info",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		raw, err := apiClient.Get("/organization/user-info", nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "username", Label: "Username"},
			{Key: "email", Label: "Email"},
			{Key: "firstname", Label: "First Name"},
			{Key: "lastname", Label: "Last Name"},
			{Key: "lang", Label: "Language"},
			{Key: "sharing_id", Label: "Sharing ID"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

func init() {
	orgListCmd.Flags().String("name", "", "Filter by organization name")
	orgListCmd.Flags().Int("page", 0, "Page number")
	orgListCmd.Flags().Int("per-page", 0, "Results per page")

	orgCmd.AddCommand(orgListCmd)
	orgCmd.AddCommand(orgInfoCmd)
	orgCmd.AddCommand(orgWhoamiCmd)
}
