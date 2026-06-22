package parsing_urls

import (
	"fmt"
	"log/slog"
	"strings"

	"cleap_money_vk/internal/models"
)

type Usecase struct {
	logger         *slog.Logger
	vkInfoProvider VKInfoProvider
}

func NewUsecase(
	logger *slog.Logger,
	vkInfoProvider VKInfoProvider,
) *Usecase {
	return &Usecase{
		logger:         logger,
		vkInfoProvider: vkInfoProvider,
	}
}

type (
	VKInfoProvider interface {
		ClipInfo(ownerID, clipID int) (*models.VKClipInfo, error)
		PostInfo(postID string) (*models.VKClipInfo, error)
	}
)

func (u *Usecase) ClipMoneyParseUrl(
	url string,
) (*models.ResultRowUrl, error) {
	u.logger.Info("ClipMoneyParseUrl started")
	defer u.logger.Info("ClipMoneyParseUrl finished")

	result, err := u.processUrl(url)
	if err != nil {
		u.logger.Error("Error processing url",
			slog.String("url", url),
			slog.String("err", err.Error()),
		)
	}

	return result, err
}

func (u *Usecase) processUrl(
	url string,
) (*models.ResultRowUrl, error) {
	if models.ParsingTypeByUrl(url) == models.VKGroupParsingType {
		resultRow := u.parseVK(url)
		return resultRow, nil
	}

	return nil, fmt.Errorf("unsupported URL type: %s", models.ParsingTypeByUrl(url))
}

func (u *Usecase) parseVK(url string) *models.ResultRowUrl {
	if strings.Contains(url, "wall") {
		return u.parseVkWall(url)
	}

	if strings.Contains(url, "clip") {
		return u.parseVkClip(url)
	}

	return nil
}

func (u *Usecase) parseVkClip(url string) *models.ResultRowUrl {
	ownerID, clipID, err := models.ParseVkClipURL(url)
	if err != nil {
		u.logger.Error("Error parsing vk clip url",
			slog.String("url", url),
			slog.String("err", err.Error()),
		)

		return models.EmptyResultRow(url)
	}

	result, err := u.vkInfoProvider.ClipInfo(ownerID, clipID)
	if err != nil {
		u.logger.Error("Error getting clip info",
			slog.String("url", url),
			slog.String("err", err.Error()),
		)

		return models.EmptyResultRow(url)
	}

	if result.PostID != 0 && result.ErID == "" {
		postResult, err := u.vkInfoProvider.PostInfo(fmt.Sprintf("%d_%d", ownerID, result.PostID))
		if err != nil {
			u.logger.Error("Error getting post info",
				slog.String("url", url),
				slog.Int("post_id", result.PostID),
				slog.String("err", err.Error()),
			)
		}

		result.ErID = postResult.ErID
	}

	return models.ProcessVKClipInfoToResultRow(url, result)
}

func (u *Usecase) parseVkWall(url string) *models.ResultRowUrl {
	postID, err := models.ExtractVKPostID(url)
	if err != nil {
		u.logger.Error("Error extracting post ID",
			slog.String("url", url),
			slog.String("err", err.Error()),
		)

		return models.EmptyResultRow(url)
	}

	result, err := u.vkInfoProvider.PostInfo(postID)
	if err != nil {
		u.logger.Error("Error getting post info",
			slog.String("url", url),
			slog.String("err", err.Error()),
		)

		return models.EmptyResultRow(url)
	}

	return models.ProcessVKClipInfoToResultRow(url, result)
}
