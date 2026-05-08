package config

type MQTTConfig struct {
    Endpoint     string
    ClientPrefix string
    CertFile     string
    KeyFile      string
    CAFile       string
    Topic        string
}