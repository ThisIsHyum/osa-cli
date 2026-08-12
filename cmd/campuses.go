package cmd

import (
	"context"

	"github.com/ThisIsHyum/osago"
	"github.com/ThisIsHyum/osago/models"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var campusesCmd = &cobra.Command{
	Use:   "campuses",
	Short: "get campuses",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()

		client := osago.NewClient(viper.GetString("url"), config.Timeout)
		campusId := viper.GetInt64("campusId")
		collegeId := viper.GetInt64("collegeId")
		name := viper.GetString("name")
		if campusId != 0 && (name != "" || collegeId != 0) {
			cobra.CheckErr("please use only one of --campusId or --name and --collegeId")
		}

		switch {
		case campusId != 0:
			campus, err := client.GetCampus(ctx, campusId)
			cobra.CheckErr(err)
			printCampuses(cmd, campus)
		case name != "":
			if collegeId == 0 {
				cobra.CheckErr("please provide --collegeId when using --name")
			}
			campus, err := client.GetCampusByName(ctx, collegeId, name)
			cobra.CheckErr(err)
			printCampuses(cmd, campus)
		case collegeId != 0:
			campuses, err := client.GetCampuses(ctx, collegeId)
			cobra.CheckErr(err)
			printCampuses(cmd, campuses...)
		default:
			cobra.CheckErr("please provide --collegeId to get campuses")
		}
	},
}

func init() {
	campusesCmd.Flags().Int64("collegeId", 0, "id of college")
	campusesCmd.Flags().Int64("campusId", 0, "id of campus")
	campusesCmd.Flags().String("name", "", "name of campus")
}

func printCampuses(cmd *cobra.Command, campuses ...*models.DtoCampusResponse) {
	tbl := table.NewWriter()
	tbl.AppendHeader(table.Row{"ID", "NAME", "GROUPS"})
	for _, campus := range campuses {
		tbl.AppendRow(table.Row{campus.CampusID, campus.Name, groupsToString(campus.Groups)})
		tbl.AppendSeparator()
	}
	cmd.Println(tbl.Render())
}
