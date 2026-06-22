package main

import (
	"net/http"

	"cleap_money_vk/internal/config"
	"cleap_money_vk/internal/constants"
	"cleap_money_vk/internal/handler"
	"cleap_money_vk/internal/logger"
	"cleap_money_vk/internal/repository/vk"
	"cleap_money_vk/internal/usecase"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Parser social media videos
// @version         1.0
// @description     This is a sample server for parsing social media videos.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@your-domain.com

// @host     hammerhead-app-xw9wl.ondigitalocean.app
// @BasePath  /

func main() {
	cfg := config.MustLoad()
	l := logger.NewLogger()

	l.Info("Starting server")

	vkRepo := vk.NewRepository(l, cfg.VK.Token)

	parsingUrlsUsecase := parsing_urls.NewUsecase(
		l,
		vkRepo,
	)

	clipMoneyParsingUrlHandler := handlers.NewClipMoneyParsingUrl(l, parsingUrlsUsecase)

	mux := http.NewServeMux()
	mux.HandleFunc(constants.ClipMoneyParsingUrl, clipMoneyParsingUrlHandler.ClipMoneyParsingUrl)
	mux.HandleFunc("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		l.Error("Server failed to start:", err)
	}
}
