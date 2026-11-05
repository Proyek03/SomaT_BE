package config

import (
	"bufio"
	"os"
	"strings"
)

var (
	Port         = "3000"
	DBConnection = ""
	JWTSecret    = "somat_super_secret_jwt_key_2026"
	MLServiceURL = "http://127.0.0.1:8001/predict"
)

func loadEnv(files ...string) {
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			continue
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(s.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
				if os.Getenv(key) == "" {
					os.Setenv(key, val)
				}
			}
		}
		break
	}
}

func init() {
	loadEnv(".env")

	if envPort := os.Getenv("PORT"); envPort != "" {
		Port = envPort
	}
	if envDB := os.Getenv("DB_CONNECTION"); envDB != "" {
		DBConnection = envDB
	}
	if envJWT := os.Getenv("JWT_SECRET"); envJWT != "" {
		JWTSecret = envJWT
	}
	if envML := os.Getenv("ML_SERVICE_URL"); envML != "" {
		MLServiceURL = envML
	}
}
