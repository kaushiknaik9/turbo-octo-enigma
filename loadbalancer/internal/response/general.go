package response

import (
	"log"
	"log/slog"
)

func Error_not_nil(err error, msg string) {
	if err != nil {
		log.Fatalf(msg, err)
	}
}

func Error_msg(err error, msg string) {
	if err != nil {
		slog.Info(msg, err.Error())
	}
}
