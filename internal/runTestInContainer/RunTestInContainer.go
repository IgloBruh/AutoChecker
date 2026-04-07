package runTestInContainer

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

func RunTestInContainer(ctx context.Context, cli *client.Client, code string, input string) (bytes.Buffer, bytes.Buffer, time.Duration, error) {
	var outBuf, errBuf bytes.Buffer

	// Конфигурация контейнера
	config := &container.Config{
		Image:           "python:3.10-slim",
		Cmd:             []string{"python3", "-u", "-c", code},
		OpenStdin:       true,
		StdinOnce:       true,
		AttachStdin:     true,
		AttachStdout:    true,
		AttachStderr:    true,
		NetworkDisabled: true,
	}

	hostConfig := &container.HostConfig{
		Resources: container.Resources{
			Memory: 128 * 1024 * 1024, // 128MB
		},
	}

	// Создание контейнера
	resp, err := cli.ContainerCreate(ctx, config, hostConfig, nil, nil, "")
	if err != nil {
		return outBuf, errBuf, time.Duration(0), err
	}
	// Удаление контейнера после завершения (используем Background, чтобы сработало даже при таймауте ctx)
	defer func(cli *client.Client, ctx context.Context, containerID string, options types.ContainerRemoveOptions) {
		err = cli.ContainerRemove(ctx, containerID, options)
		if err != nil {

		}
	}(cli, context.Background(), resp.ID, types.ContainerRemoveOptions{Force: true})

	// Подключаемся к потокам (Attach) до старта контейнера
	waiter, err := cli.ContainerAttach(ctx, resp.ID, types.ContainerAttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
		Stderr: true,
	})
	if err != nil {
		return outBuf, errBuf, time.Duration(0), err
	}
	defer waiter.Close()

	// Запуск контейнера
	if err = cli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return outBuf, errBuf, time.Duration(0), err
	}
	start := time.Now()
	// Записываем входные данные и ОБЯЗАТЕЛЬНО закрываем поток записи (EOF)
	if input != "" {
		_, err = fmt.Fprint(waiter.Conn, input)
		if err != nil {
			return bytes.Buffer{}, bytes.Buffer{}, time.Since(start), err
		}
	}
	err = waiter.CloseWrite()
	if err != nil {
		return bytes.Buffer{}, bytes.Buffer{}, time.Since(start), err
	}

	// Канал для отслеживания завершения копирования логов
	copyDone := make(chan error, 1)
	go func() {
		_, err = stdcopy.StdCopy(&outBuf, &errBuf, waiter.Reader)
		copyDone <- err
	}()

	// Ожидание завершения процесса
	statusCh, errCh := cli.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)
	var exitCode int64
	select {
	case err := <-errCh:
		if err != nil {
			return outBuf, errBuf, time.Since(start), err
		}
	case status := <-statusCh:
		exitCode = status.StatusCode
	case <-ctx.Done():
		return outBuf, errBuf, time.Since(start), ctx.Err()
	}

	// Ждем окончания копирования вывода
	<-copyDone

	// Проверяем код выхода контейнера
	if exitCode != 0 {
		errMsg := errBuf.String()
		if errMsg == "" {
			errMsg = fmt.Sprintf("container exited with code %d", exitCode)
		}
		return outBuf, errBuf, time.Since(start), fmt.Errorf("%s", errMsg)
	}

	return outBuf, errBuf, time.Since(start), nil
}
