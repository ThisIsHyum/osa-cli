package cmd

import (
	"context"

	"github.com/ThisIsHyum/osago"
	"github.com/ThisIsHyum/osago/models"
	"github.com/thisishyum/osa-cli/config"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var collegesCmd = &cobra.Command{
	Use:   "colleges",
	Short: "get colleges",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		client := osago.NewClient(viper.GetString("url"), config.Timeout)
		collegeId := viper.GetInt64("collegeId")
		name := viper.GetString("name")
		if collegeId != 0 && name != "" {
			cobra.CheckErr("use only one of --id or --name")
		}
		switch {
		case collegeId != 0:
			college, err := client.GetCollege(ctx, collegeId)
			cobra.CheckErr(err)
			printColleges(cmd, college)
		case name != "":
			college, err := client.GetCollegeByName(ctx, name)
			cobra.CheckErr(err)
			printColleges(cmd, college)
		default:
			colleges, err := client.GetColleges(ctx)
			cobra.CheckErr(err)
			printColleges(cmd, colleges...)
		}
	},
}

func init() {
	collegesCmd.Flags().Uint("collegeId", 0, "id of college")
	collegesCmd.Flags().String("name", "", "name of college")
}

func printColleges(cmd *cobra.Command, colleges ...*models.DtoCollegeResponse) {
	tbl := table.NewWriter()
	tbl.AppendHeader(table.Row{"ID", "NAME", "CAMPUSES"})
	for _, college := range colleges {
		tbl.AppendRow(table.Row{college.CollegeID, college.Name, campusesToString(college.Campuses)})
		tbl.AppendSeparator()
	}
	cmd.Println(tbl.Render())
}
