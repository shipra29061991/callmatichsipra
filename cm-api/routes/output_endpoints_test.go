package routes

import (
	"cm-api/models"
	"testing"
)

func TestOutputEndpointOptionsMapsLogDNAMetadata(t *testing.T) {
	options := outputEndpointOptions("logdna", models.JSONMap{}, map[string]string{
		"app_instance": "orders-api",
	})

	if options["App"] != "$app_instance" {
		t.Fatalf("App = %q, want $app_instance", options["App"])
	}
	if options["Hostname"] != "$node" {
		t.Fatalf("Hostname = %q, want $node", options["Hostname"])
	}
}

func TestOutputEndpointOptionsReplacesLogDNADefaultApp(t *testing.T) {
	options := outputEndpointOptions("logdna", models.JSONMap{
		"app": "Fluent Bit",
	}, map[string]string{
		"app_instance": "orders-api",
	})

	if options["App"] != "$app_instance" {
		t.Fatalf("App = %q, want $app_instance", options["App"])
	}
}

func TestOutputEndpointOptionsKeepsExplicitLogDNAMetadata(t *testing.T) {
	options := outputEndpointOptions("logdna", models.JSONMap{
		"app":      "custom-app",
		"hostname": "custom-node",
	}, map[string]string{
		"app_instance": "orders-api",
	})

	if options["App"] != "custom-app" {
		t.Fatalf("App = %q, want explicit custom-app", options["App"])
	}
	if options["Hostname"] != "custom-node" {
		t.Fatalf("Hostname = %q, want explicit custom-node", options["Hostname"])
	}
}

func TestOutputEndpointOptionsMapsCompatibleOutputMetadata(t *testing.T) {
	for _, tc := range []struct {
		plugin string
		want   map[string]string
	}{
		{
			plugin: "datadog",
			want: map[string]string{
				"DD_Service":  "$app_instance",
				"DD_Hostname": "$node",
			},
		},
		{
			plugin: "skywalking",
			want: map[string]string{
				"Service_Name": "$app_instance",
			},
		},
	} {
		t.Run(tc.plugin, func(t *testing.T) {
			options := outputEndpointOptions(tc.plugin, models.JSONMap{}, map[string]string{
				"app_instance": "orders-api",
			})

			for key, value := range tc.want {
				if options[key] != value {
					t.Fatalf("%s = %q, want %q", key, options[key], value)
				}
			}
		})
	}
}
