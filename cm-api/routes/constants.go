package routes

import (
	"cm-api/models"
	"cm-api/utils"
)

var logger = utils.GetLogger(nil, utils.GetLogOptions())

func TestLogger() {

	logger.Debug("Test log printed")
}

const PrometheusURL = "http://localhost:9090"

func GetBuildTypes() []models.ServiceEventType {

	return []models.ServiceEventType{
		models.DeployStarted,
		models.DeployFailed,
		models.BuildFailed,
		models.BuildSucceeded,
	}

}
