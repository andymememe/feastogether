package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// User holds the account credentials and tracking cookies for authentication.
type User struct {
	Account      string `mapstructure:"account"`
	Password     string `mapstructure:"password"`
	GA           string `mapstructure:"ga"`
	GA9PQXQP3QD6 string `mapstructure:"ga_9PQXQP3QD6"`
}

// Restaurant holds the target reservation parameters.
type Restaurant struct {
	StoreID     string `mapstructure:"storeID"`
	PeopleCount int    `mapstructure:"peopleCount"`
	MealPeriod  string `mapstructure:"mealPeriod"`
	MealDate    string `mapstructure:"mealDate"`
	MealTime    string `mapstructure:"mealTime"`
}

// Config aggregates user and restaurant settings loaded from config.ini.
type Config struct {
	User       User
	Restaurant Restaurant
}

// Load reads and parses config.ini from the specified directory.
func Load(dir string) (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("ini")
	v.AddConfigPath(dir)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var user User
	if err := v.UnmarshalKey("user", &user); err != nil {
		return nil, fmt.Errorf("unmarshal user config: %w", err)
	}

	var restaurant Restaurant
	if err := v.UnmarshalKey("restaurant", &restaurant); err != nil {
		return nil, fmt.Errorf("unmarshal restaurant config: %w", err)
	}

	return &Config{
		User:       user,
		Restaurant: restaurant,
	}, nil
}
