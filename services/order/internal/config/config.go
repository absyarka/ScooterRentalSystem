package config

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/andrey300902/system_design_group_1/services/order/internal/utils"
)

type Config struct {
	Service  ServiceConfig  `yaml:"service"`
	Postgres PostgresConfig `yaml:"postgres"`
	Scooters ClientConfig   `yaml:"scooters"`
	User     ClientConfig   `yaml:"user"`
	Payment  ClientConfig   `yaml:"payment"`
	Config   ClientConfig   `yaml:"config"`
	Zone     ClientConfig   `yaml:"zone"`
}

type ServiceConfig struct {
	Host  string `yaml:"host"`
	Port  int    `yaml:"port"`
	PPort int    `yaml:"pport"`
	Env   string `yaml:"env"`
}

type PostgresConfig struct {
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	User        string `yaml:"user"`
	Password    string `yaml:"password"`
	DB          string `yaml:"db"`
	MaxConns    int    `yaml:"max_conns"`
	MinConns    int    `yaml:"min_conns"`
	MaxConnIdle int    `yaml:"max_conn_idle_time"`
}

func (c *PostgresConfig) ConnConfig() string {
	maxConns := c.MaxConns
	if maxConns == 0 {
		maxConns = 100 // default value
	}
	minConns := c.MinConns
	if minConns == 0 {
		minConns = 10 // default value
	}

	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable pool_max_conns=%d pool_min_conns=%d",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.DB,
		maxConns,
		minConns,
	)
}

type ClientConfig struct {
	Address string `yaml:"addr"`
}

var (
	configPath = flag.String("config", "", "config path")
)

func NewConfig() *Config {
	if configPath == nil || *configPath == "" {
		panic("config path is not set")
	}

	configFile, err := os.Open(*configPath)
	utils.Must(err)
	defer configFile.Close()

	decoder := yaml.NewDecoder(configFile)
	cfg := &Config{}
	err = decoder.Decode(cfg)
	utils.Must(err)

	return cfg
}
