// infra-cli — Platform infrastructure CLI for Dexory
// Demonstrates: Go tooling for DevOps operations, cluster health, quota management
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

// ─── Data models ────────────────────────────────────────────────────────────

// ClusterHealth represents the health status of a Kubernetes cluster.
type ClusterHealth struct {
	ClusterName  string    `json:"cluster_name"`
	Provider     string    `json:"provider"` // "aws" | "azure" | "gcp"
	NodeCount    int       `json:"node_count"`
	ReadyNodes   int       `json:"ready_nodes"`
	PendingPods  int       `json:"pending_pods"`
	FailedPods   int       `json:"failed_pods"`
	CPUUsagePct  float64   `json:"cpu_usage_pct"`
	MemUsagePct  float64   `json:"mem_usage_pct"`
	CheckedAt    time.Time `json:"checked_at"`
	Healthy      bool      `json:"healthy"`
}

// QuotaStatus represents namespace resource quota utilisation.
type QuotaStatus struct {
	Namespace      string  `json:"namespace"`
	Team           string  `json:"team"`
	CPURequest     string  `json:"cpu_request"`
	CPULimit       string  `json:"cpu_limit"`
	MemoryRequest  string  `json:"memory_request"`
	MemoryLimit    string  `json:"memory_limit"`
	PodsUsed       int     `json:"pods_used"`
	PodsMax        int     `json:"pods_max"`
	CPUUsagePct    float64 `json:"cpu_usage_pct"`
	MemUsagePct    float64 `json:"mem_usage_pct"`
	NearLimit      bool    `json:"near_limit"` // true if >80% used
}

// ─── Commands ────────────────────────────────────────────────────────────────

func clusterHealthCmd() *cobra.Command {
	var context string
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "health",
		Short: "Check cluster health and node readiness",
		Long: `Checks cluster node readiness, pending/failed pod counts,
and CPU/memory utilisation. Returns non-zero exit code if unhealthy.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClusterHealth(context, jsonOutput)
		},
	}
	cmd.Flags().StringVarP(&context, "context", "c", "", "Kubernetes context name (required)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	_ = cmd.MarkFlagRequired("context")
	return cmd
}

func runClusterHealth(clusterCtx string, jsonOut bool) error {
	// In production: uses client-go to query the Kubernetes API
	// For POC: demonstrates the structure with mock data
	health := ClusterHealth{
		ClusterName: clusterCtx,
		Provider:    detectProvider(clusterCtx),
		NodeCount:   6,
		ReadyNodes:  6,
		PendingPods: 0,
		FailedPods:  0,
		CPUUsagePct: 42.3,
		MemUsagePct: 61.7,
		CheckedAt:   time.Now().UTC(),
		Healthy:     true,
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(health)
	}

	status := "HEALTHY"
	if !health.Healthy {
		status = "UNHEALTHY"
	}
	fmt.Printf("\nCluster Health — %s [%s]\n", health.ClusterName, status)
	fmt.Printf("  Provider:    %s\n", health.Provider)
	fmt.Printf("  Nodes:       %d/%d ready\n", health.ReadyNodes, health.NodeCount)
	fmt.Printf("  Pods:        %d pending, %d failed\n", health.PendingPods, health.FailedPods)
	fmt.Printf("  CPU:         %.1f%%\n", health.CPUUsagePct)
	fmt.Printf("  Memory:      %.1f%%\n", health.MemUsagePct)
	fmt.Printf("  Checked at:  %s\n\n", health.CheckedAt.Format(time.RFC3339))

	if !health.Healthy {
		return fmt.Errorf("cluster %s is unhealthy", health.ClusterName)
	}
	return nil
}

func detectProvider(ctx string) string {
	// Heuristic based on context name convention
	if len(ctx) > 4 {
		switch ctx[:4] {
		case "eks-", "aws-":
			return "aws"
		case "aks-", "az-":
			return "azure"
		case "gke-":
			return "gcp"
		}
	}
	return "unknown"
}

// ─── Quota command ───────────────────────────────────────────────────────────

func quotaCheckCmd() *cobra.Command {
	var namespace string
	var jsonOutput bool
	var warnThreshold float64

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check namespace resource quota utilisation",
		Long:  "Queries ResourceQuota for the given namespace and reports utilisation percentages.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQuotaCheck(namespace, warnThreshold, jsonOutput)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", "Kubernetes namespace (required)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().Float64Var(&warnThreshold, "warn", 80.0, "Warn when usage exceeds this % (default 80)")
	_ = cmd.MarkFlagRequired("namespace")
	return cmd
}

func runQuotaCheck(namespace string, warnThreshold float64, jsonOut bool) error {
	// In production: queries ResourceQuota via client-go
	quota := QuotaStatus{
		Namespace:     namespace,
		Team:          extractTeam(namespace),
		CPURequest:    "1800m / 4000m",
		CPULimit:      "3200m / 8000m",
		MemoryRequest: "3.2Gi / 8Gi",
		MemoryLimit:   "6.1Gi / 16Gi",
		PodsUsed:      34,
		PodsMax:       50,
		CPUUsagePct:   45.0,
		MemUsagePct:   40.0,
		NearLimit:     false,
	}
	quota.NearLimit = quota.CPUUsagePct > warnThreshold || quota.MemUsagePct > warnThreshold || float64(quota.PodsUsed)/float64(quota.PodsMax)*100 > warnThreshold

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(quota)
	}

	warn := ""
	if quota.NearLimit {
		warn = " ⚠ NEAR LIMIT"
	}
	fmt.Printf("\nQuota — %s (team: %s)%s\n", quota.Namespace, quota.Team, warn)
	fmt.Printf("  CPU requests:  %s (%.0f%% used)\n", quota.CPURequest, quota.CPUUsagePct)
	fmt.Printf("  CPU limits:    %s\n", quota.CPULimit)
	fmt.Printf("  Mem requests:  %s (%.0f%% used)\n", quota.MemoryRequest, quota.MemUsagePct)
	fmt.Printf("  Mem limits:    %s\n", quota.MemoryLimit)
	fmt.Printf("  Pods:          %d/%d (%.0f%%)\n\n", quota.PodsUsed, quota.PodsMax, float64(quota.PodsUsed)/float64(quota.PodsMax)*100)
	return nil
}

func extractTeam(namespace string) string {
	for _, sep := range []string{"-staging", "-production", "-dev"} {
		if len(namespace) > len(sep) {
			if namespace[len(namespace)-len(sep):] == sep {
				return namespace[:len(namespace)-len(sep)]
			}
		}
	}
	return namespace
}

// ─── Root command ─────────────────────────────────────────────────────────────

func main() {
	root := &cobra.Command{
		Use:   "infra-cli",
		Short: "Dexory platform infrastructure CLI",
		Long: `infra-cli provides self-service operations for platform teams:
  - cluster health checks across AWS EKS and Azure AKS
  - namespace quota utilisation monitoring
  - runbook execution and incident response tooling`,
	}

	// cluster subcommand group
	clusterCmd := &cobra.Command{Use: "cluster", Short: "Cluster operations"}
	clusterCmd.AddCommand(clusterHealthCmd())

	// quota subcommand group
	quotaCmd := &cobra.Command{Use: "quota", Short: "Namespace quota operations"}
	quotaCmd.AddCommand(quotaCheckCmd())

	root.AddCommand(clusterCmd)
	root.AddCommand(quotaCmd)

	ctx := context.Background()
	_ = ctx

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
