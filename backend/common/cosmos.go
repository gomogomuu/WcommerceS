package common

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos"
)

var (
	CosmosClient *azcosmos.Client

	UsersContainer            *azcosmos.ContainerClient
	ProductsContainer         *azcosmos.ContainerClient
	TransactionsContainer     *azcosmos.ContainerClient
	TransactionItemsContainer *azcosmos.ContainerClient
)

type containerDefinition struct {
	id                string
	partitionKeyPaths []string
}

func InitCosmos() error {
	endpoint := strings.TrimSpace(os.Getenv("COSMOS_ENDPOINT"))
	key := strings.TrimSpace(os.Getenv("COSMOS_KEY"))
	databaseName := strings.TrimSpace(os.Getenv("COSMOS_DATABASE"))

	if endpoint == "" || key == "" || databaseName == "" {
		return fmt.Errorf("COSMOS_ENDPOINT, COSMOS_KEY and COSMOS_DATABASE are required")
	}

	credential, err := azcosmos.NewKeyCredential(key)
	if err != nil {
		return fmt.Errorf("create Cosmos DB credential: %w", err)
	}

	clientOptions := &azcosmos.ClientOptions{}
	if isLocalEndpoint(endpoint) {
		// ponytail: the emulator ships a self-signed certificate; TLS verification is
		// skipped only for localhost. Upgrade path: supply a trusted emulator CA.
		clientOptions.Transport = &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
			},
		}
	}

	client, err := azcosmos.NewClientWithKey(endpoint, credential, clientOptions)
	if err != nil {
		return fmt.Errorf("create Cosmos DB client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	database, err := ensureDatabase(ctx, client, databaseName)
	if err != nil {
		return err
	}

	definitions := []containerDefinition{
		{id: "users", partitionKeyPaths: []string{"/id"}},
		{id: "products", partitionKeyPaths: []string{"/productCategory", "/id"}},
		{id: "transactions", partitionKeyPaths: []string{"/id"}},
		{id: "transaction_items", partitionKeyPaths: []string{"/transactionId"}},
	}

	containers := make(map[string]*azcosmos.ContainerClient, len(definitions))

	for _, definition := range definitions {
		container, err := ensureContainer(ctx, database, definition)
		if err != nil {
			return err
		}

		containers[definition.id] = container
	}

	CosmosClient = client
	UsersContainer = containers["users"]
	ProductsContainer = containers["products"]
	TransactionsContainer = containers["transactions"]
	TransactionItemsContainer = containers["transaction_items"]

	return nil
}

func ensureDatabase(
	ctx context.Context,
	client *azcosmos.Client,
	databaseName string,
) (*azcosmos.DatabaseClient, error) {
	database, err := client.NewDatabase(databaseName)
	if err != nil {
		return nil, fmt.Errorf("create database client %q: %w", databaseName, err)
	}

	if _, err := database.Read(ctx, nil); err == nil {
		return database, nil
	} else if !isNotFound(err) {
		return nil, fmt.Errorf("read database %q: %w", databaseName, err)
	}

	_, err = client.CreateDatabase(ctx, azcosmos.DatabaseProperties{ID: databaseName}, nil)
	if err != nil && !isConflict(err) {
		return nil, fmt.Errorf("create database %q: %w", databaseName, err)
	}

	return database, nil
}

func ensureContainer(
	ctx context.Context,
	database *azcosmos.DatabaseClient,
	definition containerDefinition,
) (*azcosmos.ContainerClient, error) {
	container, err := database.NewContainer(definition.id)
	if err != nil {
		return nil, fmt.Errorf("create container client %q: %w", definition.id, err)
	}

	response, err := container.Read(ctx, nil)
	if err == nil {
		if err := validatePartitionKey(definition, response.ContainerProperties); err != nil {
			return nil, err
		}

		return container, nil
	} else if !isNotFound(err) {
		return nil, fmt.Errorf("read container %q: %w", definition.id, err)
	}

	properties := azcosmos.ContainerProperties{
		ID: definition.id,
		PartitionKeyDefinition: azcosmos.PartitionKeyDefinition{
			Paths: definition.partitionKeyPaths,
		},
	}

	_, err = database.CreateContainer(ctx, properties, nil)
	if err != nil && !isConflict(err) {
		return nil, fmt.Errorf("create container %q: %w", definition.id, err)
	}

	response, err = container.Read(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("verify container %q: %w", definition.id, err)
	}

	if err := validatePartitionKey(definition, response.ContainerProperties); err != nil {
		return nil, err
	}

	return container, nil
}

func validatePartitionKey(
	definition containerDefinition,
	properties *azcosmos.ContainerProperties,
) error {
	if properties == nil {
		return fmt.Errorf("container %q returned no properties", definition.id)
	}

	actualPaths := properties.PartitionKeyDefinition.Paths
	expectedPaths := definition.partitionKeyPaths

	if len(actualPaths) != len(expectedPaths) {
		return fmt.Errorf(
			"container %q uses partition key paths %v; expected %v",
			definition.id,
			actualPaths,
			expectedPaths,
		)
	}

	for index := range expectedPaths {
		if actualPaths[index] != expectedPaths[index] {
			return fmt.Errorf(
				"container %q uses partition key paths %v; expected %v",
				definition.id,
				actualPaths,
				expectedPaths,
			)
		}
	}

	return nil
}

func isLocalEndpoint(endpoint string) bool {
	host := strings.ToLower(strings.TrimSpace(endpoint))

	return strings.HasPrefix(host, "https://localhost") ||
		strings.HasPrefix(host, "http://localhost") ||
		strings.HasPrefix(host, "https://127.0.0.1") ||
		strings.HasPrefix(host, "http://127.0.0.1")
}

func isNotFound(err error) bool {
	var responseError *azcore.ResponseError

	return errors.As(err, &responseError) && responseError.StatusCode == http.StatusNotFound
}

func isConflict(err error) bool {
	var responseError *azcore.ResponseError

	return errors.As(err, &responseError) && responseError.StatusCode == http.StatusConflict
}

func isPreconditionFailed(err error) bool {
	var responseError *azcore.ResponseError

	return errors.As(err, &responseError) && responseError.StatusCode == http.StatusPreconditionFailed
}

func CreateUser(ctx context.Context, user User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	_, err = UsersContainer.CreateItem(ctx, azcosmos.NewPartitionKeyString(user.ID), data, nil)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func ReadUserByUsername(ctx context.Context, username string) (User, bool, error) {
	const query = `SELECT * FROM c WHERE c.username = @username`

	options := &azcosmos.QueryOptions{
		QueryParameters: []azcosmos.QueryParameter{{Name: "@username", Value: username}},
	}

	pager := UsersContainer.NewQueryItemsPager(query, azcosmos.NewPartitionKey(), options)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return User{}, false, err
		}

		if len(page.Items) == 0 {
			continue
		}

		var user User

		if err := json.Unmarshal(page.Items[0], &user); err != nil {
			return User{}, false, err
		}

		return user, true, nil
	}

	return User{}, false, nil
}

func productPartitionKey(category string, productID string) azcosmos.PartitionKey {
	return azcosmos.NewPartitionKeyString(category).AppendString(productID)
}

func QueryProducts(
	ctx context.Context,
	search string,
	category string,
	sellerID string,
	sort string,
) ([]Product, error) {
	conditions := make([]string, 0, 3)
	parameters := make([]azcosmos.QueryParameter, 0, 3)

	if category != "" {
		conditions = append(conditions, "c.productCategory = @category")
		parameters = append(parameters, azcosmos.QueryParameter{Name: "@category", Value: category})
	}

	if sellerID != "" {
		conditions = append(conditions, "c.sellerId = @sellerId")
		parameters = append(parameters, azcosmos.QueryParameter{Name: "@sellerId", Value: sellerID})
	}

	if search != "" {
		conditions = append(conditions, "CONTAINS(LOWER(c.name), @search)")
		parameters = append(parameters, azcosmos.QueryParameter{Name: "@search", Value: strings.ToLower(search)})
	}

	query := "SELECT * FROM c"

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	options := &azcosmos.QueryOptions{QueryParameters: parameters}
	pager := ProductsContainer.NewQueryItemsPager(query, azcosmos.NewPartitionKey(), options)

	products := make([]Product, 0)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range page.Items {
			var product Product

			if err := json.Unmarshal(item, &product); err != nil {
				return nil, err
			}

			products = append(products, product)
		}
	}

	sortProducts(products, sort)

	return products, nil
}

func sortProducts(products []Product, order string) {
	sort.SliceStable(products, func(left int, right int) bool {
		switch order {
		case SortPriceAsc:
			return products[left].Price < products[right].Price

		case SortPriceDesc:
			return products[left].Price > products[right].Price

		case SortName:
			return products[left].Name < products[right].Name

		default:
			return products[left].CreatedAt.After(products[right].CreatedAt)
		}
	})
}

func ReadProduct(ctx context.Context, productID string) (Product, bool, error) {
	const query = `SELECT * FROM c WHERE c.id = @id`

	options := &azcosmos.QueryOptions{
		QueryParameters: []azcosmos.QueryParameter{{Name: "@id", Value: productID}},
	}

	pager := ProductsContainer.NewQueryItemsPager(query, azcosmos.NewPartitionKey(), options)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return Product{}, false, err
		}

		if len(page.Items) == 0 {
			continue
		}

		var product Product

		if err := json.Unmarshal(page.Items[0], &product); err != nil {
			return Product{}, false, err
		}

		return product, true, nil
	}

	return Product{}, false, nil
}

func ReadProductForUpdate(
	ctx context.Context,
	category string,
	productID string,
) (Product, azcore.ETag, bool, error) {
	response, err := ProductsContainer.ReadItem(ctx, productPartitionKey(category, productID), productID, nil)
	if err != nil {
		if isNotFound(err) {
			return Product{}, "", false, nil
		}

		return Product{}, "", false, err
	}

	var product Product

	if err := json.Unmarshal(response.Value, &product); err != nil {
		return Product{}, "", false, err
	}

	return product, response.ETag, true, nil
}

func CreateProduct(ctx context.Context, product Product) error {
	data, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("marshal product: %w", err)
	}

	_, err = ProductsContainer.CreateItem(ctx, productPartitionKey(product.Category, product.ID), data, nil)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func ReplaceProduct(ctx context.Context, product Product) error {
	data, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("marshal product: %w", err)
	}

	_, err = ProductsContainer.ReplaceItem(
		ctx,
		productPartitionKey(product.Category, product.ID),
		product.ID,
		data,
		nil,
	)
	if err != nil {
		return fmt.Errorf("replace product: %w", err)
	}

	return nil
}

func ReplaceProductIfUnchanged(
	ctx context.Context,
	product Product,
	etag azcore.ETag,
) (changed bool, err error) {
	data, err := json.Marshal(product)
	if err != nil {
		return false, fmt.Errorf("marshal product: %w", err)
	}

	_, err = ProductsContainer.ReplaceItem(
		ctx,
		productPartitionKey(product.Category, product.ID),
		product.ID,
		data,
		&azcosmos.ItemOptions{IfMatchEtag: &etag},
	)

	switch {
	case err == nil:
		return true, nil

	case isPreconditionFailed(err):
		return false, nil

	default:
		return false, fmt.Errorf("replace product: %w", err)
	}
}

func DeleteProduct(ctx context.Context, category string, productID string) error {
	_, err := ProductsContainer.DeleteItem(ctx, productPartitionKey(category, productID), productID, nil)
	if err != nil && !isNotFound(err) {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}

func CreateTransaction(ctx context.Context, transaction Transaction) error {
	header := transaction
	header.Items = nil

	data, err := json.Marshal(header)
	if err != nil {
		return fmt.Errorf("marshal transaction: %w", err)
	}

	_, err = TransactionsContainer.CreateItem(ctx, azcosmos.NewPartitionKeyString(header.ID), data, nil)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	return nil
}

func CreateTransactionItems(ctx context.Context, items []Item) error {
	for _, item := range items {
		data, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf("marshal transaction item: %w", err)
		}

		_, err = TransactionItemsContainer.CreateItem(
			ctx,
			azcosmos.NewPartitionKeyString(item.TransactionID),
			data,
			nil,
		)
		if err != nil {
			return fmt.Errorf("create transaction item: %w", err)
		}
	}

	return nil
}

func ReadTransaction(ctx context.Context, transactionID string) (Transaction, bool, error) {
	response, err := TransactionsContainer.ReadItem(
		ctx,
		azcosmos.NewPartitionKeyString(transactionID),
		transactionID,
		nil,
	)
	if err != nil {
		if isNotFound(err) {
			return Transaction{}, false, nil
		}

		return Transaction{}, false, err
	}

	var transaction Transaction

	if err := json.Unmarshal(response.Value, &transaction); err != nil {
		return Transaction{}, false, err
	}

	itemsByTransaction, err := QueryTransactionItems(ctx, []string{transactionID})
	if err != nil {
		return Transaction{}, false, err
	}

	transaction.Items = itemsByTransaction[transactionID]

	return transaction, true, nil
}

func ReplaceTransaction(ctx context.Context, transaction Transaction) error {
	header := transaction
	header.Items = nil

	data, err := json.Marshal(header)
	if err != nil {
		return fmt.Errorf("marshal transaction: %w", err)
	}

	_, err = TransactionsContainer.ReplaceItem(
		ctx,
		azcosmos.NewPartitionKeyString(header.ID),
		header.ID,
		data,
		nil,
	)
	if err != nil {
		return fmt.Errorf("replace transaction: %w", err)
	}

	return nil
}

func DeleteTransaction(ctx context.Context, transactionID string) error {
	_, err := TransactionsContainer.DeleteItem(ctx, azcosmos.NewPartitionKeyString(transactionID), transactionID, nil)
	if err != nil && !isNotFound(err) {
		return fmt.Errorf("delete transaction: %w", err)
	}

	return nil
}

func QueryTransactionsForBuyer(ctx context.Context, buyerID string) ([]Transaction, error) {
	const query = `SELECT * FROM c WHERE c.buyerId = @buyerId`

	options := []azcosmos.QueryParameter{{Name: "@buyerId", Value: buyerID}}

	return queryTransactionsWithItems(ctx, query, options)
}

func QueryTransactionsForSeller(ctx context.Context, sellerID string) ([]Transaction, error) {
	const query = `SELECT * FROM c WHERE ARRAY_CONTAINS(c.sellerIds, @sellerId)`

	options := []azcosmos.QueryParameter{{Name: "@sellerId", Value: sellerID}}

	return queryTransactionsWithItems(ctx, query, options)
}

func queryTransactionsWithItems(
	ctx context.Context,
	query string,
	parameters []azcosmos.QueryParameter,
) ([]Transaction, error) {
	options := &azcosmos.QueryOptions{QueryParameters: parameters}
	pager := TransactionsContainer.NewQueryItemsPager(query, azcosmos.NewPartitionKey(), options)

	transactions := make([]Transaction, 0)
	transactionIDs := make([]string, 0)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, raw := range page.Items {
			var transaction Transaction

			if err := json.Unmarshal(raw, &transaction); err != nil {
				return nil, err
			}

			transactions = append(transactions, transaction)
			transactionIDs = append(transactionIDs, transaction.ID)
		}
	}

	if len(transactions) == 0 {
		return transactions, nil
	}

	itemsByTransaction, err := QueryTransactionItems(ctx, transactionIDs)
	if err != nil {
		return nil, err
	}

	for index := range transactions {
		transactions[index].Items = itemsByTransaction[transactions[index].ID]
	}

	sort.SliceStable(transactions, func(left int, right int) bool {
		return transactions[left].CreatedAt.After(transactions[right].CreatedAt)
	})

	return transactions, nil
}

func QueryTransactionItems(ctx context.Context, transactionIDs []string) (map[string][]Item, error) {
	itemsByTransaction := make(map[string][]Item, len(transactionIDs))

	if len(transactionIDs) == 0 {
		return itemsByTransaction, nil
	}

	const query = `SELECT * FROM c WHERE ARRAY_CONTAINS(@transactionIds, c.transactionId)`

	options := &azcosmos.QueryOptions{
		QueryParameters: []azcosmos.QueryParameter{{Name: "@transactionIds", Value: transactionIDs}},
	}

	pager := TransactionItemsContainer.NewQueryItemsPager(query, azcosmos.NewPartitionKey(), options)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, raw := range page.Items {
			var item Item

			if err := json.Unmarshal(raw, &item); err != nil {
				return nil, err
			}

			itemsByTransaction[item.TransactionID] = append(itemsByTransaction[item.TransactionID], item)
		}
	}

	return itemsByTransaction, nil
}
