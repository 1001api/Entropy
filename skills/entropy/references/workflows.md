# Connect HTTP requests

## Capture before reuse

Read a representative response from tests or schemas. For a response like
`{"data":[{"id":42}]}`, the [catalog example](../assets/catalog.yaml)
captures `$.data[*].id` into `session.ids`. The detail path uses
`/products/${session.ids.random}`. For a single object capture `$.data.id`
and use the scalar directly. Keep related fields together when their pairing
matters. Independent random selections can refer to different records.

Use `/products/${session.ids.preferred}` or `$dataset.products.preferred.id`
in requests when list order represents popularity. Rank starts at 1 and
weight falls as (rank + 1)⁻¹·¹⁵. The visitor gives four times the weight
to a stable subset of categories derived from their saved seed. Selection
uses a row's `category`, then `id`, scalar value or position as available.
Use `.random` for uniform draws. Each occurrence draws independently.


Use `session` for this visit and `memory` for future visits. In a body,
`cart_id: $session.cart.id` passes a typed value. For eligibility use bare
keys such as `requires: {session.cart.count: {gt: 0}}`. Ensure a visitor can
recover from an empty list, missing capture or expired session.

## Authentication

Mark protected actions with `auth: true`. Configure top-level `auth.login`
with the API's method, path and body, for example
`{email: $user.email, password: $user.password}`. New generated users need
`auth.register` first. For login-only tests set `population.accounts` to a
private file of existing test accounts with distinct emails and nonempty
passwords. Cover the full population to avoid generating extra users.

Check for cookies or top-level `token` or `access_token` in successful auth
responses. Entropy sends bearer tokens and can use `refresh_token` with
`auth.refresh`. Verify compatibility before enabling protected flows.
Never copy production secrets into a scenario or report.

## Choose the unit of work

- Separate actions let a visitor leave between discovery and purchase.
- Use ordered `steps` for one operation whose later requests depend on earlier
  captures. A positive integer `repeat` repeats a request. Check write effects.
- Use `parallel` for independent GET or HEAD requests. Siblings cannot rely
  on each other's captures. Put behavior and auth on the parent action.
- For a confirmed 201 order response, an `outcomes` entry can match
  `status: 201`, record `metrics: {orders: {increment: 1}}`, capture
  `memory.last_order: $.data.id` and `clear: [session.cart]`. Match actual
  status and payload semantics before counting a conversion.

In a source checkout see `examples/shop/`, `examples/sequence/` and
`examples/report/` for complete scenarios.
