// Copyright 2021-present Airheart, Inc. All rights reserved.
// This source code is licensed under the Apache 2.0 license found
// in the LICENSE file in the root directory of this source tree.

package duffel

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/h2non/gock.v1"
)

func TestCreateOrderChangeRequest(t *testing.T) {
	defer gock.Off()
	// gock.Observe(gock.DumpRequest)

	gock.New("https://api.duffel.com").
		Post("/air/order_change_requests").
		JSON(`{
			"data": {
				"slices": {
					"remove": [
						{
							"slice_id": "sli_00009htYpSCXrwaB9Dn123"
						}
					],
					"add": [
						{
							"origin": "LHR",
							"destination": "JFK",
							"departure_date": "2020-04-24",
							"cabin_class": "economy"
						}
					]
				},
				"order_id": "ord_0000A3bQ8FJIQoEfuC07n6"
			}
		}`).
		Reply(201).
		SetHeader("Ratelimit-Limit", "5").
		SetHeader("Ratelimit-Remaining", "5").
		SetHeader("Ratelimit-Reset", time.Now().Format(time.RFC1123)).
		SetHeader("Date", time.Now().Format(time.RFC1123)).
		File("fixtures/201-create-order-change-request.json")

	a := assert.New(t)

	ctx := context.TODO()
	client := New("duffel_test_123")
	order, err := client.CreateOrderChangeRequest(ctx, OrderChangeRequestParams{
		OrderID: "ord_0000A3bQ8FJIQoEfuC07n6",
		Slices: SliceChange{
			Remove: []SliceRemove{
				{SliceID: "sli_00009htYpSCXrwaB9Dn123"},
			},
			Add: []SliceAdd{
				{
					Origin:        "LHR",
					Destination:   "JFK",
					DepartureDate: Date(time.Date(2020, time.April, 24, 0, 0, 0, 0, time.UTC)),
					CabinClass:    CabinClassEconomy,
				},
			},
		},
	})
	a.NoError(err)
	a.Equal("ocr_0000A3bQP9RLVfNUcdpLpw", order.ID)
	a.Equal("ord_0000A3bQ8FJIQoEfuC07n6", order.OrderID)
	a.Equal(false, order.LiveMode)
	a.Len(order.OrderChangeOffers, 1)
}

func TestGetOrderChangeRequest(t *testing.T) {
	defer gock.Off()
	// gock.Observe(gock.DumpRequest)

	gock.New("https://api.duffel.com").
		Get("/air/order_change_requests/ocr_0000A3bQP9RLVfNUcdpLpw").
		Reply(200).
		SetHeader("Ratelimit-Limit", "5").
		SetHeader("Ratelimit-Remaining", "5").
		SetHeader("Ratelimit-Reset", time.Now().Format(time.RFC1123)).
		SetHeader("Date", time.Now().Format(time.RFC1123)).
		File("fixtures/200-get-order-change-request.json")

	a := assert.New(t)

	ctx := context.TODO()
	client := New("duffel_test_123")

	data, err := client.GetOrderChangeRequest(ctx, "ocr_0000A3bQP9RLVfNUcdpLpw")
	a.NoError(err)
	a.Equal("ocr_0000A3bQP9RLVfNUcdpLpw", data.ID)
	a.Equal("ord_0000A3bQ8FJIQoEfuC07n6", data.OrderID)
	a.Equal("35.50 GBP", data.OrderChangeOffers[0].NewTotalAmount().String())
	a.Equal("10.50 GBP", data.OrderChangeOffers[0].PenaltyTotalAmount().String())
	a.Equal("90.80 GBP", data.OrderChangeOffers[0].ChangeTotalAmount().String())
}

func TestCreatePendingOrderChange(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.duffel.com").
		Post("/air/order_changes").
		Reply(201).
		SetHeader("Ratelimit-Limit", "5").
		SetHeader("Ratelimit-Remaining", "5").
		SetHeader("Ratelimit-Reset", time.Now().Format(time.RFC1123)).
		SetHeader("Date", time.Now().Format(time.RFC1123)).
		File("fixtures/201-create-pending-order-change.json")

	a := assert.New(t)

	ctx := context.TODO()
	client := New("duffel_test_123")

	data, err := client.CreatePendingOrderChange(ctx, "oco_0000A3vUda8dKRtUSQPSXw")
	a.NoError(err)
	a.Equal("ocr_0000A3tQSmKyqOrcySrGbo", data.ID)
	a.Equal("ord_0000A3tQcCRZ9R8OY0QlxA", data.OrderID)
}

func TestGetOrderChangeOffer(t *testing.T) {
	a := assert.New(t)
	client, rec := newRecordingClient(t, http.StatusOK, "fixtures/200-get-order-change-offer.json")

	offer, err := client.GetOrderChangeOffer(context.TODO(), "oco_0000A3vUda8dKRtUSQPSXw")
	require.NoError(t, err)
	a.Equal("/air/order_change_offers/oco_0000A3vUda8dKRtUSQPSXw", rec.Path)
	a.Equal("oce_0000A4QasEUIjJ6jHKfhHU", offer.OrderChangeID)
	a.Equal("90.80 GBP", offer.ChangeTotalAmount().String())
	a.Equal("35.50 GBP", offer.NewTotalAmount().String())
	a.Equal("10.50 GBP", offer.PenaltyTotalAmount().String())
	a.Equal(2020, time.Time(offer.ExpiresAt).Year())

	_, err = client.GetOrderChangeOffer(context.TODO(), "ocr_0000A3vUda8dKRtUSQPSXw")
	a.Error(err)
}

func TestListOrderChangeOffers(t *testing.T) {
	a := assert.New(t)
	client, rec := newRecordingClient(t, http.StatusOK, "fixtures/200-list-order-change-offers.json")

	offers, err := Collect(client.ListOrderChangeOffers(
		context.TODO(), ListOrderChangeOffersParams{OrderChangeRequestID: "ocr_0000A3bQP9RLVfNUcdpLpw", Sort: SortParamChangeTotalAmount},
	))
	require.NoError(t, err)
	a.Equal("/air/order_change_offers", rec.Path)
	a.Equal("ocr_0000A3bQP9RLVfNUcdpLpw", rec.Query.Get("order_change_request_id"))
	a.Equal("change_total_amount", rec.Query.Get("sort"))
	require.Len(t, offers, 1)
	a.Equal("oco_0000A3vUda8dKRtUSQPSXw", offers[0].ID)
}

func TestListOrderChangeOffersRequiresRequestID(t *testing.T) {
	client, rec := newRecordingClient(t, http.StatusOK, "fixtures/200-list-order-change-offers.json")

	for name, params := range map[string][]ListOrderChangeOffersParams{
		"no params":    nil,
		"empty id":     {{}},
		"wrong prefix": {{OrderChangeRequestID: "ord_0000A3bQP9RLVfNUcdpLpw"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Collect(client.ListOrderChangeOffers(context.TODO(), params...)); err == nil {
				t.Error("ListOrderChangeOffers() error = nil, want an id error")
			}
			if rec.Path != "" {
				t.Errorf("request sent to %q, want none", rec.Path)
			}
		})
	}
}

func TestGetOrderChange(t *testing.T) {
	a := assert.New(t)
	client, rec := newRecordingClient(t, http.StatusOK, "fixtures/200-get-order-change.json")

	change, err := client.GetOrderChange(context.TODO(), "oce_0000A3tQSmKyqOrcySrGbo")
	require.NoError(t, err)
	a.Equal("/air/order_changes/oce_0000A3tQSmKyqOrcySrGbo", rec.Path)
	a.Equal(time.Date(2020, 1, 17, 10, 42, 14, 545052000, time.UTC), time.Time(change.ExpiresAt))
	a.Equal("30.50 GBP", change.ChangeTotalAmount().String())
	a.Equal("121.30 GBP", change.NewTotalAmount().String())
	a.Equal("15.50 GBP", change.PenaltyTotalAmount().String())
}
