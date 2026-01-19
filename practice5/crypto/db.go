package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type DBClient struct {
	host  string
	port  int
	mutex sync.Mutex
}

func NewDBClient(host string, port int) *DBClient {
	return &DBClient{
		host: host,
		port: port,
	}
}

func (db *DBClient) sendCommand(command string) (string, error) {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	address := net.JoinHostPort(db.host, fmt.Sprintf("%d", db.port))
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_, err = conn.Write([]byte(command))
	if err != nil {
		return "", err
	}

	var response []byte
	buf := make([]byte, 4096)
	for {
		conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		n, err := conn.Read(buf)
		if n > 0 {
			response = append(response, buf[:n]...)
			respStr := string(response)
			if strings.Contains(respStr, "Найдено строк:") ||
				strings.Contains(respStr, "Удалено") ||
				strings.Contains(respStr, "Вставлена") ||
				strings.Contains(respStr, "выполнена") ||
				strings.Contains(respStr, "Ошибка") ||
				strings.Contains(respStr, "не существует") ||
				strings.Contains(respStr, "заблокирована") {
				break
			}
		}
		if err != nil {
			break
		}
	}

	return strings.TrimSpace(string(response)), nil
}

func (db *DBClient) Insert(table string, values string) (string, error) {
	command := fmt.Sprintf("INSERT INTO %s VALUES (%s)", table, values)
	return db.sendCommand(command)
}

func (db *DBClient) Delete(table string, condition string) (string, error) {
	command := fmt.Sprintf("DELETE FROM %s WHERE %s", table, strings.TrimSpace(condition))
	return db.sendCommand(command)
}

func (db *DBClient) Select(columns string, table string, condition string) ([]map[string]string, error) {
	command := fmt.Sprintf("SELECT %s FROM %s", columns, table)
	if condition != "" {
		command += " WHERE " + condition
	}

	response, err := db.sendCommand(command)
	if err != nil {
		return nil, err
	}

	if strings.Contains(response, "Error") {
		return nil, fmt.Errorf("select failed: %s", response)
	}

	return db.parseResponse(response), nil
}

func (db *DBClient) parseResponse(response string) []map[string]string {
	var results []map[string]string

	lines := strings.Split(response, "\n")

	headerIndex := -1
	separatorIndex := -1

	for i, line := range lines {
		if strings.Contains(line, "----------------------------------------") {
			separatorIndex = i
			if i > 0 {
				for j := i - 1; j >= 0; j-- {
					if strings.Contains(lines[j], " | ") || strings.Contains(lines[j], "_pk") {
						headerIndex = j
						break
					}
				}
			}
			break
		}
	}

	if headerIndex < 0 || separatorIndex < 0 {
		return results
	}

	headerLine := strings.TrimSpace(lines[headerIndex])
	headers := strings.Split(headerLine, " | ")
	for i := range headers {
		headers[i] = strings.TrimSpace(headers[i])
	}

	for i := separatorIndex + 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if line == "" {
			continue
		}

		if strings.Contains(line, "Найдено строк:") {
			break
		}

		line = strings.TrimSuffix(line, " |")
		line = strings.TrimSuffix(line, " | ")

		values := strings.Split(line, " | ")

		for len(values) < len(headers) {
			values = append(values, "")
		}

		if len(values) > len(headers) {
			values = values[:len(headers)]
		}

		row := make(map[string]string)
		for j, header := range headers {
			val := strings.TrimSpace(values[j])
			val = strings.Trim(val, "'")
			row[header] = val
		}
		results = append(results, row)
	}

	return results
}
