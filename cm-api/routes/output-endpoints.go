package routes

import (
	"bufio"
	"cm-api/dto"
	fluentbitoutputs "cm-api/dto/fluentbit_outputs"
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OutputEndpointHandler struct {
	repo repository.OutputEndpointRepository
}

func NewOutputEndpointHandler(db *gorm.DB) *OutputEndpointHandler {
	return &OutputEndpointHandler{
		repo: repository.NewOutputEndpointRepository(db),
	}
}

func (h *OutputEndpointHandler) ListPlugins(c *gin.Context) {
	c.JSON(http.StatusOK, outputPluginDescriptors())
}

func (h *OutputEndpointHandler) ListEndpoints(c *gin.Context) {
	endpoints, err := h.repo.ListByUserID(c.Request.Context(), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.OutputEndpointResponse, 0, len(endpoints))
	for _, endpoint := range endpoints {
		resp = append(resp, toOutputEndpointResponse(endpoint))
	}

	c.JSON(http.StatusOK, resp)
}

func (h *OutputEndpointHandler) CreateEndpoint(c *gin.Context) {
	var req dto.OutputEndpointUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	endpoint, err := buildOutputEndpointModel(c.GetUint("userId"), req, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Create(c.Request.Context(), endpoint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.provisionEndpoint(c, endpoint); err != nil {
		_ = h.repo.Delete(c.Request.Context(), endpoint.ID, endpoint.UserID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toOutputEndpointResponse(*endpoint))
}

func (h *OutputEndpointHandler) UpdateEndpoint(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid output endpoint id"})
		return
	}

	existing, err := h.repo.GetByIDAndUserID(c.Request.Context(), uint(id), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "output endpoint not found"})
		return
	}
	previousResourceName := outputEndpointResourceName(existing)

	var req dto.OutputEndpointUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := buildOutputEndpointModel(c.GetUint("userId"), req, existing)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Update(c.Request.Context(), updated); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if updated.Enabled {
		if err := h.provisionEndpoint(c, updated); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if previousResourceName != outputEndpointResourceName(updated) {
			if err := h.deleteEndpointRuntime(c, previousResourceName, updated.UserID, false); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	} else if err := h.deleteEndpointRuntime(c, previousResourceName, updated.UserID, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toOutputEndpointResponse(*updated))
}

func (h *OutputEndpointHandler) DeleteEndpoint(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid output endpoint id"})
		return
	}

	existing, err := h.repo.GetByIDAndUserID(c.Request.Context(), uint(id), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing != nil {
		if err := h.deprovisionEndpoint(c, existing); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if err := h.repo.Delete(c.Request.Context(), uint(id), c.GetUint("userId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *OutputEndpointHandler) provisionEndpoint(c *gin.Context, endpoint *models.OutputEndpoint) error {
	if !endpoint.Enabled {
		return h.deprovisionEndpoint(c, endpoint)
	}

	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Minute)
	defer cancel()

	deploymentReq := buildOutputEndpointDeployment(endpoint)
	labels := deploymentReq.SelectorLabels

	if _, err := kubeClient.CreateOrUpdateFluentBitDeployment(ctx, deploymentReq); err != nil {
		return fmt.Errorf("failed to deploy output endpoint fluent-bit: %w", err)
	}

	serviceName := outputEndpointResourceName(endpoint)
	if _, err := kubeClient.CreateOrUpdateFluentBitService(ctx, kube.FluentBitServiceValues{
		Name:           serviceName,
		Namespace:      kube.CmNamespace,
		Labels:         labels,
		SelectorLabels: labels,
		Port:           outputEndpointForwardPort(),
		TargetPort:     outputEndpointForwardPort(),
		PortName:       "forward",
	}); err != nil {
		return fmt.Errorf("failed to expose output endpoint fluent-bit: %w", err)
	}

	if err := kubeClient.WaitForFluentBitDeploymentReady(ctx, kube.CmNamespace, deploymentReq.Name, 2*time.Minute); err != nil {
		return err
	}

	host := fmt.Sprintf("%s.%s.svc.cluster.local", serviceName, kube.CmNamespace)
	return setOutputEndpointRedisRoute(ctx, endpoint.UserID, host, outputEndpointForwardPort())
}

func (h *OutputEndpointHandler) deprovisionEndpoint(c *gin.Context, endpoint *models.OutputEndpoint) error {
	return h.deleteEndpointRuntime(c, outputEndpointResourceName(endpoint), endpoint.UserID, true)
}

func (h *OutputEndpointHandler) deleteEndpointRuntime(c *gin.Context, resourceName string, userID uint, clearRedis bool) error {
	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Minute)
	defer cancel()

	if err := kubeClient.DeleteFluentBitService(ctx, kube.CmNamespace, resourceName); err != nil {
		return err
	}
	if err := kubeClient.DeleteFluentBitDeployment(ctx, dto.FluentBitDeploymentValues{
		Name:      resourceName,
		Namespace: kube.CmNamespace,
	}); err != nil {
		return err
	}

	if clearRedis {
		return deleteOutputEndpointRedisRoute(ctx, userID)
	}
	return nil
}

func buildOutputEndpointDeployment(endpoint *models.OutputEndpoint) dto.FluentBitDeploymentValues {
	name := outputEndpointResourceName(endpoint)
	labels := map[string]string{
		"app.kubernetes.io/name":        name,
		"app.kubernetes.io/instance":    name,
		"app.kubernetes.io/managed-by":  "cm-api",
		"cm.builder/output-endpoint-id": strconv.FormatUint(uint64(endpoint.ID), 10),
	}
	logFields := outputEndpointLogFields(name, labels)

	return dto.FluentBitDeploymentValues{
		Name:               name,
		Namespace:          kube.CmNamespace,
		Labels:             labels,
		SelectorLabels:     labels,
		Replicas:           1,
		ImageRepository:    getEnv("OUTPUT_ENDPOINT_FLUENT_BIT_IMAGE", "fluent/fluent-bit:3.2"),
		ImagePullPolicy:    "IfNotPresent",
		ServiceAccountName: "platform-admin-sa",
		Config: dto.FluentBitConfig{
			Inputs: []dto.FluentBitSection{
				{
					Name: "forward",
					Options: map[string]string{
						"Listen": outputEndpointForwardListen(),
						"Port":   strconv.Itoa(int(outputEndpointForwardPort())),
						"Tag":    fmt.Sprintf("tenant.%d", endpoint.UserID),
					},
				},
			},
			Outputs: []dto.FluentBitSection{
				{
					Name:    endpoint.Plugin,
					Options: outputEndpointOptions(endpoint.Plugin, endpoint.Config, logFields),
				},
			},
			LogFields: logFields,
		},
	}
}

func outputEndpointLogFields(name string, labels map[string]string) map[string]string {
	return map[string]string{
		"app":          firstNonEmpty(labels[kube.ServiceNameLabel], labels[kube.CmAppNameLabel], name),
		"app_instance": firstNonEmpty(labels[kube.CmAppInstanceLabel], name),
		"container":    kube.AppContainerName,
		"deployment":   firstNonEmpty(labels[kube.DeploymentNameLabel], name),
		"namespace":    firstNonEmpty(labels[kube.NamespaceLabel], kube.CmNamespace),
		"service_id":   labels[kube.ServiceIdLabel],
	}
}

func outputEndpointOptions(plugin string, config models.JSONMap, logFields map[string]string) map[string]string {
	options := map[string]string{"Match": "*"}
	for key, value := range config {
		if value == nil || isHiddenOutputField(key) {
			continue
		}
		rendered := outputEndpointOptionValue(value)
		if rendered == "" {
			continue
		}
		options[fluentBitOptionKey(key)] = rendered
	}
	applyOutputMetadataOptions(plugin, options, logFields)
	return options
}

func applyOutputMetadataOptions(plugin string, options map[string]string, logFields map[string]string) {
	normalizeOutputMetadataOptionAliases(plugin, options)

	appInstance := fluentBitRecordAccessor("app_instance", logFields)
	node := fluentBitRecordAccessor("node", logFields)

	switch strings.ToLower(strings.TrimSpace(plugin)) {
	case "logdna":
		setOutputMetadataOption(options, "App", appInstance, "Fluent Bit")
		setOutputMetadataOption(options, "Hostname", node)
	case "datadog":
		setOutputMetadataOption(options, "DD_Service", appInstance)
		setOutputMetadataOption(options, "DD_Hostname", node)
	case "skywalking":
		setOutputMetadataOption(options, "Service_Name", appInstance)
	}
}

func normalizeOutputMetadataOptionAliases(plugin string, options map[string]string) {
	switch strings.ToLower(strings.TrimSpace(plugin)) {
	case "logdna":
		normalizeOutputOptionAlias(options, "App", "app")
		normalizeOutputOptionAlias(options, "Hostname", "hostname")
	case "datadog":
		normalizeOutputOptionAlias(options, "DD_Service", "dd_service")
		normalizeOutputOptionAlias(options, "DD_Hostname", "dd_hostname")
	case "skywalking":
		normalizeOutputOptionAlias(options, "Service_Name", "service_name")
	}
}

func normalizeOutputOptionAlias(options map[string]string, canonical string, aliases ...string) {
	if strings.TrimSpace(options[canonical]) != "" {
		for _, alias := range aliases {
			delete(options, alias)
		}
		return
	}

	for _, alias := range aliases {
		if value := strings.TrimSpace(options[alias]); value != "" {
			options[canonical] = value
			delete(options, alias)
			return
		}
	}
}

func setOutputMetadataOption(options map[string]string, key string, value string, replaceValues ...string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}

	current := strings.TrimSpace(options[key])
	if current == "" {
		options[key] = value
		return
	}

	for _, replace := range replaceValues {
		if current == strings.TrimSpace(replace) {
			options[key] = value
			return
		}
	}
}

func fluentBitRecordAccessor(field string, logFields map[string]string) string {
	field = strings.TrimSpace(field)
	if field == "" {
		return ""
	}
	if value := strings.TrimSpace(logFields[field]); strings.HasPrefix(value, "$") {
		return value
	}
	return "$" + field
}

func outputEndpointOptionValue(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case bool:
		if v {
			return "On"
		}
		return "Off"
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if part := outputEndpointOptionValue(item); part != "" {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, ",")
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(raw)
	}
}

func fluentBitOptionKey(key string) string {
	var b strings.Builder
	for i, r := range key {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteRune('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func outputEndpointResourceName(endpoint *models.OutputEndpoint) string {
	return fmt.Sprintf("output-endpoint-%d-%s", endpoint.ID, slugifyKubeName(endpoint.Name))
}

func slugifyKubeName(value string) string {
	slug := regexp.MustCompile(`[^a-z0-9-]+`).ReplaceAllString(strings.ToLower(value), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "endpoint"
	}
	if len(slug) > 30 {
		return strings.Trim(slug[:30], "-")
	}
	return slug
}

func outputEndpointForwardPort() int32 {
	port, err := strconv.ParseInt(getEnv("fluentd_port", "24224"), 10, 32)
	if err != nil || port <= 0 {
		return 24224
	}
	return int32(port)
}

func outputEndpointForwardListen() string {
	return getEnv("fluentd_url", "0.0.0.0")
}

func setOutputEndpointRedisRoute(ctx context.Context, userID uint, host string, port int32) error {
	value, err := json.Marshal(map[string]any{
		"host": host,
		"port": port,
	})
	if err != nil {
		return err
	}
	return redisDo(ctx, "SET", outputEndpointRedisKey(userID), string(value))
}

func deleteOutputEndpointRedisRoute(ctx context.Context, userID uint) error {
	return redisDo(ctx, "DEL", outputEndpointRedisKey(userID))
}

func outputEndpointRedisKey(userID uint) string {
	return getEnv("FLUENTD_REDIS_PREFIX", getEnv("OUTPUT_ENDPOINT_REDIS_PREFIX", "")) +
		strconv.FormatUint(uint64(userID), 10)
}

func redisDo(ctx context.Context, args ...string) error {
	redisURL := getEnv("OUTPUT_ENDPOINT_REDIS_URL", getEnv("REDIS_URL", getEnv("REDISHOST", "redis://redis-0.redis.cm-client.svc.cluster.local:6379")))
	parsed, err := url.Parse(redisURL)
	if err != nil {
		return err
	}

	address := parsed.Host
	if address == "" {
		address = redisURL
	}
	if !strings.Contains(address, ":") {
		address += ":6379"
	}

	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	if parsed.User != nil {
		if password, ok := parsed.User.Password(); ok && password != "" {
			if err := redisRoundTrip(conn, reader, "AUTH", password); err != nil {
				return err
			}
		}
	}

	db := strings.TrimPrefix(parsed.Path, "/")
	if db != "" {
		if err := redisRoundTrip(conn, reader, "SELECT", db); err != nil {
			return err
		}
	}

	return redisRoundTrip(conn, reader, args...)
}

func redisRoundTrip(conn net.Conn, reader *bufio.Reader, args ...string) error {
	var command strings.Builder
	command.WriteString("*")
	command.WriteString(strconv.Itoa(len(args)))
	command.WriteString("\r\n")
	for _, arg := range args {
		command.WriteString("$")
		command.WriteString(strconv.Itoa(len(arg)))
		command.WriteString("\r\n")
		command.WriteString(arg)
		command.WriteString("\r\n")
	}

	if _, err := conn.Write([]byte(command.String())); err != nil {
		return err
	}

	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if strings.HasPrefix(line, "-") {
		return fmt.Errorf("redis command failed: %s", strings.TrimSpace(strings.TrimPrefix(line, "-")))
	}
	return nil
}

func getEnv(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func RegisterOutputEndpointRoutes(r *gin.RouterGroup, db *gorm.DB) {
	handler := NewOutputEndpointHandler(db)
	group := r.Group("/output-endpoints")
	{
		group.GET("/plugins", handler.ListPlugins)
		group.GET("", handler.ListEndpoints)
		group.POST("", handler.CreateEndpoint)
		group.PUT("/:id", handler.UpdateEndpoint)
		group.DELETE("/:id", handler.DeleteEndpoint)
	}
}

func buildOutputEndpointModel(userID uint, req dto.OutputEndpointUpsertRequest, existing *models.OutputEndpoint) (*models.OutputEndpoint, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	plugin := strings.TrimSpace(req.Plugin)
	if _, ok := outputPluginRegistry()[plugin]; !ok {
		return nil, fmt.Errorf("unsupported output plugin")
	}

	endpoint := &models.OutputEndpoint{
		UserID:  userID,
		Name:    name,
		Plugin:  plugin,
		Enabled: true,
		Config:  sanitizeOutputConfig(req.Config),
	}

	if existing != nil {
		endpoint.BaseModel = existing.BaseModel
		endpoint.Enabled = existing.Enabled
	}

	if req.Enabled != nil {
		endpoint.Enabled = *req.Enabled
	}

	return endpoint, nil
}

func sanitizeOutputConfig(config map[string]any) models.JSONMap {
	clean := models.JSONMap{}
	for key, value := range config {
		if isHiddenOutputField(key) {
			continue
		}
		clean[key] = value
	}
	return clean
}

func toOutputEndpointResponse(endpoint models.OutputEndpoint) dto.OutputEndpointResponse {
	return dto.OutputEndpointResponse{
		ID:        endpoint.ID,
		Name:      endpoint.Name,
		Plugin:    endpoint.Plugin,
		Enabled:   endpoint.Enabled,
		Config:    map[string]any(endpoint.Config),
		CreatedAt: endpoint.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: endpoint.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func outputPluginDescriptors() []dto.OutputEndpointPluginDescriptor {
	registry := outputPluginRegistry()
	descriptors := make([]dto.OutputEndpointPluginDescriptor, 0, len(registry))

	for _, entry := range outputPluginOrder() {
		sample, ok := registry[entry.plugin]
		if !ok {
			continue
		}

		descriptor := dto.OutputEndpointPluginDescriptor{
			Plugin:      entry.plugin,
			DisplayName: entry.displayName,
			Fields:      outputFieldDescriptors(sample),
			Prefill:     map[string]any{},
		}
		for _, field := range descriptor.Fields {
			if field.DefaultValue != nil {
				descriptor.Prefill[field.Key] = field.DefaultValue
			}
		}
		descriptors = append(descriptors, descriptor)
	}

	return descriptors
}

func outputFieldDescriptors(sample any) []dto.OutputEndpointFieldDescriptor {
	t := reflect.TypeOf(sample)
	fields := []dto.OutputEndpointFieldDescriptor{}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		key := strings.Split(field.Tag.Get("json"), ",")[0]
		if key == "" || key == "-" || isHiddenOutputField(key) {
			continue
		}

		fields = append(fields, dto.OutputEndpointFieldDescriptor{
			Key:          key,
			Label:        humanizeJSONKey(key),
			Type:         outputFieldType(field.Type),
			DefaultValue: parseOutputDefault(field.Tag.Get("default"), field.Type),
		})
	}

	return fields
}

func outputFieldType(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "number"
	case reflect.Slice:
		return "list"
	case reflect.Map, reflect.Struct:
		return "object"
	default:
		return "string"
	}
}

func parseOutputDefault(value string, t reflect.Type) any {
	if value == "" {
		return nil
	}

	switch t.Kind() {
	case reflect.Bool:
		return value == "true"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.Atoi(value)
		if err != nil {
			return nil
		}
		return i
	case reflect.Slice:
		if strings.TrimSpace(value) == "" {
			return []string{}
		}
		return splitAndCompact(value)
	case reflect.Map:
		if strings.TrimSpace(value) == "" {
			return map[string]string{}
		}
		parts := strings.Split(value, ",")
		items := map[string]string{}
		for _, part := range parts {
			key, val, ok := strings.Cut(part, "=")
			if ok {
				items[strings.TrimSpace(key)] = strings.TrimSpace(val)
			}
		}
		return items
	default:
		return value
	}
}

func humanizeJSONKey(key string) string {
	var out []rune
	for i, r := range key {
		if i == 0 {
			out = append(out, unicode.ToUpper(r))
			continue
		}
		if unicode.IsUpper(r) {
			out = append(out, ' ')
		}
		out = append(out, r)
	}
	return strings.ReplaceAll(string(out), "URL", "URL")
}

func isHiddenOutputField(key string) bool {
	return key == "match" || key == "matchRegex"
}

type outputPluginEntry struct {
	plugin      string
	displayName string
}

func outputPluginOrder() []outputPluginEntry {
	return []outputPluginEntry{
		{"azure_blob", "Azure Blob"},
		{"azure_data_explorer", "Azure Data Explorer"},
		{"azure_log_analytics", "Azure Log Analytics"},
		{"azure_logs_ingestion", "Azure Logs Ingestion"},
		{"cloudwatch", "CloudWatch"},
		{"counter", "Counter"},
		{"dash0", "Dash0"},
		{"datadog", "Datadog"},
		{"dynatrace", "Dynatrace"},
		{"elasticsearch", "Elasticsearch"},
		{"exit", "Exit"},
		{"file", "File"},
		{"flowcounter", "FlowCounter"},
		{"forward", "Forward"},
		{"gelf", "GELF"},
		{"google_chronicle", "Google Chronicle"},
		{"google_cloud_bigquery", "Google Cloud BigQuery"},
		{"http", "HTTP"},
		{"influxdb", "InfluxDB"},
		{"kafka", "Kafka"},
		{"kafka_rest", "Kafka REST Proxy"},
		{"kinesis_firehose", "Kinesis Firehose"},
		{"kinesis_streams", "Kinesis Streams"},
		{"logdna", "LogDNA"},
		{"loki", "Loki"},
		{"nats", "NATS"},
		{"newrelic", "New Relic"},
		{"null", "Null"},
		{"observe", "Observe"},
		{"oci", "OCI"},
		{"openobserve", "OpenObserve"},
		{"opentelemetry", "OpenTelemetry"},
		{"parseable", "Parseable"},
		{"plot", "Plot"},
		{"postgresql", "PostgreSQL"},
		{"prometheus_exporter", "Prometheus Exporter"},
		{"prometheus_remote_write", "Prometheus Remote Write"},
		{"s3", "S3"},
		{"skywalking", "SkyWalking"},
		{"slack", "Slack"},
		{"splunk", "Splunk"},
		{"stackdriver", "Stackdriver"},
		{"stdout", "Stdout"},
		{"syslog", "Syslog"},
		{"tcp", "TCP"},
		{"treasure_data", "Treasure Data"},
		{"udp", "UDP"},
		{"vivo_exporter", "Vivo Exporter"},
		{"websocket", "WebSocket"},
	}
}

func outputPluginRegistry() map[string]any {
	return map[string]any{
		"azure_blob":              fluentbitoutputs.AzureBlobOutput{},
		"azure_data_explorer":     fluentbitoutputs.AzureDataExplorerOutput{},
		"azure_log_analytics":     fluentbitoutputs.AzureLogAnalyticsOutput{},
		"azure_logs_ingestion":    fluentbitoutputs.AzureLogsIngestionOutput{},
		"cloudwatch":              fluentbitoutputs.CloudWatchOutput{},
		"counter":                 fluentbitoutputs.CounterOutput{},
		"dash0":                   fluentbitoutputs.Dash0Output{},
		"datadog":                 fluentbitoutputs.DatadogOutput{},
		"dynatrace":               fluentbitoutputs.DynatraceOutput{},
		"elasticsearch":           fluentbitoutputs.ElasticsearchOutput{},
		"exit":                    fluentbitoutputs.ExitOutput{},
		"file":                    fluentbitoutputs.FileOutput{},
		"flowcounter":             fluentbitoutputs.FlowCounterOutput{},
		"forward":                 fluentbitoutputs.ForwardOutput{},
		"gelf":                    fluentbitoutputs.GELFOutput{},
		"google_chronicle":        fluentbitoutputs.GoogleChronicleOutput{},
		"google_cloud_bigquery":   fluentbitoutputs.GoogleCloudBigQueryOutput{},
		"http":                    fluentbitoutputs.HTTPOutput{},
		"influxdb":                fluentbitoutputs.InfluxDBOutput{},
		"kafka":                   fluentbitoutputs.KafkaProducerOutput{},
		"kafka_rest":              fluentbitoutputs.KafkaRESTProxyOutput{},
		"kinesis_firehose":        fluentbitoutputs.KinesisFirehoseOutput{},
		"kinesis_streams":         fluentbitoutputs.KinesisStreamsOutput{},
		"logdna":                  fluentbitoutputs.LogDNAOutput{},
		"loki":                    fluentbitoutputs.LokiOutput{},
		"nats":                    fluentbitoutputs.NATSOutput{},
		"newrelic":                fluentbitoutputs.NewRelicOutput{},
		"null":                    fluentbitoutputs.NullOutput{},
		"observe":                 fluentbitoutputs.ObserveOutput{},
		"oci":                     fluentbitoutputs.OCIOutput{},
		"openobserve":             fluentbitoutputs.OpenObserveOutput{},
		"opentelemetry":           fluentbitoutputs.OpenTelemetryOutput{},
		"parseable":               fluentbitoutputs.ParseableOutput{},
		"plot":                    fluentbitoutputs.PlotOutput{},
		"postgresql":              fluentbitoutputs.PostgreSQLOutput{},
		"prometheus_exporter":     fluentbitoutputs.PrometheusExporterOutput{},
		"prometheus_remote_write": fluentbitoutputs.PrometheusRemoteWriteOutput{},
		"s3":                      fluentbitoutputs.S3Output{},
		"skywalking":              fluentbitoutputs.SkyWalkingOutput{},
		"slack":                   fluentbitoutputs.SlackOutput{},
		"splunk":                  fluentbitoutputs.SplunkOutput{},
		"stackdriver":             fluentbitoutputs.StackdriverOutput{},
		"stdout":                  fluentbitoutputs.StdoutOutput{},
		"syslog":                  fluentbitoutputs.SyslogOutput{},
		"tcp":                     fluentbitoutputs.TCPOutput{},
		"treasure_data":           fluentbitoutputs.TreasureDataOutput{},
		"udp":                     fluentbitoutputs.UDPOutput{},
		"vivo_exporter":           fluentbitoutputs.VivoExporterOutput{},
		"websocket":               fluentbitoutputs.WebSocketOutput{},
	}
}
