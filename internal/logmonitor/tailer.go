package logmonitor

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

type Tailer struct {
	path         string
	pollInterval time.Duration
	logger       *log.Logger
}

func NewTailer(path string, pollInterval time.Duration, logger *log.Logger) *Tailer {
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	return &Tailer{path: path, pollInterval: pollInterval, logger: logger}
}

func (tailer *Tailer) Follow(ctx context.Context, handleLine func(string)) error {
	if handleLine == nil {
		return errors.New("handleLine cannot be nil")
	}

	file, info, offset, err := tailer.openAtEnd(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := file.Close(); err != nil {
			tailer.logf("close log file: %v", err)
		}
	}()

	reader := bufio.NewReader(file)

	for {
		line, readErr := reader.ReadString('\n')
		if line != "" {
			offset += int64(len(line))
			handleLine(strings.TrimRight(line, "\r\n"))
		}
		if readErr == nil {
			continue
		}
		if !errors.Is(readErr, io.EOF) {
			tailer.logf("read log file: %v", readErr)
		}

		rotated, checkErr := tailer.rotatedOrTruncated(info, offset)
		if checkErr != nil {
			tailer.logf("check log rotation: %v", checkErr)
		}
		if rotated {
			if err := file.Close(); err != nil {
				tailer.logf("close rotated log file: %v", err)
			}
			file, info, offset, err = tailer.openAtStart(ctx)
			if err != nil {
				return err
			}
			reader = bufio.NewReader(file)
			continue
		}

		if err := tailer.sleep(ctx); err != nil {
			return err
		}
	}
}

func (tailer *Tailer) openAtEnd(ctx context.Context) (*os.File, os.FileInfo, int64, error) {
	file, info, err := tailer.waitForFile(ctx)
	if err != nil {
		return nil, nil, 0, err
	}

	offset, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		file.Close()
		return nil, nil, 0, err
	}
	return file, info, offset, nil
}

func (tailer *Tailer) openAtStart(ctx context.Context) (*os.File, os.FileInfo, int64, error) {
	file, info, err := tailer.waitForFile(ctx)
	if err != nil {
		return nil, nil, 0, err
	}
	return file, info, 0, nil
}

func (tailer *Tailer) waitForFile(ctx context.Context) (*os.File, os.FileInfo, error) {
	for {
		file, err := os.Open(tailer.path)
		if err == nil {
			info, statErr := file.Stat()
			if statErr != nil {
				file.Close()
				return nil, nil, statErr
			}
			return file, info, nil
		}
		if !os.IsNotExist(err) {
			return nil, nil, err
		}

		tailer.logf("waiting for log file %s", tailer.path)
		if err := tailer.sleep(ctx); err != nil {
			return nil, nil, err
		}
	}
}

func (tailer *Tailer) rotatedOrTruncated(current os.FileInfo, offset int64) (bool, error) {
	latest, err := os.Stat(tailer.path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if !os.SameFile(current, latest) {
		return true, nil
	}
	return latest.Size() < offset, nil
}

func (tailer *Tailer) logf(format string, args ...any) {
	if tailer.logger != nil {
		tailer.logger.Printf(format, args...)
	}
}

func (tailer *Tailer) sleep(ctx context.Context) error {
	timer := time.NewTimer(tailer.pollInterval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
