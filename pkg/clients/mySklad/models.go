package mySklad

type MSProductResponse struct {
	Context struct {
		Employee struct {
			Meta struct {
				Href         string `json:"href"`
				MetadataHref string `json:"metadataHref"`
				Type         string `json:"type"`
				MediaType    string `json:"mediaType"`
			} `json:"meta"`
		} `json:"employee"`
	} `json:"context"`
	Meta struct {
		Href         string `json:"href"`
		MetadataHref string `json:"metadataHref"`
		Type         string `json:"type"`
		MediaType    string `json:"mediaType"`
		Size         int    `json:"size"`
		Limit        int    `json:"limit"`
		Offset       int    `json:"offset"`
	} `json:"meta"`
	Rows []MSProduct `json:"rows"`
}

type MSProduct struct {
	Meta struct {
		Href         string `json:"href"`
		MetadataHref string `json:"metadataHref"`
		Type         string `json:"type"`
		MediaType    string `json:"mediaType"`
	} `json:"meta"`
	ID           string  `json:"id"`
	AccountID    string  `json:"accountId"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Code         string  `json:"code"`
	ExternalCode string  `json:"externalCode"`
	Archived     bool    `json:"archived"`
	PathName     string  `json:"pathName"`
	Article      string  `json:"article"`
	Weight       float64 `json:"weight"`
	Volume       float64 `json:"volume"`

	Uom struct {
		Meta struct {
			Href         string `json:"href"`
			MetadataHref string `json:"metadataHref"`
			Type         string `json:"type"`
			MediaType    string `json:"mediaType"`
		} `json:"meta"`
	} `json:"uom"`

	SalePrices []struct {
		Value    float64 `json:"value"`
		Currency struct {
			Meta struct {
				Href         string `json:"href"`
				MetadataHref string `json:"metadataHref"`
				Type         string `json:"type"`
				MediaType    string `json:"mediaType"`
			} `json:"meta"`
		} `json:"currency"`
		PriceType struct {
			Meta struct {
				Href      string `json:"href"`
				Type      string `json:"type"`
				MediaType string `json:"mediaType"`
			} `json:"meta"`
			ID           string `json:"id"`
			Name         string `json:"name"`
			ExternalCode string `json:"externalCode"`
		} `json:"priceType"`
	} `json:"salePrices"`

	Images struct {
		Meta struct {
			Href      string `json:"href"`
			Type      string `json:"type"`
			MediaType string `json:"mediaType"`
			Size      int    `json:"size"`
			Limit     int    `json:"limit"`
			Offset    int    `json:"offset"`
		} `json:"meta"`
		Rows []struct {
			Meta struct {
				Href      string `json:"href"`
				Type      string `json:"type"`
				MediaType string `json:"mediaType"`
			} `json:"meta"`
			Title    string `json:"title"`
			Filename string `json:"filename"`
			Size     int    `json:"size"`
			Updated  string `json:"updated"`
		} `json:"rows"`
	} `json:"images"`

	Packs []struct {
		ID  string `json:"id"`
		Uom struct {
			Meta struct {
				Href         string `json:"href"`
				MetadataHref string `json:"metadataHref"`
				Type         string `json:"type"`
				MediaType    string `json:"mediaType"`
			} `json:"meta"`
		} `json:"uom"`
		Quantity float64 `json:"quantity"`
	} `json:"packs"`
}

type AssortmentResponse struct {
	Meta    Meta         `json:"meta"`
	Context Context      `json:"context"`
	Rows    []Assortment `json:"rows"`
	Limit   int          `json:"limit"`
	Offset  int          `json:"offset"`
	Size    int          `json:"size"`
}

type Meta struct {
	Href      string `json:"href"`
	Type      string `json:"type"`
	MediaType string `json:"mediaType"`
	Size      int    `json:"size,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
}

type Context struct {
	Employee Meta `json:"employee"`
}

type Assortment struct {
	Meta         Meta   `json:"meta"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	Article      string `json:"article"`
	ExternalCode string `json:"externalCode"`

	Type string `json:"type,omitempty"`

	Quantity  float64 `json:"quantity"`
	Reserved  float64 `json:"reserved"`
	InTransit float64 `json:"inTransit"`
	Stock     float64 `json:"stock"`
	Weight    float64 `json:"weight"`
	Volume    float64 `json:"volume"`

	SalePrices []SalePrice `json:"salePrices"`
	BuyPrice   *Price      `json:"buyPrice,omitempty"`

	Uom           *Uom         `json:"uom,omitempty"`
	ProductFolder *MetaWrapper `json:"productFolder,omitempty"`
	Archived      bool         `json:"archived"`
	Created       string       `json:"created"`
	Updated       string       `json:"updated"`
	Images        struct {
		Meta Meta `json:"meta"`
	} `json:"images,omitempty"`

	Description string `json:"description,omitempty"`

	Attributes []Attribute `json:"attributes,omitempty"`
}

type SalePrice struct {
	Value     float64      `json:"value"`
	Currency  *MetaWrapper `json:"currency,omitempty"`
	PriceType PriceType    `json:"priceType"`
}

type Price struct {
	Value float64 `json:"value"`
}

type PriceType struct {
	Name string `json:"name"`
}

type Uom struct {
	Meta Meta   `json:"meta"`
	Name string `json:"name"`
}

type MetaWrapper struct {
	Meta Meta `json:"meta"`
}

type Attribute struct {
	Meta  Meta        `json:"meta"`
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
}

type MSImagesResponse struct {
	Context struct {
		Employee struct {
			Meta struct {
				Href         string `json:"href"`
				MetadataHref string `json:"metadataHref"`
				Type         string `json:"type"`
				MediaType    string `json:"mediaType"`
			} `json:"meta"`
		} `json:"employee"`
	} `json:"context"`
	Meta struct {
		Href      string `json:"href"`
		Type      string `json:"type"`
		MediaType string `json:"mediaType"`
		Size      int    `json:"size"`
		Limit     int    `json:"limit"`
		Offset    int    `json:"offset"`
	} `json:"meta"`
	Rows []MSImage `json:"rows"`
}

type MSImage struct {
	Meta struct {
		Href         string `json:"href"`
		Type         string `json:"type"`
		MediaType    string `json:"mediaType"`
		DownloadHref string `json:"downloadHref"`
	} `json:"meta"`
	Title     string `json:"title"`
	Filename  string `json:"filename"`
	Size      int    `json:"size"`
	Updated   string `json:"updated"`
	Miniature struct {
		Href         string `json:"href"`
		Type         string `json:"type"`
		MediaType    string `json:"mediaType"`
		DownloadHref string `json:"downloadHref"`
	} `json:"miniature"`
	Tiny struct {
		Href      string `json:"href"`
		Type      string `json:"type"`
		MediaType string `json:"mediaType"`
	} `json:"tiny"`
}
