package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/lyhcode/gandi-cli-go/internal/output"
	"github.com/spf13/cobra"
)

var certCmd = &cobra.Command{
	Use:   "cert",
	Short: "Manage SSL certificates",
}

var certListCmd = &cobra.Command{
	Use:   "list",
	Short: "List issued certificates",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		q := url.Values{}
		if cn, _ := cmd.Flags().GetString("cn"); cn != "" {
			q.Set("cn", cn)
		}
		if status, _ := cmd.Flags().GetString("status"); status != "" {
			q.Set("status", status)
		}
		if page, _ := cmd.Flags().GetInt("page"); page > 0 {
			q.Set("page", fmt.Sprintf("%d", page))
		}
		if perPage, _ := cmd.Flags().GetInt("per-page"); perPage > 0 {
			q.Set("per_page", fmt.Sprintf("%d", perPage))
		}

		raw, err := apiClient.Get("/certificate/issued-certs", q)
		if err != nil {
			return err
		}

		var certs []map[string]any
		if err := json.Unmarshal(raw, &certs); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		columns := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "cn", Label: "Common Name"},
			{Key: "status", Label: "Status"},
			{Key: "package", Label: "Package"},
			{Key: "dates", Label: "Dates"},
		}

		// Flatten for display
		rows := make([]map[string]any, len(certs))
		for i, c := range certs {
			rows[i] = map[string]any{
				"id":      c["id"],
				"cn":      c["cn"],
				"status":  c["status"],
				"package": c["package"],
			}
			if dates, ok := c["dates"].(map[string]any); ok {
				rows[i]["dates"] = fmt.Sprintf("%v - %v", dates["created_at"], dates["ends_at"])
			} else {
				rows[i]["dates"] = ""
			}
		}

		output.Output(rows, outputFormat, columns, nil, "Certificates")
		return nil
	},
}

var certInfoCmd = &cobra.Command{
	Use:   "info <cert-id>",
	Short: "Show certificate details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		raw, err := apiClient.Get("/certificate/issued-certs/"+args[0], nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "id", Label: "ID"},
			{Key: "cn", Label: "Common Name"},
			{Key: "status", Label: "Status"},
			{Key: "package", Label: "Package"},
			{Key: "altnames", Label: "Alt Names"},
			{Key: "dates", Label: "Dates"},
			{Key: "csr", Label: "CSR"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

func init() {
	certListCmd.Flags().String("cn", "", "Filter by common name")
	certListCmd.Flags().String("status", "", "Filter by status")
	certListCmd.Flags().Int("page", 0, "Page number")
	certListCmd.Flags().Int("per-page", 0, "Results per page")

	certCmd.AddCommand(certListCmd)
	certCmd.AddCommand(certInfoCmd)
}
