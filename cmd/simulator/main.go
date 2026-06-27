package main

import (
	"context"
	"log"
	"log/slog"
	"math/rand/v2"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

var reliability = 90

type NodeStatus int

const (
	NodeStatusHealthy NodeStatus = iota
	NodeStatusDegraded
	NodeStatusOffline
)

type JobStatus int

const (
	JobStatusPending JobStatus = iota
	JobStatusRunning
	JobStatusFailed
	JobStatusCompleted
)

type GPU struct {
	ID, ActiveJobID         string
	Temperature, MemoryUsed int
	Utilization             float32
	IsAllocated             bool
}

type Node struct {
	ID                 string
	TotalCPU, TotalRAM int
	Status             NodeStatus
	GPUs               []GPU
}

func (n *Node) FreeGPUCount() int {
	count := 0
	for _, gpu := range n.GPUs {
		if !gpu.IsAllocated {
			count++
		}
	}

	return count
}

type Job struct {
	ID                  string
	RequestedGPUs       int
	State               JobStatus
	Runtime, MaxRuntime int
}

type Cluster struct {
	Nodes []Node
	Jobs  []Job
}

func (c *Cluster) attemptSchedule(job *Job) bool {
	bestFitIdx := -1
	for index, node := range c.Nodes {
		if node.FreeGPUCount() >= job.RequestedGPUs {
			if bestFitIdx == -1 || node.FreeGPUCount() < c.Nodes[bestFitIdx].FreeGPUCount() {
				bestFitIdx = index
			}
		}
	}

	if bestFitIdx == -1 {
		return false
	}

	allocatedCount := 0

	for idx := range c.Nodes[bestFitIdx].GPUs {
		gpu := &c.Nodes[bestFitIdx].GPUs[idx]

		if allocatedCount >= job.RequestedGPUs {
			break
		}

		if !gpu.IsAllocated {
			gpu.IsAllocated = true
			gpu.ActiveJobID = job.ID
			allocatedCount++
		}
	}

	job.State = JobStatusRunning

	slog.Info("job_scheduled", "job_id", job.ID, "node_id", c.Nodes[bestFitIdx].ID, "gpus_allocated", job.RequestedGPUs)
	return true

}

func (c *Cluster) CleanUp(job *Job) {
	for j := range c.Nodes {
		for k := range c.Nodes[j].GPUs {
			gpu := &c.Nodes[j].GPUs[k]
			if gpu.IsAllocated && gpu.ActiveJobID == job.ID {
				gpu.IsAllocated = false
				gpu.ActiveJobID = ""
			}
		}
	}
}

func (c *Cluster) Tick() {
	for i := range c.Jobs {
		job := &c.Jobs[i]
		switch job.State {
		case JobStatusRunning:
			job.Runtime++
			chaos := rand.IntN(100)
			if chaos < 100-reliability {
				job.State = JobStatusFailed
				c.CleanUp(job)
			} else if job.Runtime == job.MaxRuntime {
				job.State = JobStatusCompleted
				c.CleanUp(job)
			}
		case JobStatusPending:
			c.attemptSchedule(job)
		}
	}

	var activeJobs []Job
	for i := range c.Jobs {
		job := &c.Jobs[i]
		if job.State == JobStatusPending || job.State == JobStatusRunning {
			activeJobs = append(activeJobs, *job)
		} else {
			event := "job_completed"
			level := slog.LevelInfo
			reason := ""

			if job.State == JobStatusFailed {
				event = "job_failed"
				level = slog.LevelError
				reasons := []string{"CUDA Out of Memory", "NCCL Timeout", "Node Kernel Panic", "GPU Thermal Throttle"}
				reason = reasons[rand.IntN(len(reasons))]
			}

			slog.Log(context.Background(), level, event,
				"job_id", job.ID,
				"requested_gpus", job.RequestedGPUs,
				"runtime_ticks", job.Runtime,
				"error_reason", reason,
			)
		}

	}
	c.Jobs = activeJobs
}

var spawnProbability = 20
var validGPUReqs = []int{1, 2, 4, 8}

func (c *Cluster) spawnRandomJobs() {
	num := rand.IntN(100)
	if num >= spawnProbability {
		return
	}

	newJob := Job{
		ID:            uuid.NewString(),
		RequestedGPUs: validGPUReqs[rand.IntN(len(validGPUReqs))],
		State:         JobStatusPending,
		Runtime:       0,
		MaxRuntime:    5 + rand.IntN(56),
	}

	c.Jobs = append(c.Jobs, newJob)
	slog.Info("job_spawned", "job_id", newJob.ID, "requested_gpus", newJob.RequestedGPUs)
}

func (c *Cluster) simulate(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	slog.Info("simulation_started")

	for {
		select {
		case <-ctx.Done():
			slog.Info("simulation_exited_cleanly")
			return
		case <-ticker.C:
			c.spawnRandomJobs()
			c.Tick()
		}
	}
}

func main() {
	file, err := os.OpenFile("cluster.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open a log file: %v", err)
	}

	defer file.Close()

	logger := slog.New(slog.NewJSONHandler(file, nil))
	slog.SetDefault(logger)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var cluster Cluster
	for i := range 10 {
		node := Node{
			ID:       "node-" + uuid.NewString()[:8],
			TotalCPU: 4,
			TotalRAM: 16,
			Status:   NodeStatusHealthy,
		}
		for j := 0; j < (1+rand.IntN(2))*4; j++ {
			node.GPUs = append(node.GPUs, GPU{
				ID:          "node-" + strconv.Itoa(i) + "-gpu-" + strconv.Itoa(j),
				ActiveJobID: "",
				Temperature: 20,
				MemoryUsed:  0,
				Utilization: 100,
				IsAllocated: false,
			})
		}
		cluster.Nodes = append(cluster.Nodes, node)
	}
	slog.Info("cluster_initialized", "node_count", len(cluster.Nodes))
	cluster.simulate(ctx, 500*time.Millisecond)
}
