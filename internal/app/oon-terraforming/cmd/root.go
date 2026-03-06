package cmd

import (
	homedir "github.com/mitchellh/go-homedir"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	log = logrus.New()

	cfgFile, apiKey, apiToken string
	verbose                   bool

	// rootCmd represents the base command when called without any subcommands.
	rootCmd = &cobra.Command{
		Use:   "oon-terraforming",
		Short: "Bootstrapping Terraform from existing OnlineOrNot account",
		Long: `oon-terraforming is an application that allows OnlineOrNot users
to be able to adopt Terraform by giving them a feasible way to get
all of their existing OnlineOrNot configuration into Terraform.`,
	}
)

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Error(err)
		return
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	home, err := homedir.Dir()
	if err != nil {
		log.Debug(err)
		return
	}

	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", home+"/.oon-terraforming.yaml", "Path to config file")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Specify verbose output (same as setting log level to debug)")

	rootCmd.PersistentFlags().StringVarP(&apiKey, "api-key", "k", "", "OnlineOrNot API key")
	if err = viper.BindPFlag("api-key", rootCmd.PersistentFlags().Lookup("api-key")); err != nil {
		log.Fatal(err)
	}
	if err = viper.BindEnv("api-key", "ONLINEORNOT_API_KEY"); err != nil {
		log.Fatal(err)
	}

	// Support both api-key and token flags for flexibility
	rootCmd.PersistentFlags().StringVarP(&apiToken, "token", "t", "", "OnlineOrNot API token (alias for --api-key)")
	if err = viper.BindPFlag("token", rootCmd.PersistentFlags().Lookup("token")); err != nil {
		log.Fatal(err)
	}
	if err = viper.BindEnv("token", "ONLINEORNOT_API_TOKEN"); err != nil {
		log.Fatal(err)
	}
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := homedir.Dir()
		if err != nil {
			log.Debug(err)
			return
		}

		// Search config in home directory with name ".oon-terraforming" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigName(".oon-terraforming")
	}

	viper.AutomaticEnv() // read in environment variables that match
	viper.SetEnvPrefix("oon_terraforming")

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		log.Debug("using config file:", viper.ConfigFileUsed())
	}

	var cfgLogLevel = logrus.InfoLevel

	if verbose {
		cfgLogLevel = logrus.DebugLevel
	}

	log.SetLevel(cfgLogLevel)
}

// getAPIKey returns the API key from flags, env vars, or config file (in that order).
func getAPIKey() string {
	// Check --api-key flag first
	if apiKey := viper.GetString("api-key"); apiKey != "" {
		return apiKey
	}
	// Fall back to --token flag
	if token := viper.GetString("token"); token != "" {
		return token
	}
	return ""
}
