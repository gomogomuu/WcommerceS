package product

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"wcommerce/common"
)

const maxFormMemory = 8 << 20

type writeInput struct {
	Name        string
	Description string
	Category    string
	Price       int64
	Stock       int
	ImageURL    string
}

func parseWriteForm(
	w http.ResponseWriter,
	r *http.Request,
	currentImageURL string,
) (writeInput, string, string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormMemory+common.MaxImageBytes)

	if err := r.ParseMultipartForm(maxFormMemory); err != nil {
		return writeInput{}, "", "request must be multipart/form-data"
	}

	input := writeInput{
		Name:        common.CleanText(r.FormValue("name")),
		Description: common.CleanText(r.FormValue("description")),
		Category:    common.CleanText(r.FormValue("category")),
		ImageURL:    currentImageURL,
	}

	price, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("price")), 10, 64)
	if err != nil {
		return writeInput{}, "", "price must be a whole number"
	}

	input.Price = price

	stock, err := strconv.Atoi(strings.TrimSpace(r.FormValue("stock")))
	if err != nil {
		return writeInput{}, "", "stock must be a whole number"
	}

	input.Stock = stock

	if message := validateWriteInput(input); message != "" {
		return writeInput{}, "", message
	}

	file, header, err := r.FormFile("image")
	if err != nil {

		return input, input.ImageURL, ""
	}
	defer file.Close()

	savedURL, err := common.SaveImage(r.Context(), file, header)
	if err != nil {
		if errors.Is(err, common.ErrUnsupportedImageType) {
			return writeInput{}, "", err.Error()
		}

		return writeInput{}, "", "failed to store the uploaded image"
	}

	return input, savedURL, ""
}

func validateWriteInput(input writeInput) string {
	nameLength := utf8.RuneCountInString(input.Name)

	switch {
	case nameLength < 3:
		return "name must contain at least 3 characters"

	case nameLength > 120:
		return "name cannot exceed 120 characters"

	case utf8.RuneCountInString(input.Description) > 2000:
		return "description cannot exceed 2000 characters"

	case !common.IsKnownCategory(input.Category):
		return "category must be one of: " + strings.Join(common.Categories, ", ")

	case input.Price < 100:
		return "price must be at least 100"

	case input.Price > 1_000_000_000:
		return "price cannot exceed 1000000000"

	case input.Stock < 0:
		return "stock cannot be negative"

	case input.Stock > 100_000:
		return "stock cannot exceed 100000"
	}

	return ""
}
