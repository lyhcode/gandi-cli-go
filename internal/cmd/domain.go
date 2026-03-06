package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/lyhcode/gandi-cli-go/internal/output"
	"github.com/spf13/cobra"
)

var domainCmd = &cobra.Command{
	Use:   "domain",
	Short: "Manage domains",
}

var domainListCmd = &cobra.Command{
	Use:   "list",
	Short: "List domains",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		q := url.Values{}
		if fqdn, _ := cmd.Flags().GetString("fqdn"); fqdn != "" {
			q.Set("fqdn", fqdn)
		}
		if page, _ := cmd.Flags().GetInt("page"); page > 0 {
			q.Set("page", fmt.Sprintf("%d", page))
		}
		if perPage, _ := cmd.Flags().GetInt("per-page"); perPage > 0 {
			q.Set("per_page", fmt.Sprintf("%d", perPage))
		}

		raw, err := apiClient.Get("/domain/domains", q)
		if err != nil {
			return err
		}

		var domains []map[string]any
		if err := json.Unmarshal(raw, &domains); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		columns := []output.Column{
			{Key: "fqdn", Label: "Domain"},
			{Key: "status", Label: "Status"},
			{Key: "dates.registry_ends_at", Label: "Expires"},
			{Key: "autorenew", Label: "Autorenew"},
		}

		// Flatten nested fields for table display
		flat := make([]map[string]any, len(domains))
		for i, d := range domains {
			flat[i] = map[string]any{
				"fqdn":   d["fqdn"],
				"status": flatJoin(d["status"]),
			}
			if dates, ok := d["dates"].(map[string]any); ok {
				flat[i]["dates.registry_ends_at"] = dates["registry_ends_at"]
			} else {
				flat[i]["dates.registry_ends_at"] = ""
			}
			if ar, ok := d["autorenew"]; ok {
				flat[i]["autorenew"] = ar
			} else {
				flat[i]["autorenew"] = ""
			}
		}

		output.Output(flat, outputFormat, columns, nil, "Domains")
		return nil
	},
}

var domainInfoCmd = &cobra.Command{
	Use:   "info <domain>",
	Short: "Show domain details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		raw, err := apiClient.Get("/domain/domains/"+args[0], nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "fqdn", Label: "Domain"},
			{Key: "status", Label: "Status"},
			{Key: "tld", Label: "TLD"},
			{Key: "owner", Label: "Owner"},
			{Key: "orga_owner", Label: "Organization"},
			{Key: "nameservers", Label: "Nameservers"},
			{Key: "autorenew", Label: "Autorenew"},
			{Key: "dates", Label: "Dates"},
			{Key: "tags", Label: "Tags"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

var domainCheckCmd = &cobra.Command{
	Use:   "check <name>",
	Short: "Check domain availability and pricing",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("name", args[0])
		if currency, _ := cmd.Flags().GetString("currency"); currency != "" {
			q.Set("currency", currency)
		}

		raw, err := apiClient.Get("/domain/check", q)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		if outputFormat == "json" {
			output.PrintJSON(data)
			return nil
		}

		// Display products from the check response
		products, ok := data["products"].([]any)
		if !ok {
			output.PrintPlain(data)
			return nil
		}

		rows := make([]map[string]any, 0, len(products))
		for _, p := range products {
			pm, ok := p.(map[string]any)
			if !ok {
				continue
			}
			rows = append(rows, map[string]any{
				"name":       pm["name"],
				"status":     pm["status"],
				"process":    pm["process"],
				"currency":   extractPrice(pm, "currency"),
				"price":      extractPrice(pm, "price_after_taxes"),
				"period":     extractPrice(pm, "period"),
			})
		}

		columns := []output.Column{
			{Key: "name", Label: "Domain"},
			{Key: "status", Label: "Status"},
			{Key: "process", Label: "Process"},
			{Key: "currency", Label: "Currency"},
			{Key: "price", Label: "Price"},
			{Key: "period", Label: "Period"},
		}

		output.PrintTable(rows, columns, "Domain Availability")
		return nil
	},
}

func extractPrice(pm map[string]any, key string) any {
	if prices, ok := pm["prices"].([]any); ok && len(prices) > 0 {
		if p, ok := prices[0].(map[string]any); ok {
			return p[key]
		}
	}
	return ""
}

func flatJoin(v any) string {
	switch val := v.(type) {
	case []any:
		parts := make([]string, len(val))
		for i, s := range val {
			parts[i] = fmt.Sprintf("%v", s)
		}
		return fmt.Sprintf("%v", parts)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func init() {
	domainListCmd.Flags().String("fqdn", "", "Filter by FQDN")
	domainListCmd.Flags().Int("page", 0, "Page number")
	domainListCmd.Flags().Int("per-page", 0, "Results per page")

	domainCheckCmd.Flags().String("currency", "", "Currency for pricing (e.g. USD, EUR)")

	domainCmd.AddCommand(domainListCmd)
	domainCmd.AddCommand(domainInfoCmd)
	domainCmd.AddCommand(domainCheckCmd)
}
