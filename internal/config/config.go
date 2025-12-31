package config

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
)

type Config struct {
	Db_url            string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

func getConfigPath() (string, string, error) {
	const configFileName = ".gatorconfig.json"
	dirName, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}

	return dirName, configFileName, nil
}

func Read(cfg *Config) error {
	cfgPath, cfgFname, err := getConfigPath()
	if err != nil {
		return err
	}
	data, err := fs.ReadFile(os.DirFS(cfgPath), cfgFname)
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, cfg)
	if err != nil {
		return err
	}

	return nil
}

func write(data []byte) error {
	cfgPath, cfgFname, err := getConfigPath()
	if err != nil {
		return err
	}

	file, err := os.Create(cfgPath + "/" + cfgFname)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err != nil {
		return err
	}
	file.Sync()
	file.Close()

	return nil
}

func (c *Config) SetUser(name string) error {
	c.Current_user_name = name
	encodedCfg, err := json.Marshal(c)
	if err != nil {
		return err
	}


	var pretty_buffer bytes.Buffer
	err = json.Indent(&pretty_buffer, encodedCfg, "", "  ")
	if err != nil {
		return err
	}

	err = write(pretty_buffer.Bytes())
	if err != nil {
		return err
	}

	return nil
}
