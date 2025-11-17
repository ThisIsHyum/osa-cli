package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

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

func sliceToString[S fmt.Stringer](strs []S) string {
	s := strings.Builder{}
	for _, str := range strs {
		s.WriteString(str.String() + "\n")
	}
	if s.Len() == 0 {
		return ""
	}
	return s.String()[:s.Len()-1]
}
