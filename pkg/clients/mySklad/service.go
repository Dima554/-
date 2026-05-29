package mySklad

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
)

type Service struct {
	client *clients.Client
}

func NewService() *Service {
	client := clients.NewBaseClient("my_sklad")
	return &Service{client: client}
}

func (s *Service) WitHeaders() *Service {
	s.client.WithAdditionalHeaders(http.Header{
		"X-Lognex-Remap-Beta-Feature": []string{"assortmentWithoutStock"},
		"Accept-Encoding":             []string{"gzip"},
	})
	return s
}

func (s *Service) GetAllProducts(
	ctx context.Context,
	query string,
	limit int64,
	offset int64,
	hasSub bool,
) ([]orderModels.Product, error) {

	var resp AssortmentResponse

	params := url.Values{}

	if query != "" {
		params.Add("filter", "name~"+query)
	}

	if limit > 0 {
		params.Add("limit", strconv.FormatInt(limit, 10))
	}

	if offset > 0 {
		params.Add("offset", strconv.FormatInt(offset, 10))
	}

	params.Add("filter", "archived=false")

	path := "/remap/1.2/entity/assortment?" + params.Encode()

	err := s.client.
		WithContext(ctx).
		DoRequest(path, http.MethodGet, nil, &resp)
	if err != nil {
		return nil, err
	}

	products := make([]orderModels.Product, len(resp.Rows))

	wg := sync.WaitGroup{}

	// максимум 10 параллельных запросов
	sem := make(chan struct{}, 5)

	errCh := make(chan error, len(resp.Rows))

	for i, item := range resp.Rows {

		wg.Add(1)

		go func(i int, item Assortment) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			var cost float64
			if len(item.SalePrices) > 0 {
				for _, salePrice := range item.SalePrices {
					if salePrice.PriceType.Name == "Цена Бот" && hasSub {
						cost = salePrice.Value
					} else if salePrice.PriceType.Name == "Магазин Розница / М7" && !hasSub {
						cost = salePrice.Value
					}
				}
			}

			var uom string
			if item.Uom != nil {
				uom = item.Uom.Name
			}

			images, err := s.GetImages(ctx, item.ID)
			if err != nil {
				return
			}

			products[i] = orderModels.Product{
				ID:          item.ID,
				Article:     item.Article,
				Volume:      item.Volume,
				Weight:      item.Weight,
				Name:        item.Name,
				Images:      images,
				Cost:        cost,
				Uom:         uom,
				Code:        item.Code,
				Description: item.Description,
				Quantity:    item.Quantity,
			}

		}(i, item)
	}

	wg.Wait()
	close(errCh)

	return products, nil
}

func (s *Service) GetImages(ctx context.Context, id string) ([]string, error) {
	var imagesResponse MSImagesResponse

	err := s.client.
		WithContext(ctx).
		DoRequest(fmt.Sprintf("/remap/1.2/entity/product/%s/images", id), http.MethodGet, nil, &imagesResponse)

	if err != nil {
		return nil, err
	}

	images := make([]string, 0, len(imagesResponse.Rows))
	for _, image := range imagesResponse.Rows {
		if image.Miniature.DownloadHref != "" {
			images = append(images, image.Miniature.DownloadHref)
		}
	}

	return images, nil

}

func (s *Service) RetrieveProduct(
	ctx context.Context,
	productId string,
	hasSub bool,
) (*orderModels.Product, error) {

	var resp Assortment

	err := s.client.
		WithContext(ctx).
		DoRequest(
			fmt.Sprintf("/remap/1.2/entity/product/%s", productId),
			http.MethodGet,
			nil,
			&resp,
		)

	if err != nil {
		return nil, err
	}

	var cost float64
	if len(resp.SalePrices) > 0 {
		for _, salePrice := range resp.SalePrices {
			if salePrice.PriceType.Name == "Цена Бот" && hasSub {
				cost = salePrice.Value
			} else if !hasSub && salePrice.PriceType.Name == "Магазин Розница / М7" {
				cost = salePrice.Value
			}
		}
	}

	var uom string
	if resp.Uom != nil {
		uom = resp.Uom.Name
	}

	images, err := s.GetImages(ctx, resp.ID)
	if err != nil {
		return nil, err
	}

	product := &orderModels.Product{
		ID:          resp.ID,
		Article:     resp.Article,
		Volume:      resp.Volume,
		Weight:      resp.Weight,
		Name:        resp.Name,
		Images:      images,
		Cost:        cost,
		Uom:         uom,
		Code:        resp.Code,
		Description: resp.Description,
		Quantity:    resp.Quantity,
	}

	return product, nil
}
