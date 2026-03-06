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

var dnsCmd = &cobra.Command{
	Use:   "dns",
	Short: "Manage DNS records (LiveDNS)",
}

var dnsListCmd = &cobra.Command{
	Use:   "list <domain>",
	Short: "List DNS records",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		raw, err := apiClient.Get("/livedns/domains/"+domain+"/records", nil)
		if err != nil {
			return err
		}

		var records []map[string]any
		if err := json.Unmarshal(raw, &records); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		// Client-side filtering
		filterType, _ := cmd.Flags().GetString("type")
		filterName, _ := cmd.Flags().GetString("name")

		filtered := make([]map[string]any, 0, len(records))
		for _, rec := range records {
			if filterName != "" {
				name, _ := rec["rrset_name"].(string)
				if name != filterName {
					continue
				}
			}
			if filterType != "" {
				rtype, _ := rec["rrset_type"].(string)
				if !strings.EqualFold(rtype, filterType) {
					continue
				}
			}
			filtered = append(filtered, rec)
		}

		// Flatten for table display
		rows := make([]map[string]any, 0, len(filtered))
		for _, rec := range filtered {
			values := ""
			if vals, ok := rec["rrset_values"].([]any); ok {
				parts := make([]string, len(vals))
				for i, v := range vals {
					parts[i] = fmt.Sprintf("%v", v)
				}
				values = strings.Join(parts, ", ")
			}
			rows = append(rows, map[string]any{
				"name":   rec["rrset_name"],
				"type":   rec["rrset_type"],
				"ttl":    rec["rrset_ttl"],
				"values": values,
			})
		}

		columns := []output.Column{
			{Key: "name", Label: "Name"},
			{Key: "type", Label: "Type"},
			{Key: "ttl", Label: "TTL"},
			{Key: "values", Label: "Values"},
		}

		output.Output(rows, outputFormat, columns, nil, fmt.Sprintf("DNS Records for %s", domain))
		return nil
	},
}

var dnsGetCmd = &cobra.Command{
	Use:   "get <domain> <name> <type>",
	Short: "Get a specific DNS record",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain, name, rtype := args[0], args[1], args[2]
		path := fmt.Sprintf("/livedns/domains/%s/records/%s/%s", domain, name, rtype)

		raw, err := apiClient.Get(path, nil)
		if err != nil {
			return err
		}

		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		detailFields := []output.Column{
			{Key: "rrset_name", Label: "Name"},
			{Key: "rrset_type", Label: "Type"},
			{Key: "rrset_ttl", Label: "TTL"},
			{Key: "rrset_values", Label: "Values"},
		}

		output.Output(data, outputFormat, nil, detailFields, "")
		return nil
	},
}

var dnsCreateCmd = &cobra.Command{
	Use:   "create <domain> <name> <type> <values...>",
	Short: "Create a DNS record",
	Args:  cobra.MinimumNArgs(4),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		name := args[1]
		rtype := args[2]
		values := args[3:]

		ttl, _ := cmd.Flags().GetInt("ttl")
		if ttl == 0 {
			ttl = 300
		}

		payload := map[string]any{
			"rrset_name":   name,
			"rrset_type":   rtype,
			"rrset_ttl":    ttl,
			"rrset_values": values,
		}

		_, err := apiClient.Post("/livedns/domains/"+domain+"/records", nil, payload)
		if err != nil {
			return err
		}

		fmt.Printf("DNS record created: %s %s %s\n", name, rtype, strings.Join(values, ", "))
		return nil
	},
}

var dnsUpdateCmd = &cobra.Command{
	Use:   "update <domain> <name> <type>",
	Short: "Update a DNS record",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain, name, rtype := args[0], args[1], args[2]

		values, _ := cmd.Flags().GetStringSlice("value")
		if len(values) == 0 {
			return fmt.Errorf("at least one --value is required")
		}

		payload := map[string]any{
			"rrset_values": values,
		}

		ttl, _ := cmd.Flags().GetInt("ttl")
		if ttl > 0 {
			payload["rrset_ttl"] = ttl
		}

		path := fmt.Sprintf("/livedns/domains/%s/records/%s/%s", domain, name, rtype)
		_, err := apiClient.Put(path, nil, payload)
		if err != nil {
			return err
		}

		fmt.Printf("DNS record updated: %s %s %s\n", name, rtype, strings.Join(values, ", "))
		return nil
	},
}

var dnsDeleteCmd = &cobra.Command{
	Use:   "delete <domain> <name> <type>",
	Short: "Delete a DNS record",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain, name, rtype := args[0], args[1], args[2]
		force, _ := cmd.Flags().GetBool("force")

		if !force {
			fmt.Printf("Are you sure you want to delete %s %s for %s? (y/N): ", name, rtype, domain)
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

		path := fmt.Sprintf("/livedns/domains/%s/records/%s/%s", domain, name, rtype)
		_, err := apiClient.Delete(path, nil)
		if err != nil {
			return err
		}

		fmt.Printf("DNS record deleted: %s %s for %s\n", name, rtype, domain)
		return nil
	},
}

var dnsExportCmd = &cobra.Command{
	Use:   "export <domain>",
	Short: "Export DNS records as zone file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireToken(); err != nil {
			return err
		}

		domain := args[0]
		body, err := apiClient.GetPlain("/livedns/domains/"+domain+"/records", nil)
		if err != nil {
			return err
		}

		fmt.Print(body)
		return nil
	},
}

func init() {
	dnsListCmd.Flags().StringP("type", "t", "", "Filter by record type (A, AAAA, CNAME, etc.)")
	dnsListCmd.Flags().StringP("name", "n", "", "Filter by record name")

	dnsCreateCmd.Flags().Int("ttl", 300, "TTL in seconds")

	dnsUpdateCmd.Flags().StringSlice("value", nil, "Record values (can be specified multiple times)")
	dnsUpdateCmd.Flags().Int("ttl", 0, "TTL in seconds")

	dnsDeleteCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")

	dnsCmd.AddCommand(dnsListCmd)
	dnsCmd.AddCommand(dnsGetCmd)
	dnsCmd.AddCommand(dnsCreateCmd)
	dnsCmd.AddCommand(dnsUpdateCmd)
	dnsCmd.AddCommand(dnsDeleteCmd)
	dnsCmd.AddCommand(dnsExportCmd)
}
