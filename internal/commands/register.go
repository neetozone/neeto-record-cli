package commands

import (
	"encoding/json/jsontext"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/neetozone/neeto-cli-commons/v2/cli"
	"github.com/neetozone/neeto-cli-commons/v2/client"
	"github.com/neetozone/neeto-cli-commons/v2/output"
	"github.com/spf13/cobra"
)

var (
	app           *cli.App
	registrations []func(root *cobra.Command)
)

func register(fn func(root *cobra.Command)) {
	registrations = append(registrations, fn)
}

func Register(a *cli.App) {
	app = a
	for _, fn := range registrations {
		fn(a.Root())
	}
}

func getClient(cmd *cobra.Command) (*client.Client, error) { return app.Client(cmd) }

func printList(data jsontext.Value, resourceKey string, breadcrumbs []output.Breadcrumb) {
	app.PrintList(data, resourceKey, breadcrumbs)
}

func printResource(data jsontext.Value, breadcrumbs []output.Breadcrumb) {
	app.PrintResource(data, breadcrumbs)
}

func printActionResult(data jsontext.Value, breadcrumbs []output.Breadcrumb) {
	app.PrintActionResult(data, breadcrumbs)
}

func paginationParams(cmd *cobra.Command) url.Values { return app.PaginationParams(cmd) }

func addPaginationFlags(cmd *cobra.Command) { cli.AddPaginationFlags(0, cmd) }

func printMessage(msg string) { app.PrintMessage(msg) }

func addSortFlags(cmd *cobra.Command, columns ...string) {
	cmd.Flags().String("sort-by", "", "Sort by "+orList(columns))
	cmd.Flags().String("sort-direction", "", "Sort direction: asc or desc")
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if err := validateChoice(cmd, "sort-by", columns); err != nil {
			return err
		}
		return validateChoice(cmd, "sort-direction", []string{"asc", "desc"})
	}
}

func validateChoice(cmd *cobra.Command, name string, choices []string) error {
	v, _ := cmd.Flags().GetString(name)
	if v == "" || slices.Contains(choices, v) {
		return nil
	}
	return fmt.Errorf("invalid --%s %q: use %s", name, v, orList(choices))
}

func orList(items []string) string {
	last := len(items) - 1
	return strings.Join(items[:last], ", ") + " or " + items[last]
}

func setChangedFlags(cmd *cobra.Command, params url.Values, names ...string) {
	for _, name := range names {
		if v, _ := cmd.Flags().GetString(name); cmd.Flags().Changed(name) {
			params.Set(strings.ReplaceAll(name, "-", "_"), v)
		}
	}
}
