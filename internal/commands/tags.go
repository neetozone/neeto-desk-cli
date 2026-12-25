package commands

import "github.com/spf13/cobra"

var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "List ticket tags",
}

var tagsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List ticket tags",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		params := paginationParams(cmd)
		if query, _ := cmd.Flags().GetString("query"); query != "" {
			params.Set("query", query)
		}

		data, err := c.Get("/tags", params)
		if err != nil {
			return err
		}

		printList(data, "tags", nil)
		return nil
	},
}

func init() {
	addPaginationFlags(tagsListCmd)
	tagsListCmd.Flags().String("query", "", "Search by tag name")

	tagsCmd.AddCommand(tagsListCmd)
	register(func(root *cobra.Command) { root.AddCommand(tagsCmd) })
}
