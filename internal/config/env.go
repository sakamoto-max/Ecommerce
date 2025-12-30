package config

import (
	"log"

	"github.com/spf13/viper"
)

// stores the database url, secret key, port from the .env file
var Config config


// FROM_EMAIL = "likith23harshan@gmail.com"
// FROM_EMAIL_PASSWORD = "doxlvrsdpiidzibs"
// FROM_EMAIL_SMTP = "smtp.gmail.com"
// SMTP_ADDR = "smtp.gmail.com:587"

type config struct {
	DataBaseURL  string `mapstructure:"DATABASE_URL"`
	SecretKeyJwt string `mapstructure:"SECRET_KEY"`
	Port         string `mapstructure:"PORT"`
	FROMEMAIL	string `mapstructure:"FROM_EMAIL"`
	FROMEMAILPASSWORD string `mapstructure:"FROM_EMAIL_PASSWORD"`
	FROMEMAILSMTP string `mapstructure:"FROM_EMAIL_SMTP"`
	SMTPADDR string `mapstructure:"SMTP_ADDR"`
}

func InitializeConfig() {
	Config = *LoadVariables()
}

func LoadVariables() (config *config) {
	// loads the data from .env file to the Config variable which is a type of config struct
	viper.AddConfigPath(".")
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("error while loading the .env file : %v", err)
	}

	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("error while unmarshalling the env variables : %v", err)
	}
	return
}
