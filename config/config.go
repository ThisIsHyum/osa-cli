package config

import (
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const Timeout = 10 * time.Second

func InitConfig(cfgFile string, cmd *cobra.Command) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		config, err := os.UserConfigDir()
		cobra.CheckErr(err)
		viper.AddConfigPath(".")
		viper.AddConfigPath(config + "/.osa-cli")
		viper.SetConfigName("osa-cli")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("OSACLI")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return err
	}

	if url := viper.GetString("url"); url == "" {
		cobra.CheckErr("url is empty")
	}
	err := viper.BindPFlags(cmd.Flags())
	return err
}
