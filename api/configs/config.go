package configs

import (
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var (
	AppConfig Config
)

type Config struct {
	Host               string `mapstructure:"DB_HOST"`
	Port               string `mapstructure:"DB_PORT"`
	User               string `mapstructure:"DB_USER"`
	Password           string `mapstructure:"DB_PASSWORD"`
	Dbname             string `mapstructure:"DB_DBNAME"`
	CORSAllowedOrigins string `mapstructure:"CORS_ALLOWED_ORIGINS"`
}

func NewConfig() (Config, error) {
	var config Config
	var err error

	// Set default values
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "54321")
	viper.SetDefault("DB_DBNAME", "interview_question_004")
	viper.SetDefault("SUPPLIER_NAME", []string{"punyawat.kanfak@lotuss.com"})
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	// Load environment variables from the OS environment
	viper.AutomaticEnv()

	// Bind environment variables
	viper.BindEnv("DB_HOST")
	viper.BindEnv("DB_PORT")
	viper.BindEnv("DB_USER")
	viper.BindEnv("DB_PASSWORD")
	viper.BindEnv("DB_DBNAME")
	viper.BindEnv("CORS_ALLOWED_ORIGINS")

	viper.AutomaticEnv()
	viper.AddConfigPath(".")
	viper.SetConfigName("app") // create file app.env at root level
	viper.SetConfigType("env")

	if err := viper.ReadInConfig(); err != nil {
		// Log that the .env file was not found, but continue using defaults and OS environment variables
		log.Println("No .env file found, using defaults and OS environment variables")
	}

	err = viper.Unmarshal(&config)
	if err != nil {
		return config, err
	}
	return config, nil
}

func InitConfig() (Config, error) {
	var err error
	AppConfig, err = NewConfig()
	if err != nil {
		return AppConfig, err
	}

	return AppConfig, nil
}
