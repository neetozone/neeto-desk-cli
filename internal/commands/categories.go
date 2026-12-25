package commands

import "github.com/spf13/cobra"

var categoriesCmd = &cobra.Command{
	Use:   "categories",
	Short: "List ticket categories",
}

var categoriesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List ticket categories and subcategories",
	Long:  "List ticket categories as JSON, including both levels of subcategories.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/categories", nil)
		if err != nil {
			return err
		}

		// The default terminal table drops nested lists. Keep the tree intact
		// without changing the shared printer or overriding --quiet and --toon.
		treeApp, printer := *app, *app.Printer
		printer.ForceJSON = true
		treeApp.Printer = &printer
		treeApp.PrintList(data, "categories", nil)
		return nil
	},
}

func init() {
	categoriesCmd.AddCommand(categoriesListCmd)
	register(func(root *cobra.Command) { root.AddCommand(categoriesCmd) })
}
