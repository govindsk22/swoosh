package aws

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/ini.v1"
)

type Profile struct {
	Name            string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Region          string
	Output          string
	MFASerial       string
	SourceProfile   string
	SSOSession      string
	SSOStartURL     string
	SSORegion       string
	SSOAccountID    string
	SSORoleName     string
}

// ConfigFile paths
const (
	CredentialsFile = "credentials"
	ConfigFile      = "config"
)

func GetAWSPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".aws"), nil
}

func LoadProfiles() ([]Profile, error) {
	awsPath, err := GetAWSPath()
	if err != nil {
		return nil, err
	}

	credsPath := filepath.Join(awsPath, CredentialsFile)
	configPath := filepath.Join(awsPath, ConfigFile)

	// Map to store profiles by name to merge info from both files
	profileMap := make(map[string]*Profile)

	// Helper to get or create profile
	getProfile := func(name string) *Profile {
		if p, ok := profileMap[name]; ok {
			return p
		}
		p := &Profile{Name: name}
		profileMap[name] = p
		return p
	}

	// Load credentials
	// Credentials file sections are just the profile name, e.g. [default] or [my-profile]
	if _, err := os.Stat(credsPath); err == nil {
		cfg, err := ini.Load(credsPath)
		if err == nil {
			for _, section := range cfg.Sections() {
				if section.Name() == ini.DefaultSection {
					continue
				}
				p := getProfile(section.Name())
				p.AccessKeyID = section.Key("aws_access_key_id").String()
				p.SecretAccessKey = section.Key("aws_secret_access_key").String()
				p.SessionToken = section.Key("aws_session_token").String()
			}
		}
	}

	// Load config
	// Config file sections are [default] or [profile my-profile]
	if _, err := os.Stat(configPath); err == nil {
		cfg, err := ini.Load(configPath)
		if err == nil {
			for _, section := range cfg.Sections() {
				if section.Name() == ini.DefaultSection {
					continue
				}
				name := section.Name()
				if strings.HasPrefix(name, "profile ") {
					name = strings.TrimPrefix(name, "profile ")
				}
				// Special case: [default] in config is just [default]

				p := getProfile(name)
				if p.Region == "" {
					p.Region = section.Key("region").String()
				}
				if p.Output == "" {
					p.Output = section.Key("output").String()
				}
				if p.MFASerial == "" {
					p.MFASerial = section.Key("mfa_serial").String()
				}
				if p.SourceProfile == "" {
					p.SourceProfile = section.Key("source_profile").String()
				}
				if p.SSOSession == "" {
					p.SSOSession = section.Key("sso_session").String()
				}
				if p.SSOStartURL == "" {
					p.SSOStartURL = section.Key("sso_start_url").String()
				}
				if p.SSORegion == "" {
					p.SSORegion = section.Key("sso_region").String()
				}
				if p.SSOAccountID == "" {
					p.SSOAccountID = section.Key("sso_account_id").String()
				}
				if p.SSORoleName == "" {
					p.SSORoleName = section.Key("sso_role_name").String()
				}
			}
		}
	}

	var profiles []Profile
	for _, p := range profileMap {
		profiles = append(profiles, *p)
	}
	return profiles, nil
}

func SaveProfile(p *Profile) error {
	awsPath, err := GetAWSPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(awsPath, 0755); err != nil {
		return err
	}

	credsPath := filepath.Join(awsPath, CredentialsFile)
	configPath := filepath.Join(awsPath, ConfigFile)

	// Load or create credentials file
	var credsCfg *ini.File
	if _, err := os.Stat(credsPath); err == nil {
		credsCfg, err = ini.Load(credsPath)
		if err != nil {
			return err
		}
	} else {
		credsCfg = ini.Empty()
	}

	// Credentials section is just the name
	secCreds, err := credsCfg.NewSection(p.Name)
	if err != nil {
		// Section might already exist, get it
		secCreds = credsCfg.Section(p.Name)
	}

	if p.AccessKeyID != "" {
		secCreds.Key("aws_access_key_id").SetValue(p.AccessKeyID)
	}
	if p.SecretAccessKey != "" {
		secCreds.Key("aws_secret_access_key").SetValue(p.SecretAccessKey)
	}
	if p.SessionToken != "" {
		secCreds.Key("aws_session_token").SetValue(p.SessionToken)
	}

	if err := credsCfg.SaveTo(credsPath); err != nil {
		return err
	}

	// Load or create config file
	var configCfg *ini.File
	if _, err := os.Stat(configPath); err == nil {
		configCfg, err = ini.Load(configPath)
		if err != nil {
			return err
		}
	} else {
		configCfg = ini.Empty()
	}

	// Config section is "profile <name>" (unless default)
	configSectionName := p.Name
	if p.Name != "default" && !strings.HasPrefix(p.Name, "profile ") {
		configSectionName = "profile " + p.Name
	}
	// Handle case where user provided "profile name" as name, though normally we strip it.
	// We'll standardise on internal Profile.Name properly first.

	secConfig, err := configCfg.NewSection(configSectionName)
	if err != nil {
		secConfig = configCfg.Section(configSectionName)
	}

	if p.Region != "" {
		secConfig.Key("region").SetValue(p.Region)
	}
	if p.Output != "" {
		secConfig.Key("output").SetValue(p.Output)
	}
	if p.MFASerial != "" {
		secConfig.Key("mfa_serial").SetValue(p.MFASerial)
	}
	if p.SSOSession != "" {
		secConfig.Key("sso_session").SetValue(p.SSOSession)
	}
	if p.SSOStartURL != "" {
		secConfig.Key("sso_start_url").SetValue(p.SSOStartURL)
	}
	if p.SSORegion != "" {
		secConfig.Key("sso_region").SetValue(p.SSORegion)
	}
	if p.SSOAccountID != "" {
		secConfig.Key("sso_account_id").SetValue(p.SSOAccountID)
	}
	if p.SSORoleName != "" {
		secConfig.Key("sso_role_name").SetValue(p.SSORoleName)
	}

	return configCfg.SaveTo(configPath)
}
