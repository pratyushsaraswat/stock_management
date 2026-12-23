# Stocky

Backend service to reward users with shares of Indian stocks. The user gets the full shares. The company pays for the shares and the fees, and these are recorded in a ledger.

## Tech used

- Go
- Gin
- Logrus
- PostgreSQL

## How to run

Docker and Go are needed.

Start the database:

```
docker compose -f deployer/docker-compose.yml up -d postgres
```

Start the app:

```
go run .
```

The app runs on http://localhost:8080. Tables are created when the app starts. The database name is `assignment`.

## Folder structure

- `main.go` - starts the app
- `deployer` - docker compose file
- `pkg/common` - config, database, schema, errors
- `pkg/server` - HTTP server
- `pkg/services/reward` - create and reverse rewards
- `pkg/services/portfolio` - portfolio, stats and history
- `pkg/services/corporate` - split, merger and delisting
- `pkg/services/price` - fetches stock prices every hour
- `pkg/services/ledger` - ledger entries and fees
- `pkg/services/stock` - common stock queries
- `postman` - Postman collection

## APIs

### POST /reward

Gives shares to a user. `rewardedAt` is optional.

Request:

```json
{
  "eventId": "reward-001",
  "userId": "user1",
  "symbol": "TCS",
  "quantity": 2.5,
  "rewardedAt": "2026-12-22T10:00:00+05:30"
}
```

Response:

```json
{
  "id": 1,
  "userId": "user1",
  "symbol": "TCS",
  "quantity": "2.5",
  "rewardedAt": "2026-12-22T10:00:00+05:30"
}
```

### GET /today-stocks/:userId

Returns the rewards given to the user today.

```json
{
  "rewards": [
    {
      "id": 1,
      "userId": "user1",
      "symbol": "TCS",
      "quantity": "2.5",
      "rewardedAt": "2026-12-22T10:00:00+05:30"
    }
  ],
  "userId": "user1"
}
```

### GET /historical-inr/:userId

Returns the INR value for each past day, up to yesterday.

```json
{
  "history": [
    { "date": "2026-12-20", "value": "8437.755" },
    { "date": "2026-12-21", "value": "8437.755" }
  ],
  "userId": "user1"
}
```

### GET /stats/:userId

Returns the shares rewarded today and the current portfolio value.

```json
{
  "userId": "user1",
  "todayShares": [{ "symbol": "TCS", "quantity": "2.5" }],
  "currentValue": "8437.755"
}
```

### GET /portfolio/:userId

Returns the current holdings of the user.

```json
{
  "userId": "user1",
  "holdings": [
    {
      "symbol": "TCS",
      "quantity": "2.5",
      "price": "3375.102",
      "priceUpdatedAt": "2026-12-22T10:00:00+05:30",
      "priceStale": false,
      "value": "8437.755"
    }
  ],
  "totalValue": "8437.755"
}
```

### POST /reward/:id/reverse

Cancels a reward. No request body.

```json
{ "message": "reward reversed" }
```

### POST /corporate-action

Applies a split, merger or delisting. `type` can be `SPLIT`, `MERGER` or `DELIST`. `ratio` is needed for split and merger. `newSymbol` is needed for merger.

Request:

```json
{
  "eventId": "split-001",
  "type": "SPLIT",
  "symbol": "TCS",
  "ratio": 2
}
```

Response:

```json
{ "message": "corporate action applied" }
```

### Errors

```json
{ "error": "stock not found: XYZ" }
```

- 400 - invalid request
- 404 - stock or reward not found
- 409 - duplicate or conflicting request
- 500 - server error
- 503 - price not available

## Database schema

- `stocks` - list of stocks and their status
- `stock_prices` - all fetched prices
- `stock_events` - rewards, reversals, splits and mergers
- `ledger_entries` - debit and credit entries for shares, cash and fees
- `corporate_actions` - splits, mergers and delistings applied

Relationships:

- `stock_prices`, `stock_events`, `ledger_entries` and `corporate_actions` refer to `stocks` by symbol
- `ledger_entries.stock_event_id` refers to `stock_events.id`
- `stock_events.reverses_id` refers to the reward that was reversed

Quantity is stored as `NUMERIC(18, 6)` and INR amount as `NUMERIC(18, 4)`.

## Edge cases

- Duplicate rewards: `eventId` is unique, so the same reward is not saved twice.
- Refunds: a reversal adds an opposite entry. The old entry is not deleted.
- Split and merger: new entries are added for every user holding the stock.
- Delisting: no new rewards can be given for that stock.
- Rounding: decimal values are used instead of float.
- Price service down: the last price is used and marked as stale after 2 hours. New rewards are not accepted if a fresh price is not available.

## Scaling

- The app does not keep user data in memory, so more than one instance can run.
- Indexes are added on the columns used most in queries.
- With many instances, the price refresh should run in a separate worker.
- For users with a long history, daily values can be stored instead of calculated every time.

## Limitations

- Prices are random.
- There is no authentication.
- Backdated rewards use the current price.

## Live demo

The app is hosted on Render: https://stocky-i3g4.onrender.com/health

It is on the free plan, so the first request can take up to a minute.

## Configuration

The app works with the default values, so a `.env` file is not needed. These environment variables can be changed:

- `PORT` - default is `8080`
- `DATABASE_URL` - default is the local docker database
- `LOG_LEVEL` - default is `info`
- `PRICE_REFRESH_INTERVAL` - default is `1h`

## Postman

Import `postman/stocky.postman_collection.json` into Postman. It uses the live URL. To test locally, change `baseUrl` to `http://localhost:8080`.

Use a new `eventId` for every new reward. To reverse a reward, set `rewardId` to the `id` returned when it was created.

Merger and delist cannot be undone, so please try them locally.
