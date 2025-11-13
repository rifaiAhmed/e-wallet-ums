package helpers

import "github.com/sirupsen/logrus"

func SetupLogger() *logrus.Logger {
	log := logrus.New()

	log.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})
	log.Print("initiated logger using logrus")
	return log
}
