package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"ai-security-layer/internal/auth"
)

func main() {
	var (
		userID     = flag.String("user", "", "User ID")
		roles      = flag.String("roles", "", "Comma-separated list of roles")
		attrs      = flag.String("attrs", "", "Comma-separated key=value attributes")
		secret     = flag.String("secret", "your-jwt-secret-key-here", "JWT secret")
		expiry     = flag.Duration("expiry", 24*time.Hour, "Token expiry duration")
	)
	flag.Parse()

	if *userID == "" {
		fmt.Fprintf(os.Stderr, "Error: -user is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Parse roles
	var rolesList []string
	if *roles != "" {
		rolesList = strings.Split(*roles, ",")
		for i, role := range rolesList {
			rolesList[i] = strings.TrimSpace(role)
		}
	}

	// Parse attributes
	attributes := make(map[string]string)
	if *attrs != "" {
		pairs := strings.Split(*attrs, ",")
		for _, pair := range pairs {
			kv := strings.SplitN(strings.TrimSpace(pair), "=", 2)
			if len(kv) == 2 {
				attributes[kv[0]] = kv[1]
			}
		}
	}

	// Generate JWT
	token, err := auth.CreateJWT(*userID, rolesList, attributes, *secret, *expiry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating JWT: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("JWT Token for user '%s':\n%s\n", *userID, token)
	fmt.Printf("\nTo use with curl:\n")
	fmt.Printf("curl -H \"Authorization: Bearer %s\" ...\n", token)
}