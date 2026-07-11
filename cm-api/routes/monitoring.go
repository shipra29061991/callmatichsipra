package routes

import (
	"cm-api/kube"
	"cm-api/repository"
	"cm-api/utils"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	json "github.com/json-iterator/go"
	"gorm.io/gorm"
)

func queryPrometheus(query string) (interface{}, error) {

	prometheusUrl, ok := os.LookupEnv("PROMETHEUS_URL")

	if !ok {
		logger.Info("")
		os.Exit(1)

	}

	req, err := http.NewRequest(
		"GET",
		prometheusUrl+"/api/v1/query",
		nil,
	)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("query", query)
	req.URL.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}

func queryPrometheusRange(
	query string,
	start time.Time,
	end time.Time,
	step time.Duration,
) (interface{}, error) {

	prometheusUrl, ok := os.LookupEnv("PROMETHEUS_URL")

	if !ok {
		logger.Info("")
		os.Exit(1)

	}

	req, err := http.NewRequest(
		"GET",
		prometheusUrl+"/api/v1/query_range",
		nil,
	)

	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("query", query)
	q.Add("start", strconv.FormatInt(start.Unix(), 10))
	q.Add("end", strconv.FormatInt(end.Unix(), 10))
	q.Add("step", strconv.FormatInt(int64(step.Seconds()), 10))
	req.URL.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("prometheus error: %s", body)
	}

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}

type MetricsHandler struct {
	serviceRepo repository.ServiceRepository
}

func (m *MetricsHandler) GetDeploymentCPUMetrics(c *gin.Context) {

	serviceId, err := strconv.Atoi(c.Query("serviceId"))

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	client, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	service, err := m.serviceRepo.GetByID(uint(serviceId))

	ns := service.Namespace
	dep := fmt.Sprintf("deployment-%s", service.CmId)

	pods, err := utils.GetPodsForDeployment(c, client.KubeClient, ns, dep)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if len(pods) == 0 {
		c.JSON(404, gin.H{"error": "no pods found"})
		return
	}

	podRegex := strings.Join(pods, "|")

	query := fmt.Sprintf(`
sum(rate(container_cpu_usage_seconds_total{
  pod=~"%s",
  container!="",
  image!=""
}[5m]))
`, podRegex)

	endtime := time.Now()
	starttime := endtime.Add(-24 * time.Hour)
	data, err := queryPrometheusRange(query, starttime, endtime, 5*time.Minute)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (m *MetricsHandler) GetDeploymentMemoryMetrics(c *gin.Context) {

	serviceId, err := strconv.Atoi(c.Query("serviceId"))

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	client, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	service, err := m.serviceRepo.GetByID(uint(serviceId))

	ns := service.Namespace
	dep := fmt.Sprintf("deployment-%s", service.CmId)

	pods, err := utils.GetPodsForDeployment(c, client.KubeClient, ns, dep)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if len(pods) == 0 {
		c.JSON(404, gin.H{"error": "no pods found"})
		return
	}

	podRegex := strings.Join(pods, "|")

	query := fmt.Sprintf(`
avg(
      container_memory_working_set_bytes{
        pod=~"%s",
        container!="",
        image!=""
      }
    ) / 1024 / 1024
`, podRegex)

	endtime := time.Now()
	starttime := endtime.Add(-24 * time.Hour)
	data, err := queryPrometheusRange(query, starttime, endtime, 5*time.Minute)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (m *MetricsHandler) GetDeploymentNetworkMetrics(c *gin.Context) {

	serviceId, err := strconv.Atoi(c.Query("serviceId"))

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	client, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	service, err := m.serviceRepo.GetByID(uint(serviceId))

	ns := service.Namespace
	dep := fmt.Sprintf("deployment-%s", service.CmId)

	pods, err := utils.GetPodsForDeployment(c, client.KubeClient, ns, dep)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if len(pods) == 0 {
		c.JSON(404, gin.H{"error": "no pods found"})
		return
	}

	podRegex := strings.Join(pods, "|")

	query := fmt.Sprintf(`
sum(rate(container_network_receive_bytes_total{pod=~"%s"}[5m]))
+
sum(rate(container_network_transmit_bytes_total{pod=~"%s"}[5m]))
`, podRegex, podRegex)

	endtime := time.Now()
	starttime := endtime.Add(-24 * time.Hour)
	data, err := queryPrometheusRange(query, starttime, endtime, 30*time.Minute)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func RegisterMetrics(r *gin.RouterGroup, db *gorm.DB) {

	handler := MetricsHandler{
		serviceRepo: repository.NewServiceRepository(db),
	}

	metrics := r.Group("/metrics")

	metrics.GET("/cpu", handler.GetDeploymentCPUMetrics)
	metrics.GET("/memory", handler.GetDeploymentMemoryMetrics)
	metrics.GET("/network", handler.GetDeploymentNetworkMetrics)

}
