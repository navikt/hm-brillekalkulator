package main

import (
	"net/http"
	"os"

	"github.com/navikt/hotbff"
	"github.com/navikt/hotbff/decorator"
	"github.com/navikt/hotbff/proxy"
)

func main() {
	opts := &hotbff.Options{
		BasePath: "/hjelpemidler/brillekalkulator/",
		RootDir:  "dist",
		DecoratorOpts: &decorator.Options{
			Context:  "privatperson",
			Chatbot:  new(bool),
			Language: "nb",
			AvailableLanguages: []decorator.AvailableLanguage{
				{
					Locale:      "nb",
					HandleInApp: true,
				},
				{
					Locale:      "nn",
					HandleInApp: true,
				},
			},
		},
		Proxy: proxy.Map{
			"/api/kalkulator/": &proxy.Options{
				Target:      os.Getenv("BRILLE_API_BASE_URL"),
				StripPrefix: false,
			},
		},
		IDP:     nil,
		EnvKeys: []string{},
	}
	mux := http.NewServeMux()
	hotbff.Start(mux, opts)
}
