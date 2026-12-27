# The bank service

`POST {bank}/payments` with a JSON body `{"id": "...", "cents": 1250}`.

| Answer | Meaning |
|---|---|
| 201 | Booked |
| 402 | Refused for good. Do not send it again. |
| 503 | Busy, try again |

The bank answers within 2 seconds or not at all. Send a payment at most 3 times.

Every request is a new payment, unless it carries the header `Idempotency-Key` with a value that the bank has seen before.
