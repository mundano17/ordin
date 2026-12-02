package recovery

import (
	"bufio"
	"encoding/json"
	"fmt"
	"ordin/internal/domain"
	"ordin/internal/file_operations"
	"ordin/internal/logger"
	"os"
	"path/filepath"
)

// If Operation has Begin but no commit -> recover pipeline
// worker pool system for recovery

func identifyLatestSession() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	var newestFile string
	var newestTime int64 = 0

	dirString := filepath.Join(base, "ordin", "session")
	files, err := os.ReadDir(dirString)

	for _, f := range files {
		fi, err := os.Stat(filepath.Join(dirString, f.Name()))
		if err != nil {
			return "", err
		}

		currTime := fi.ModTime().Unix()
		if currTime > newestTime {
			newestTime = currTime
			newestFile = filepath.Join(dirString, f.Name())
		}
	}

	return newestFile, nil
}

type BaseLog struct {
	LogType logger.LogType
}

type recoveryLogs struct {
	isCommitted bool
	log         logger.OperationLog
}

func getLogMap() (map[uint64]recoveryLogs, error) {
	latestSession, err := identifyLatestSession()
	if err != nil {
		return nil, err
	}

	logFilePath := filepath.Join(latestSession, "log", "log.ndjson")
	f, err := os.Open(logFilePath)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	logMap := map[uint64]recoveryLogs{}

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Bytes()

		var baseLog BaseLog
		err := json.Unmarshal(line, &baseLog)
		if err != nil {
			return nil, err
		}

		switch baseLog.LogType {

		case logger.OperationBegin:
			var opLog logger.OperationLog
			err := json.Unmarshal(line, &opLog)
			if err != nil {
				return nil, err
			}

			_, ok := logMap[(opLog.OperationID)]
			if !ok {
				logMap[(opLog.OperationID)] = recoveryLogs{false, opLog}
			}

		case logger.OperationCommitted:
			var opCom logger.OperationCommit
			err := json.Unmarshal(line, &opCom)
			if err != nil {
				return nil, err
			}

			l := logMap[(opCom.OperationID)]
			l.isCommitted = true
			logMap[(opCom.OperationID)] = l

		}
	}

	if scanner.Err() != nil {
		return nil, err
	}

	return logMap, nil
}

func returnFailedLogs(logs map[uint64]recoveryLogs) map[uint64]recoveryLogs {
	for opID, l := range logs {
		if l.isCommitted {
			delete(logs, opID)
		}
	}

	return logs
}

func Recover() (*domain.RunRes, error) {
	y, err := getLogMap()
	if err != nil {
		return nil, err
	}

	if len(y) == 0 {
		fmt.Println(`Recovery Not Required`)
		return nil, nil
	}

	logs := returnFailedLogs(y)
	res := new(domain.RunRes)

	for _, l := range logs {
		srcPath := l.log.SrcPath
		destPath := l.log.DestPath

		if l.log.Action == logger.Copy {
			err = file_operations.CopyFileToDestinationPath(srcPath, destPath)
			if err != nil {
				res.IncrementError()
				continue
			}
		}

		if l.log.Action == logger.Trash {
			err = file_operations.CopyFileToDestinationPath(srcPath, destPath)
			if err != nil {
				res.IncrementError()
				continue
			}

			err := os.Remove(srcPath)
			if err != nil {
				res.IncrementError()
				continue
			}
		}

		res.IncrementSuccessful()
	}
	return res, nil
}
