package routes

import (
	"bytes"
	"cm-api/dto"
	"cm-api/utils"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	json "github.com/json-iterator/go"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	JobActive    int32 = 1
	JobCompleted int32 = 2
	JobFailed    int32 = 3
)

func resolveRelativeTime(last string) (time.Time, time.Time, error) {
	now := time.Now().UTC()
	dur, err := time.ParseDuration(last)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	from := now.Add(-dur)
	to := now
	return from, to, nil
}

type LogHandler struct {
	ES    *elasticsearch.Client
	Index string
}

func NewLogHandler(es *elasticsearch.Client, index string) *LogHandler {
	return &LogHandler{
		ES:    es,
		Index: index,
	}
}

func (h *LogHandler) GetLabelKeys(ctx *gin.Context) {

	res, err := h.ES.FieldCaps(
		h.ES.FieldCaps.WithContext(context.Background()),
		h.ES.FieldCaps.WithIndex(h.Index),
		h.ES.FieldCaps.WithFields("*"),
		h.ES.FieldCaps.WithTypes("keyword"),
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": res.String()})
		return
		// return nil, fmt.Errorf("field_caps error: %s", res.String())
	}

	var fc struct {
		Fields map[string]map[string]interface{} `json:"fields"`
	}

	if err := json.NewDecoder(res.Body).Decode(&fc); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	keys := make([]string, 0, len(fc.Fields))
	for field := range fc.Fields {
		keys = append(keys, strings.TrimPrefix(field, "labels."))
	}

	ctx.JSON(http.StatusOK, keys)
}

func (h *LogHandler) buildSearchQuery(p dto.LogSearchParams) dto.ESQuery {

	// Log the query for debugging/testing
	logger := utils.GetLogger(nil, utils.GetLogOptions())

	must := []dto.MatchQuery{}
	filter := []any{}

	for label, values := range p.Labels {
		if len(values) == 0 {
			continue
		}

		filter = append(filter, dto.TermsQuery{
			Terms: map[string][]string{
				fmt.Sprintf("labels.%s", label): values,
			},
		})

	}

	if p.StartTime != nil || p.EndTime != nil {

		rangeCond := dto.RangeCondition{}

		if p.StartTime != nil {
			rangeCond.Gte = p.StartTime.Format(time.RFC3339)
		}

		if p.EndTime != nil {
			rangeCond.Lte = p.EndTime.Format(time.RFC3339)
		}

		filter = append(filter, dto.RangeQuery{
			Range: map[string]dto.RangeCondition{
				"@timestamp": rangeCond,
			},
		})

	}

	if strings.TrimSpace(p.Message) != "" {

		must = append(must, dto.MatchQuery{
			Match: map[string]string{
				"message": p.Message,
			},
		})

	}

	boolQuery := dto.ESBoolQuery{
		Must:   must,
		Filter: filter,
	}

	query := dto.ESQuery{
		Query: dto.ESQueryWrapper{
			Bool: boolQuery,
		},
		Sort: []dto.ESSort{
			{
				Timestamp: dto.SortOrder{
					Order: "asc",
				},
			},
		},
		From: int32(p.From),
		Size: int32(p.Size),
	}

	queryJSON, _ := json.Marshal(query)
	logger.Debug("Elasticsearch query:", "query", string(queryJSON))
	return query

}

func (h *LogHandler) buildSearchCountQuery(p dto.LogSearchParams) map[string]interface{} {

	must := make([]map[string]interface{}, 0)
	filter := make([]map[string]interface{}, 0)

	// Labels filter
	for label, values := range p.Labels {
		if len(values) == 0 {
			continue
		}
		filter = append(filter, map[string]interface{}{
			"terms": map[string]interface{}{
				fmt.Sprintf("labels.%s", label): values,
			},
		})
	}

	// Time range
	if p.StartTime != nil || p.EndTime != nil {
		rangeQuery := map[string]interface{}{}

		if p.StartTime != nil {
			rangeQuery["gt"] = p.StartTime.Format(time.RFC3339)
		}
		if p.EndTime != nil {
			rangeQuery["lte"] = p.EndTime.Format(time.RFC3339)
		}

		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": rangeQuery,
			},
		})
	}

	// Message search
	if strings.TrimSpace(p.Message) != "" {
		must = append(must, map[string]interface{}{
			"match": map[string]interface{}{
				"message": p.Message,
			},
		})
	}

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   must,
				"filter": filter,
			},
		},
	}

}

func (h *LogHandler) GetLabelValues(
	c *gin.Context,

) {

	var params dto.LabelSearchParams

	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if params.Size == 0 {
		params.Size = 50
	}

	filters := make([]map[string]interface{}, 0)

	for k, values := range params.SelectedLabels {
		if k == params.Label || len(values) == 0 {
			continue
		}

		filters = append(filters, map[string]interface{}{
			"terms": map[string]interface{}{
				fmt.Sprintf("labels.%s", k): values,
			},
		})
	}

	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": filters,
			},
		},
		"aggs": map[string]interface{}{
			"values": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": fmt.Sprintf("labels.%s", params.Label),
					"size":  params.Size,
				},
			},
		},
	}

	body, _ := json.Marshal(query)

	res, err := h.ES.Search(
		h.ES.Search.WithContext(c),
		h.ES.Search.WithIndex(h.Index),
		h.ES.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.String()})
		return
	}

	var out struct {
		Aggregations struct {
			Values struct {
				Buckets []struct {
					Key string `json:"key"`
				} `json:"buckets"`
			} `json:"values"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	values := make([]string, 0, len(out.Aggregations.Values.Buckets))
	for _, b := range out.Aggregations.Values.Buckets {
		values = append(values, b.Key)
	}
	c.JSON(http.StatusOK, values)
}

func (h *LogHandler) GetSearchCount(ctx context.Context, params dto.LogSearchParams) (int64, error) {

	query := h.buildSearchCountQuery(params)

	body, err := json.Marshal(query)
	if err != nil {
		return 0, err
	}

	res, err := h.ES.Count(
		h.ES.Count.WithContext(context.Background()),
		h.ES.Count.WithIndex(h.Index),
		h.ES.Count.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return 0, fmt.Errorf("count API error: %s", res.String())
	}

	var response struct {
		Count int64 `json:"count"`
	}

	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return 0, err
	}

	return response.Count, nil

}

func (h *LogHandler) ShrinkTimeRangeFromStart(
	ctx context.Context,
	params dto.LogSearchParams,
	target int64,
) (time.Time, time.Time, error) {

	low := *params.StartTime
	high := *params.EndTime

	// Check if current range already fits
	count, err := h.GetSearchCount(ctx, params)
	if err != nil {
		return *params.StartTime, *params.EndTime, err
	}

	if count <= target {
		return *params.StartTime, *params.EndTime, nil
	}

	var bestStart time.Time

	// Binary search on start time
	for low.Before(high) {
		mid := low.Add(high.Sub(low) / 2)

		params.StartTime = &mid
		count, err := h.GetSearchCount(ctx, params)
		if err != nil {
			return *params.StartTime, *params.EndTime, err
		}

		if count > target {
			// Still too many docs → move start forward
			low = mid.Add(time.Millisecond)
		} else {
			// Acceptable → try expanding backward
			bestStart = mid
			high = mid
		}

		if high.Sub(low) < time.Millisecond {
			break
		}
	}

	return bestStart, *params.EndTime, nil
}

func (h *LogHandler) ShrinkTimeRange(
	ctx context.Context,
	params dto.LogSearchParams,
	target int64,
) (time.Time, time.Time, error) {

	low := *params.StartTime
	high := *params.EndTime

	// First check if entire range already satisfies condition
	count, err := h.GetSearchCount(ctx, params)
	if err != nil {
		return *params.StartTime, *params.EndTime, err
	}

	if count <= target {
		return *params.StartTime, *params.EndTime, nil
	}

	var bestEnd time.Time

	// Binary search
	for low.Before(high) {
		mid := low.Add(high.Sub(low) / 2)
		params.EndTime = &mid
		count, err := h.GetSearchCount(ctx, params)
		if err != nil {
			return *params.StartTime, *params.EndTime, err
		}

		if count > target {
			// Too many docs → shrink upper bound
			high = mid
		} else {
			// Acceptable → try extending forward
			bestEnd = mid
			low = mid.Add(time.Millisecond)
		}

		// Stop when range is very small
		if high.Sub(low) < time.Millisecond {
			break
		}
	}

	return *params.StartTime, bestEnd, nil
}

func (h *LogHandler) SearchLogs(
	c *gin.Context,
) {

	var params dto.LogSearchParams

	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if params.Direction == "up" {

		start, end, err := h.ShrinkTimeRangeFromStart(c, params, 1000)

		if err != nil {
			c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			return
		}

		params.StartTime = &start
		params.EndTime = &end

	}

	if params.Direction == "down" {

		start, end, err := h.ShrinkTimeRange(c, params, 1000)

		if err != nil {
			c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			return
		}

		params.StartTime = &start
		params.EndTime = &end
	}

	if params.Size == 0 {
		params.Size = 500
	}

	query := h.buildSearchQuery(params)

	body, err := json.Marshal(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	res, err := h.ES.Search(
		h.ES.Search.WithContext(c),
		h.ES.Search.WithIndex(h.Index),
		h.ES.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.String()})
		return
	}

	// var out map[string]interface{}
	var esRes struct {
		ScrollID string `json:"_scroll_id"`
		Hits     struct {
			Hits []struct {
				Source dto.LogMessage `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esRes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logs := make([]dto.LogMessage, 0, len(esRes.Hits.Hits))
	for _, hit := range esRes.Hits.Hits {
		logs = append(logs, hit.Source)
	}

	resp := &dto.LogsResponse{
		Logs: logs}

	c.JSON(http.StatusOK, resp)
}

func RegisterLogHandler(rgroup *gin.RouterGroup, es *elasticsearch.Client) error {
	index := utils.GetEnv("ES_INDEX", "kube-*")
	handler := NewLogHandler(es, index)
	routegroup := rgroup.Group("/logs")
	routegroup.POST("/logs", handler.SearchLogs)
	routegroup.GET("/labels/keys", handler.GetLabelKeys)
	routegroup.GET("/labels/values", handler.GetLabelValues)
	return nil
}
