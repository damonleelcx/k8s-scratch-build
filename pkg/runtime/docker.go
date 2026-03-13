package runtime

import (
	"context"
	"os/exec"
	"strings"

	"k8s-scratch/pkg/api"
)

// DockerRuntime 通过 Docker CLI 运行容器（无需 Docker SDK，避免依赖冲突）
type DockerRuntime struct{}

func NewDockerRuntime() (*DockerRuntime, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return nil, err
	}
	return &DockerRuntime{}, nil
}

func (r *DockerRuntime) Run(ctx context.Context, pod *api.Pod) (containerID string, err error) {
	// docker run -d --name <name> <image>
	cmd := exec.CommandContext(ctx, "docker", "run", "-d", "--name", pod.Name, pod.Image)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", wrapErr(err, string(out))
	}
	// 输出即 container ID（短格式）
	cid := strings.TrimSpace(string(out))
	return cid, nil
}

func (r *DockerRuntime) Stop(ctx context.Context, containerID string) error {
	cmd := exec.CommandContext(ctx, "docker", "stop", containerID)
	return cmd.Run()
}

func (r *DockerRuntime) Remove(ctx context.Context, containerID string) error {
	cmd := exec.CommandContext(ctx, "docker", "rm", "-f", containerID)
	return cmd.Run()
}

func (r *DockerRuntime) Close() error { return nil }

func wrapErr(err error, out string) error {
	if out != "" {
		return &runtimeErr{err: err, out: out}
	}
	return err
}

type runtimeErr struct {
	err error
	out string
}

func (e *runtimeErr) Error() string { return e.err.Error() + ": " + e.out }
func (e *runtimeErr) Unwrap() error { return e.err }
