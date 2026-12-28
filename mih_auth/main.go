package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/supertokens/supertokens-golang/recipe/emailpassword"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"github.com/supertokens/supertokens-golang/supertokens"
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func initSuperTokens() {
	connectionURI := getEnv("SUPERTOKENS_CONNECTION_URI", "http://localhost:3567")
	apiKey := getEnv("SUPERTOKENS_API_KEY", "")
	apiDomain := getEnv("API_DOMAIN", "http://localhost:8080")
	websiteDomain := getEnv("WEBSITE_DOMAIN", "http://localhost:3000")

	config := supertokens.TypeInput{
		// Note: Use ConnectionInfo instead of ServerConfig for v0.26.1+
		Supertokens: &supertokens.ConnectionInfo{
			ConnectionURI: connectionURI,
		},
		AppInfo: supertokens.AppInfo{
			AppName:       "MIH Auth",
			APIDomain:     apiDomain,     // Capitalized as APIDomain
			WebsiteDomain: websiteDomain,
		},
		RecipeList: []supertokens.Recipe{
			emailpassword.Init(nil),
			session.Init(nil),
		},
	}

	// Note: Use APIKey instead of ApiKey
	if apiKey != "" {
		config.Supertokens.APIKey = apiKey
	}

	err := supertokens.Init(config)
	if err != nil {
		panic(err.Error())
	}
}

func main() {
	initSuperTokens()

	port := getEnv("PORT", "8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Let's get Authy with MIH!!!")
	})

	handler := supertokens.Middleware(mux)

	fmt.Printf("Auth server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}
