package auth

import (
	"cm-api/utils"
)

var logger = utils.GetLogger(nil, utils.GetLogOptions())

func TestLogger() {
	logger.Debug("Test log printed")
}
