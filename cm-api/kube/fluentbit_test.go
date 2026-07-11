package kube

import (
	"cm-api/dto"
	"context"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestCreateOrUpdateFluentBitDeploymentCreatesConfigMapAndDeployment(t *testing.T) {
	ctx := context.Background()
	client := &CmClient{
		KubeClient: fake.NewSimpleClientset(),
	}

	req := dto.FluentBitDeploymentValues{
		Name:            "output-endpoint-1-http",
		Namespace:       "cm-client",
		ImageRepository: "fluent/fluent-bit:3.2",
		Labels: map[string]string{
			"app.kubernetes.io/name":     "output-endpoint-1-http",
			"app.kubernetes.io/instance": "output-endpoint-1-http",
		},
		SelectorLabels: map[string]string{
			"app.kubernetes.io/name":     "output-endpoint-1-http",
			"app.kubernetes.io/instance": "output-endpoint-1-http",
		},
		Config: dto.FluentBitConfig{
			Inputs: []dto.FluentBitSection{
				{
					Name: "forward",
					Options: map[string]string{
						"Listen": "0.0.0.0",
						"Port":   "24224",
						"Tag":    "tenant.7",
					},
				},
			},
			Outputs: []dto.FluentBitSection{
				{
					Name: "http",
					Options: map[string]string{
						"Match":       "*",
						"Host":        "logs.example.com",
						"Port":        "443",
						"URI":         "/ingest",
						"HTTP_Method": "POST",
					},
				},
			},
		},
	}

	deployment, err := client.CreateOrUpdateFluentBitDeployment(ctx, req)
	if err != nil {
		t.Fatalf("CreateOrUpdateFluentBitDeployment returned error: %v", err)
	}

	if deployment.Name != req.Name {
		t.Fatalf("deployment name = %q, want %q", deployment.Name, req.Name)
	}
	if deployment.Namespace != req.Namespace {
		t.Fatalf("deployment namespace = %q, want %q", deployment.Namespace, req.Namespace)
	}
	if deployment.Spec.Replicas == nil || *deployment.Spec.Replicas != 1 {
		t.Fatalf("deployment replicas = %v, want 1", deployment.Spec.Replicas)
	}

	container := deployment.Spec.Template.Spec.Containers[0]
	if container.Image != req.ImageRepository {
		t.Fatalf("container image = %q, want %q", container.Image, req.ImageRepository)
	}
	if len(container.VolumeMounts) == 0 || container.VolumeMounts[0].Name != "fluent-bit-config" {
		t.Fatalf("first volume mount = %#v, want fluent-bit-config", container.VolumeMounts)
	}

	configMap, err := client.KubeClient.CoreV1().
		ConfigMaps(req.Namespace).
		Get(ctx, "output-endpoint-1-http-fluent-bit-config", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("failed to get fluent-bit configmap: %v", err)
	}

	config := configMap.Data[defaultFluentBitConfigName]
	for _, want := range []string{
		"[INPUT]",
		"    Name forward",
		"    Listen 0.0.0.0",
		"    Port 24224",
		"    Tag tenant.7",
		"[FILTER]",
		"    Name record_modifier",
		"    Record app output-endpoint-1-http",
		"    Record app_instance output-endpoint-1-http",
		"    Record container fluent-bit",
		"    Record deployment output-endpoint-1-http",
		"[OUTPUT]",
		"    Name http",
		"    Host logs.example.com",
		"    Match *",
		"    URI /ingest",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("rendered config missing %q:\n%s", want, config)
		}
	}
}

func TestRenderFluentBitConfigAddsKubernetesLogFields(t *testing.T) {
	config, err := renderFluentBitConfig(dto.FluentBitDeploymentValues{
		Name:          "deployment-svc-1",
		Namespace:     "tenant-a",
		ContainerName: "app",
		Labels: map[string]string{
			CmAppNameLabel:      "deployment-svc-1",
			CmAppInstanceLabel:  "deployment-svc-1",
			DeploymentNameLabel: "deployment-svc-1",
			NamespaceLabel:      "tenant-a",
			ServiceIdLabel:      "svc-1",
			ServiceNameLabel:    "billing-api",
		},
		Config: dto.FluentBitConfig{
			Outputs: []dto.FluentBitSection{
				{
					Name: "http",
					Options: map[string]string{
						"Match": "*",
						"Host":  "logs.example.com",
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("renderFluentBitConfig returned error: %v", err)
	}

	for _, want := range []string{
		"[FILTER]",
		"    Name record_modifier",
		"    Match *",
		"    Record app billing-api",
		"    Record app_instance deployment-svc-1",
		"    Record container app",
		"    Record deployment deployment-svc-1",
		"    Record namespace tenant-a",
		"    Record service_id svc-1",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("rendered config missing %q:\n%s", want, config)
		}
	}
}

func TestRenderFluentBitConfigAllowsDynamicLogFieldOverrides(t *testing.T) {
	config, err := renderFluentBitConfig(dto.FluentBitDeploymentValues{
		Name:          "deployment-svc-1",
		Namespace:     "tenant-a",
		ContainerName: "app",
		Labels: map[string]string{
			CmAppNameLabel:   "deployment-svc-1",
			ServiceNameLabel: "billing-api",
		},
		Config: dto.FluentBitConfig{
			LogFields: map[string]string{
				"app":       "checkout-api",
				"container": "worker",
				"team":      "platform",
			},
			Outputs: []dto.FluentBitSection{
				{
					Name: "http",
					Options: map[string]string{
						"Match": "*",
						"Host":  "logs.example.com",
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("renderFluentBitConfig returned error: %v", err)
	}

	for _, want := range []string{
		"    Record app checkout-api",
		"    Record container worker",
		"    Record team platform",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("rendered config missing %q:\n%s", want, config)
		}
	}
	if strings.Contains(config, "    Record app billing-api") {
		t.Fatalf("rendered config did not override app field:\n%s", config)
	}
}

func TestCreateOrUpdateFluentBitDeploymentReturnsErrorAndCreatesNothingWithoutOutputs(t *testing.T) {
	ctx := context.Background()
	client := &CmClient{
		KubeClient: fake.NewSimpleClientset(),
	}

	req := dto.FluentBitDeploymentValues{
		Name:            "output-endpoint-missing-output",
		Namespace:       "cm-client",
		ImageRepository: "fluent/fluent-bit:3.2",
	}

	_, err := client.CreateOrUpdateFluentBitDeployment(ctx, req)
	if err == nil {
		t.Fatal("CreateOrUpdateFluentBitDeployment returned nil error, want missing output error")
	}
	if !strings.Contains(err.Error(), "requires at least one output") {
		t.Fatalf("error = %q, want missing output error", err.Error())
	}

	_, err = client.KubeClient.CoreV1().
		ConfigMaps(req.Namespace).
		Get(ctx, fluentBitConfigMapName(req.Name), metav1.GetOptions{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("configmap lookup error = %v, want not found", err)
	}

	_, err = client.KubeClient.AppsV1().
		Deployments(req.Namespace).
		Get(ctx, req.Name, metav1.GetOptions{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("deployment lookup error = %v, want not found", err)
	}
}

func TestBuildFluentBitConfigDataIncludesRenderedConfigAndExtraFiles(t *testing.T) {
	data, err := buildFluentBitConfigData(dto.FluentBitDeploymentValues{
		Name: "output-endpoint-1-http",
		Config: dto.FluentBitConfig{
			Outputs: []dto.FluentBitSection{
				{
					Name: "http",
					Options: map[string]string{
						"Match": "*",
						"Host":  "logs.example.com",
					},
				},
			},
			ExtraFiles: map[string]string{
				"parsers.conf":             "[PARSER]\n",
				defaultFluentBitConfigName: "ignored",
				"":                         "ignored",
			},
		},
	})
	if err != nil {
		t.Fatalf("buildFluentBitConfigData returned error: %v", err)
	}

	if _, ok := data[defaultFluentBitConfigName]; !ok {
		t.Fatalf("data missing %q: %#v", defaultFluentBitConfigName, data)
	}
	if data["parsers.conf"] != "[PARSER]\n" {
		t.Fatalf("parsers.conf = %q, want extra file contents", data["parsers.conf"])
	}
	if data[defaultFluentBitConfigName] == "ignored" {
		t.Fatal("default config file was overwritten by ExtraFiles")
	}
	if _, ok := data[""]; ok {
		t.Fatal("empty extra file name was included")
	}
}

func TestRenderFluentBitConfigDefaultsToForwardInput(t *testing.T) {
	t.Setenv(fluentdURLEnvVar, "fluentd.cm-client.svc.cluster.local")
	t.Setenv(fluentdPortEnvVar, "24225")

	config, err := renderFluentBitConfig(dto.FluentBitDeploymentValues{
		Config: dto.FluentBitConfig{
			Outputs: []dto.FluentBitSection{
				{
					Name: "http",
					Options: map[string]string{
						"Match": "*",
						"Host":  "logs.example.com",
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("renderFluentBitConfig returned error: %v", err)
	}

	for _, want := range []string{
		"[SERVICE]",
		"    Daemon Off",
		"    Flush 1",
		"    Log_Level info",
		"[INPUT]",
		"    Name forward",
		"    Listen fluentd.cm-client.svc.cluster.local",
		"    Port 24225",
		"[OUTPUT]",
		"    Name http",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("rendered config missing %q:\n%s", want, config)
		}
	}

	for _, notWant := range []string{
		"Name tail",
		"Path /var/log/containers/*.log",
		"Name stdout",
	} {
		if strings.Contains(config, notWant) {
			t.Fatalf("rendered config contains %q, want it absent:\n%s", notWant, config)
		}
	}
}

func TestRenderFluentBitConfigReturnsErrorWithoutOutputs(t *testing.T) {
	_, err := renderFluentBitConfig(dto.FluentBitDeploymentValues{})
	if err == nil {
		t.Fatal("renderFluentBitConfig returned nil error, want missing output error")
	}
	if !strings.Contains(err.Error(), "requires at least one output") {
		t.Fatalf("error = %q, want missing output error", err.Error())
	}
}

func TestWriteFluentBitSectionRendersSortedOptionsAndSkipsEmptyValues(t *testing.T) {
	var b strings.Builder
	err := writeFluentBitSection(&b, "OUTPUT", "http", map[string]string{
		"URI":   "/ingest",
		"Host":  "logs.example.com",
		"Name":  "ignored",
		"Empty": "",
	})
	if err != nil {
		t.Fatalf("writeFluentBitSection returned error: %v", err)
	}

	want := "[OUTPUT]\n" +
		"    Name http\n" +
		"    Host logs.example.com\n" +
		"    URI /ingest\n\n"
	if b.String() != want {
		t.Fatalf("section = %q, want %q", b.String(), want)
	}
}

func TestWriteFluentBitSectionRequiresNameForNonServiceSections(t *testing.T) {
	var b strings.Builder
	err := writeFluentBitSection(&b, "OUTPUT", "", map[string]string{"Match": "*"})
	if err == nil {
		t.Fatal("writeFluentBitSection returned nil error, want missing name error")
	}
	if !strings.Contains(err.Error(), "output section name is required") {
		t.Fatalf("error = %q, want missing output section name error", err.Error())
	}
}

func TestFluentBitConfigMapName(t *testing.T) {
	got := fluentBitConfigMapName("output-endpoint-1-http")
	want := "output-endpoint-1-http-fluent-bit-config"
	if got != want {
		t.Fatalf("fluentBitConfigMapName() = %q, want %q", got, want)
	}
}
