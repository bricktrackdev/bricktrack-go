// Code generated from the BrickTrack OpenAPI document. DO NOT EDIT.

package bricktrack

import "context"

// CheckProduct — Check the price now. Asks for a check right away (1 credit), at most once per 5 minutes; earlier calls return the product unchanged. A paused product has to be resumed first. The check runs in the background; with wait=true the answer waits for it. Read last_e…
//
// POST /products/{id}/check
func (c *Client) CheckProduct(ctx context.Context, params *CheckProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["check_product"], params.params(), options)
}

// DeleteProduct — Stop tracking a product. Removes the product and its price history.
//
// DELETE /products/{id}
func (c *Client) DeleteProduct(ctx context.Context, params *DeleteProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["delete_product"], params.params(), options)
}

// GetAccount — Plan and remaining credits. Your plan, the credits left (monthly allowance and packs), how many products you track and the credits they use per month, the credits each alert email costs, the days of history you can read and, on the free plan, the API and MCP requests…
//
// GET /account
func (c *Client) GetAccount(ctx context.Context, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_account"], nil, options)
}

// GetProduct — Get a product and its price history. The product's latest state and every price read of the period, oldest first. The history covers every read of this set number on this marketplace, including those made before you added it, so a product added today can come with months of p…
//
// GET /products/{id}
func (c *Client) GetProduct(ctx context.Context, params *GetProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_product"], params.params(), options)
}

// GetSetHistory — Price history of any set number. Every price BrickTrack read for a set number on a marketplace over the period, whoever tracks it, oldest first, with the lowest, highest and average of those prices. A price the store gave in another currency than the marketplace's isn't p…
//
// GET /history
func (c *Client) GetSetHistory(ctx context.Context, params *GetSetHistoryParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_set_history"], params.params(), options)
}

// ListProducts — List tracked products. Your watchlist, newest first, with each product's latest state and its recent prices (trend). Filter with set_number (and marketplace) to know if a product is tracked, or with filter to get the same lists as the app's tabs.
//
// GET /products
func (c *Client) ListProducts(ctx context.Context, params *ListProductsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_products"], params.params(), options)
}

// SearchSets — Search LEGO. LEGO sets matching a name, a theme or the start of a set number (up to 20, the biggest first), from BrickTrack's catalog of official sets, to find the set number to track. price is null: a set's price is read once it's tracked. Free, limit…
//
// GET /search
func (c *Client) SearchSets(ctx context.Context, params *SearchSetsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["search_sets"], params.params(), options)
}

// TrackProduct — Track a product. Adds a set number or a LEGO link to your watchlist. The first check runs in the background within seconds (checking is true until then): poll GET /products/{id}, or send wait: true to get the answer once it's done (up to 45 seconds). Each…
//
// POST /products
func (c *Client) TrackProduct(ctx context.Context, params *TrackProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["track_product"], params.params(), options)
}

// UpdateProduct — Change alerts and checks. Target price, drop alerts, check interval, or pause. Send only what changes. On the free plan, alerts (price drop, back in stock, target price) email for the first 5 products added among the active ones with an alert set; the others stay t…
//
// PATCH /products/{id}
func (c *Client) UpdateProduct(ctx context.Context, params *UpdateProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["update_product"], params.params(), options)
}

// ClearTargetPrice — Remove the target price of a product. UpdateProduct never sends null, so it cannot do this.
//
// PATCH /products/{id} with the body {"target_price": null}
func (c *Client) ClearTargetPrice(ctx context.Context, id string, options ...RequestOption) (*Response, error) {
	values := make([]param, 0, 2)
	if id != "" {
		values = append(values, param{"id", id})
	}
	values = append(values, param{"target_price", jsonNull{}})
	return c.call(ctx, endpoints["update_product"], values, options)
}

// endpoints lists every documented operation by its snake_case name.
var endpoints = map[string]endpoint{
	"check_product":   {path: "/products/{id}/check", methods: []string{"POST"}, json: true, required: []string{"id"}},
	"delete_product":  {path: "/products/{id}", methods: []string{"DELETE"}, json: true, required: []string{"id"}},
	"get_account":     {path: "/account", methods: []string{"GET"}, json: true, required: []string{}},
	"get_product":     {path: "/products/{id}", methods: []string{"GET"}, json: true, required: []string{"id"}},
	"get_set_history": {path: "/history", methods: []string{"GET"}, json: true, required: []string{"set_number"}},
	"list_products":   {path: "/products", methods: []string{"GET"}, json: true, required: []string{}},
	"search_sets":     {path: "/search", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"track_product":   {path: "/products", methods: []string{"POST"}, json: true, required: []string{"product"}},
	"update_product":  {path: "/products/{id}", methods: []string{"PATCH"}, json: true, required: []string{"id"}},
}
