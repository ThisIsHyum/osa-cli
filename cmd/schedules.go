package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ThisIsHyum/osago"
	"github.com/ThisIsHyum/osago/models"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var schedulesCmd = &cobra.Command{
	Use:   "schedules",
	Short: "get schedules",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		groupId := viper.GetInt64("groupId")
		client := osago.NewClient(viper.GetString("url"), config.Timeout)

		if groupId == 0 {
			cobra.CheckErr("provide --groupId or write to config")
		}

		var schedules []*models.DtoScheduleResponse

		date := viper.GetString("date")
		week := viper.GetString("week")
		weekday := viper.GetString("weekday")
		day := viper.GetString("day")

		if (date != "" && (week != "" || weekday != "" || day != "")) ||
			(day != "" && (week != "" || weekday != "" || date != "")) {
			cobra.CheckErr("use only one of --date or (--week with or without --weekday) or --day")
		}

		switch {
		case date != "":
			d, err := time.Parse("02-01-2006", date)
			cobra.CheckErr(err)
			schedule, err := client.GetScheduleForDate(ctx, groupId, d, osago.ScheduleFilter{})
			cobra.CheckErr(err)
			schedules = append(schedules, schedule)
		case day != "":
			var schedule *models.DtoScheduleResponse
			var err error
			switch day {
			case "today":
				schedule, err = client.GetScheduleForToday(ctx, groupId, osago.ScheduleFilter{})
			case "tomorrow":
				schedule, err = client.GetScheduleForTomorrow(ctx, groupId, osago.ScheduleFilter{})
			default:
				err = fmt.Errorf("day must be one of: today, tomorrow")
			}
			cobra.CheckErr(err)
			schedules = append(schedules, schedule)
		case weekday != "":
			d, err := time.Parse("Monday", weekday)
			cobra.CheckErr(err)
			weekday := d.Weekday()

			var schedule *models.DtoScheduleResponse
			switch week {
			case "previous":
				schedule, err = client.GetScheduleForWeekdayOfPreviousWeek(ctx, groupId, weekday, osago.ScheduleFilter{})
			case "current", "":
				schedule, err = client.GetScheduleForWeekday(ctx, groupId, weekday, osago.ScheduleFilter{})
			case "next":
				schedule, err = client.GetScheduleForWeekdayOfNextWeek(ctx, groupId, weekday, osago.ScheduleFilter{})
			default:
				err = fmt.Errorf("week must be one of: previous, current, next")
			}
			cobra.CheckErr(err)
			schedules = append(schedules, schedule)
		case week != "":
			var err error
			switch week {
			case "previous":
				schedules, err = client.GetSchedulesForPreviousWeek(ctx, groupId, osago.ScheduleFilter{})
			case "current":
				schedules, err = client.GetSchedulesForCurrentWeek(ctx, groupId, osago.ScheduleFilter{})
			case "next":
				schedules, err = client.GetSchedulesForNextWeek(ctx, groupId, osago.ScheduleFilter{})
			default:
				err = fmt.Errorf("week must be one of: previous, current, next")
			}
			cobra.CheckErr(err)
		default:
			cobra.CheckErr("provide one of --date, (--week with or without --weekday), or --day")
			return
		}

		group, err := client.GetGroup(ctx, groupId)
		cobra.CheckErr(err)

		printSchedules(cmd, group.Name, schedules...)
	},
}

func init() {
	schedulesCmd.Flags().Int64("groupId", 0, "id of group")
	schedulesCmd.Flags().String("date", "", "date of schedule")
	schedulesCmd.Flags().String("week", "", "")
	schedulesCmd.Flags().String("weekday", "", "")
	schedulesCmd.Flags().String("day", "", "")
}

func printSchedules(cmd *cobra.Command, groupName string, schedules ...*models.DtoScheduleResponse) {
	for _, schedule := range schedules {
		tbl := table.NewWriter()
		tbl.AppendHeader(table.Row{groupName, "", "", schedule.Date})
		tbl.AppendHeader(table.Row{"TITLE", "TEACHER", "CABINET", "BEGINS", "ENDS"})
		tbl.SetColumnConfigs([]table.ColumnConfig{{Name: "TITLE", WidthMax: 60}})
		for _, lesson := range schedule.Lessons {
			teacher := strings.ReplaceAll(lesson.Teacher, "/", "\n")
			cabinet := strings.ReplaceAll(lesson.Cabinet, "/", "\n")
			tbl.AppendRow(table.Row{lesson.Title, teacher, cabinet, lesson.StartTime, lesson.EndTime})
			tbl.AppendSeparator()
		}
		cmd.Println(tbl.Render())
	}
}
