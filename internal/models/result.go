package models

import (
	"log"
	"time"

	"cleap_money_vk/internal/constants"
)

const defaultReelCount = 12

type ResultRowUrl struct {
	URL            string // Cсылка на видео
	Description    string // Описание
	Views          int64  // Охват факт
	Likes          int64  // Лайки
	Comments       int64  // Комментарии
	Shares         int64  // Репосты
	ER             string // ER (likes+shares+comments)/views*100
	Virality       string // Виральность (shared/views)*100
	ParsingDate    string // Дата обновления
	PublishDate    string // Дата публикации
	OwnerUrl       string // Ссылка на канал
	ErID           string // айди рекламы, только для вк
	INN            string // инн, только для вк
	AdvertiserName string // имя рекламодателя, только для вк
}

type UrlInfo struct {
	URL      string
	Count    int
	RowIndex int
}

func DefaultUrlInfo(url string) *UrlInfo {
	return &UrlInfo{
		URL:   url,
		Count: defaultReelCount,
	}
}

func EmptyResultRow(url string) *ResultRowUrl {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		log.Printf("Warning: could not load Moscow timezone, using local: %v", err)
		moscow = time.Local
	}
	parsingDate := time.Now().In(moscow).Format(constants.ParsingDateFormat)

	return &ResultRowUrl{
		URL:         url,
		Description: "",
		Views:       0,
		Likes:       0,
		Comments:    0,
		Shares:      0,
		ER:          "0",
		Virality:    "0",
		ParsingDate: parsingDate,
		PublishDate: "unknown",
	}
}
