package config

import (
    "encoding/json"
    "os"
    "io/ioutil"
    "fmt"
    "path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
    DBUrl string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
    filepath, err := getConfigFilePath() 
    if err != nil {
        return Config{}, err
    }
    content, err := ioutil.ReadFile(filepath)
    if err != nil {
        return Config{}, fmt.Errorf("Error when opening config file: %v\n", err)
    }
    
    var cfg Config
    err = json.Unmarshal(content, &cfg)
    if err != nil {
        return Config{}, fmt.Errorf("Error during Unmarshal(): %v\n", err)
    }
    
    return cfg, nil
}

func (cfg *Config) SetUser(username string) error {
    cfg.CurrentUserName = username
    return write(*cfg) 
}

func getConfigFilePath() (string, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return "", fmt.Errorf("Error retrieving home directory: %v\n", err)
    }
    return filepath.Join(home, configFileName), nil
}

func write(cfg Config) error {
    data, err := json.MarshalIndent(cfg, "", "")
    if err != nil {
        return fmt.Errorf("Error during Marshal(): %v\n", err)
    }
    filepath, err := getConfigFilePath()
    if err != nil {
        return err
    }
    err = os.WriteFile(filepath, data, 0644)
    if err != nil {
        return fmt.Errorf("Error writing to config file: %v\n", err)
    }
    return nil
} 
