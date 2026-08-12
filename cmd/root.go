package cmd

import (
	"log/slog"
	"os"
	"strings"

	"github.com/ThisIsHyum/osago/models"
	"github.com/spf13/cobra"
	"github.com/thisishyum/osa-cli/cmd/admin"
	"github.com/thisishyum/osa-cli/config"
)

var rootCmd = &cobra.Command{
	Use:   "osago",
	Short: "cli client for OpenScheduleApi",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfgFile, err := cmd.Flags().GetString("config")
		cobra.CheckErr(err)
		return config.InitConfig(cfgFile, cmd)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().String("config", "", "config file (default is $HOME/.config/osa-cli/osa-cli.yaml)")
	rootCmd.AddCommand(
		admin.AdminCmd,
		collegesCmd,
		groupsCmd,
		campusesCmd,
		schedulesCmd,
	)
}

func groupsToString(groups []*models.DtoStudentGroupResponse) string {
	names := make([]string, 0, len(groups))
	for _, group := range groups {
		names = append(names, group.Name)
	}
	return strings.Join(names, "\n")
}

func campusesToString(campuses []*models.DtoCampusResponse) string {
	names := make([]string, 0, len(campuses))
	for _, campus := range campuses {
		names = append(names, campus.Name)
	}
	return strings.Join(names, "\n")
}
