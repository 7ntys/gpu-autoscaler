package main

import (
    "context"
    "flag"
    "fmt"
    "log"
    "time"

    "github.com/kedacore/keda/v2/pkg/scalers/externalscaler"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func main() {
    addr := flag.String("addr", "localhost:8080", "external scaler gRPC address")
    prom := flag.String("prom", "", "Prometheus base URL (e.g. http://localhost:9090)")
    query := flag.String("query", "", "PromQL query (e.g. scalar(1))")
    threshold := flag.Float64("threshold", 0, "activation threshold")
    metric := flag.String("metric", "gpu_external_metric", "metric name used by KEDA")
    target := flag.Int64("target", 1, "KEDA target size")
    timeout := flag.Int("timeout", 5, "Prometheus timeout seconds (metadata)")
    name := flag.String("name", "smoke-scaler", "ScaledObject name (for test request)")
    ns := flag.String("ns", "default", "ScaledObject namespace (for test request)")
    specOnly := flag.Bool("spec-only", false, "only call GetMetricSpec (skip queries)")
    flag.Parse()

    fmt.Println("target :", *target)

    conn, err := grpc.Dial(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("dial error: %v", err)
    }
    defer conn.Close()

    client := externalscaler.NewExternalScalerClient(conn)

    // Build base metadata map
    md := map[string]string{
        "metricName": *metric,
    }
    if *prom != "" {
        md["prometheusUrl"] = *prom
    }
    if *query != "" {
        md["query"] = *query
    }
    if *timeout > 0 {
        md["timeout"] = fmt.Sprintf("%d", *timeout)
    }
    if *threshold != 0 {
        md["activationThreshold"] = fmt.Sprintf("%g", *threshold)
    }

    ref := &externalscaler.ScaledObjectRef{
        Name:           *name,
        Namespace:      *ns,
        ScalerMetadata: md,
    }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // GetMetricSpec
    specResp, err := client.GetMetricSpec(ctx, ref)
    if err != nil {
        log.Fatalf("GetMetricSpec error: %v", err)
    }
    fmt.Printf("GetMetricSpec OK: %+v\n", specResp.MetricSpecs)

    if *specOnly {
        return
    }

    if md["prometheusUrl"] == "" || md["query"] == "" {
        log.Fatalf("prom and query are required for IsActive/GetMetrics; provide -prom and -query")
    }

    // IsActive
    activeResp, err := client.IsActive(ctx, ref)
    if err != nil {
        fmt.Printf("IsActive error: %v\n", err)
    } else {
        fmt.Printf("IsActive OK: result=%v\n", activeResp.Result)
    }

    // GetMetrics
    gmReq := &externalscaler.GetMetricsRequest{ScaledObjectRef: ref, MetricName: *metric}
    metricsResp, err := client.GetMetrics(ctx, gmReq)
    if err != nil {
        fmt.Printf("GetMetrics error: %v\n", err)
    } else {
        fmt.Printf("GetMetrics OK: %+v\n", metricsResp.MetricValues)
    }
}

