package mqtt

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io/ioutil"

	"mqtt-sim/config"
	metricspkg "mqtt-sim/metrics"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func NewTLSConfig(certFile, keyFile, caFile string) (*tls.Config, error) {

	certpool := x509.NewCertPool()

	pemCerts, err := ioutil.ReadFile(caFile)
	if err != nil {
		return nil, err
	}

	certpool.AppendCertsFromPEM(pemCerts)

	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	return &tls.Config{
		RootCAs:      certpool,
		Certificates: []tls.Certificate{cert},
	}, nil
}

func NewClient(
	clientID string,
	cfg config.MQTTConfig,
	metrics *metricspkg.Metrics,
) mqtt.Client {

	tlsCfg, err := NewTLSConfig(
		cfg.CertFile,
		cfg.KeyFile,
		cfg.CAFile,
	)

	if err != nil {
		panic(err)
	}

	opts := mqtt.NewClientOptions()

	opts.OnConnect = func(c mqtt.Client) {

		metrics.IncUnexpectedReconnect()
		metrics.IncActiveConnections()

		// fmt.Println("connected:", clientID)
	}

	opts.OnConnectionLost = func(c mqtt.Client, err error) {

		metrics.IncUnexpectedDisconnect()
		metrics.DecActiveConnections()

		fmt.Println("[REAL DISCONNECT]", clientID, err)
	}

	opts.OnReconnecting = func(c mqtt.Client, co *mqtt.ClientOptions) {

		// fmt.Println("reconnecting:", clientID)
	}

	opts.AddBroker("tcps://" + cfg.Endpoint + ":8883")

	opts.SetClientID(clientID)

	opts.SetTLSConfig(tlsCfg)

	opts.SetAutoReconnect(false)

	opts.SetConnectRetry(true)

	opts.SetKeepAlive(30)

	opts.SetPingTimeout(10)

	client := mqtt.NewClient(opts)

	token := client.Connect()

	token.Wait()

	if token.Error() != nil {
		panic(token.Error())
	}

	return client
}