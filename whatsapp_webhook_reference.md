# WhatsApp Cloud API — Webhook Payload Reference

Reference for the inbound webhook payloads Sallam receives from the Meta (WhatsApp) Cloud API, documenting the envelope and every `value.messages[]` type.

> **Note on comments:** JSON does not support comments. All the sample payloads below are valid JSON; explanations live in the tables and notes, not inside the JSON.

---

## 1. The envelope

Every webhook has the same outer shape. The interesting part is always `entry[].changes[].value`.

```json
{
  "object": "whatsapp_business_account",
  "entry": [
    {
      "id": "111111111111111",
      "changes": [
        {
          "field": "messages",
          "value": { }
        }
      ]
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `object` | Always `"whatsapp_business_account"`. Sanity-check this before processing. |
| `entry[].id` | The WhatsApp Business Account (WABA) ID — the account, not the phone number. |
| `changes[].field` | The subscription that fired. `"messages"` in our case. **Important:** the same `"messages"` field delivers *both* inbound messages (`value.messages[]`) and outbound delivery receipts (`value.statuses[]`). Branch on which array is present. |
| `changes[].value` | The payload. Structure documented below. |

### Batching

A single webhook can contain **multiple** `entry` items, each with **multiple** `changes`, and a `value` can carry **multiple** messages and statuses at once. Always loop over all of them — never assume `entry[0].changes[0]`.

---

## 2. The `value` object (messages)

```json
{
  "messaging_product": "whatsapp",
  "metadata": {
    "display_phone_number": "15550001111",
    "phone_number_id": "222222222222222"
  },
  "contacts": [
    {
      "wa_id": "201157187700",
      "profile": { "name": "Test User" }
    }
  ],
  "messages": [ ]
}
```

| Field | Meaning |
|---|---|
| `messaging_product` | Always `"whatsapp"`. |
| `metadata.phone_number_id` | ID of **our** business number that received the message. Stable identifier — use it as part of the conversation key. |
| `metadata.display_phone_number` | Human-readable business number. Display only; do not key on it. |
| `contacts[].wa_id` | The **customer's** WhatsApp ID, full international format, no `+`. Usually equals their phone number but not guaranteed (e.g. after a number migration). |
| `contacts[].profile.name` | Customer's WhatsApp profile name. User-controlled and mutable — treat as display metadata, not an identifier. |
| `messages[]` | Array of inbound messages. Each has a `type` field that determines which sibling object is present. |

### Phone number format

Meta sends `wa_id` / `from` in full international format **without** a leading `+` (e.g. an Egyptian number arrives as `201157187700`, not `01157187700`). Normalize on ingest if you compare against locally stored numbers.

---

## 3. Fields common to every message

Every object in `messages[]` shares these fields regardless of type:

```json
{
  "id": "wamid.HBgL... ==",
  "from": "201157187700",
  "timestamp": "1784468253",
  "type": "text"
}
```

| Field | Meaning |
|---|---|
| `id` | The `wamid` — globally unique per message. **This is the idempotency / dedup key.** Max 128 chars. |
| `from` | Sender's WhatsApp ID (same format as `wa_id`). |
| `timestamp` | Unix epoch **seconds**, as a *string*. Parse to int, then to time. This is the ordering source of truth — not arrival order. |
| `type` | Determines which content object is present: `text`, `image`, `audio`, `video`, `document`, `sticker`, `location`, `contacts`, `interactive`, `reaction`, `button`, `order`, `system`, or `unsupported`. |

### Optional shared objects

**`context`** — present when the message is a reply, forward, or an ad/product referral:

```json
"context": {
  "from": "201157187700",
  "id": "wamid.PREVIOUS_MESSAGE_ID",
  "forwarded": true
}
```

`context.id` is the `wamid` of the message being replied to — useful for threading.

**`errors`** — present when the message could not be processed (see §16).

---

## 4. `text`

```json
{
  "id": "wamid.607d68356761585e5ec2ccae7e039217",
  "from": "201157187700",
  "timestamp": "1784468253",
  "type": "text",
  "text": { "body": "hello again" }
}
```

| Field | Meaning |
|---|---|
| `text.body` | The message text. |

---

## 5. `image`

```json
{
  "id": "wamid...",
  "from": "201157187700",
  "timestamp": "1784468253",
  "type": "image",
  "image": {
    "id": "1234567890",
    "mime_type": "image/jpeg",
    "sha256": "hash...",
    "caption": "optional caption"
  }
}
```

| Field | Meaning |
|---|---|
| `image.id` | **Media ID.** The binary is not in the webhook — fetch it separately via the Media API using this ID (see §14). |
| `image.mime_type` | e.g. `image/jpeg`, `image/png`. |
| `image.sha256` | Hash of the media, for integrity checks / dedup of the binary. |
| `image.caption` | Optional caption text. |

---

## 6. `video`

```json
{
  "type": "video",
  "video": {
    "id": "1234567890",
    "mime_type": "video/mp4",
    "sha256": "hash...",
    "caption": "optional caption"
  }
}
```

Same shape as `image` (`id`, `mime_type`, `sha256`, optional `caption`). Fetch binary via Media API.

---

## 7. `audio`

```json
{
  "type": "audio",
  "audio": {
    "id": "1234567890",
    "mime_type": "audio/ogg; codecs=opus",
    "sha256": "hash...",
    "voice": true
  }
}
```

| Field | Meaning |
|---|---|
| `audio.id` | Media ID — fetch via Media API. |
| `audio.mime_type` | e.g. `audio/ogg; codecs=opus`. |
| `audio.voice` | `true` if it is a recorded voice note, `false`/absent for an uploaded audio file. |

---

## 8. `document`

```json
{
  "type": "document",
  "document": {
    "id": "1234567890",
    "mime_type": "application/pdf",
    "sha256": "hash...",
    "filename": "invoice.pdf",
    "caption": "optional caption"
  }
}
```

| Field | Meaning |
|---|---|
| `document.id` | Media ID — fetch via Media API. |
| `document.mime_type` | e.g. `application/pdf`. |
| `document.filename` | Original filename supplied by the sender. |
| `document.caption` | Optional caption. |

---

## 9. `sticker`

```json
{
  "type": "sticker",
  "sticker": {
    "id": "1234567890",
    "mime_type": "image/webp",
    "sha256": "hash...",
    "animated": false
  }
}
```

| Field | Meaning |
|---|---|
| `sticker.id` | Media ID — fetch via Media API. |
| `sticker.mime_type` | Always `image/webp`. |
| `sticker.animated` | `true` for animated stickers. |

---

## 10. `location`

```json
{
  "type": "location",
  "location": {
    "latitude": 30.0444,
    "longitude": 31.2357,
    "name": "Cairo Tower",
    "address": "Zohicthe St, Cairo"
  }
}
```

| Field | Meaning |
|---|---|
| `location.latitude` | Latitude (number). |
| `location.longitude` | Longitude (number). |
| `location.name` | Optional place name. |
| `location.address` | Optional street address. |

---

## 11. `contacts`

Note: `contacts` here is a **message type** (a shared contact card). Do not confuse it with the top-level `value.contacts[]` (the sender's profile). It is an array — a user can share several cards at once.

```json
{
  "type": "contacts",
  "contacts": [
    {
      "name": {
        "formatted_name": "John Doe",
        "first_name": "John",
        "last_name": "Doe"
      },
      "phones": [
        { "phone": "+201000000000", "type": "CELL", "wa_id": "201000000000" }
      ],
      "emails": [
        { "email": "john@example.com", "type": "WORK" }
      ]
    }
  ]
}
```

Each contact may also include `addresses[]`, `org`, `urls[]`, and `birthday`. `phones[].wa_id` is present when that number is on WhatsApp.

---

## 12. `interactive`

Sent when the user taps a reply button or selects a list item from an interactive message we sent.

**Button reply:**

```json
{
  "type": "interactive",
  "interactive": {
    "type": "button_reply",
    "button_reply": {
      "id": "btn-yes",
      "title": "Yes"
    }
  }
}
```

**List reply:**

```json
{
  "type": "interactive",
  "interactive": {
    "type": "list_reply",
    "list_reply": {
      "id": "opt-1",
      "title": "Option 1",
      "description": "optional description"
    }
  }
}
```

| Field | Meaning |
|---|---|
| `interactive.type` | `button_reply` or `list_reply`. Branch on this. |
| `...reply.id` | The developer-defined ID we set when sending — this is what to switch on in the decision-tree module. |
| `...reply.title` | The visible label the user tapped. |
| `list_reply.description` | Optional secondary text (list rows only). |

---

## 13. `reaction`

```json
{
  "type": "reaction",
  "reaction": {
    "message_id": "wamid.MESSAGE_BEING_REACTED_TO",
    "emoji": "👍"
  }
}
```

| Field | Meaning |
|---|---|
| `reaction.message_id` | The `wamid` of the message being reacted to. |
| `reaction.emoji` | The emoji. An **empty** `emoji` means the user *removed* their reaction. |

---

## 14. Media handling (image / video / audio / document / sticker)

Media messages never contain the binary — only a media `id`. To get the file:

1. `GET /{media-id}` → returns a short-lived download URL plus `mime_type` and `file_size`.
2. `GET` that URL with the `Authorization: Bearer` header → returns the bytes.

The URL is temporary and the request must be authenticated. Store the media ID and/or download and persist the binary yourself; do not rely on the URL long-term.

---

## 15. Delivery receipts — `value.statuses[]`

Delivered on the **same** `messages` subscription but as `statuses[]` instead of `messages[]`. These are **not** new messages — they update the state of an **outbound** message we previously sent.

```json
{
  "messaging_product": "whatsapp",
  "metadata": {
    "display_phone_number": "15550001111",
    "phone_number_id": "222222222222222"
  },
  "statuses": [
    {
      "id": "wamid.OUTBOUND_MESSAGE_ID",
      "status": "delivered",
      "timestamp": "1784468300",
      "recipient_id": "201157187700",
      "conversation": { "id": "CONVERSATION_ID" },
      "pricing": { "billable": true, "category": "service" }
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `id` | The `wamid` of the **outbound** message this status refers to. |
| `status` | `sent` → `delivered` → `read`, or `failed`. |
| `recipient_id` | Customer's WhatsApp ID. |
| `timestamp` | Unix epoch seconds (string). |
| `errors[]` | Present when `status` is `failed` (see §16). |

**Processing:** this is an `UPDATE messages SET status = ... WHERE wamid = ...`, not an insert.

---

## 16. Errors — `unsupported` messages and `errors[]`

When a message can't be delivered or parsed, you may get `type: "unsupported"` on an inbound message, or an `errors[]` array on a message or status:

```json
{
  "errors": [
    {
      "code": 131051,
      "title": "Message type unknown",
      "message": "Message type is currently not supported.",
      "error_data": { "details": "..." }
    }
  ]
}
```

Log these; do not treat them as normal content.

---

## 17. `button`, `order`, `system` (less common)

- **`button`** — reply from a *template* quick-reply button. Shape: `button: { text, payload }`.
- **`order`** — customer placed an order from a catalog. Shape: `order: { catalog_id, text, product_items[] }`.
- **`system`** — account-level events such as a customer changing their number. Shape: `system: { body, type, wa_id / new_wa_id }`. Relevant if you key conversations on `wa_id` — handle the number change so history isn't split.

---

## 18. Parsing checklist for Sallam

1. **Verify the signature** (`X-Hub-Signature-256`, HMAC-SHA256 of the raw body with the app secret) on the raw bytes *before* parsing.
2. **Persist the raw payload** to the inbox table and return `200` immediately.
3. In the worker, **loop** over `entry[] → changes[] → value`.
4. **Branch** on `value.messages[]` (inbound) vs `value.statuses[]` (delivery receipts).
5. For each message, **switch on `type`** to extract the right content object.
6. **Dedup on `wamid`** via a unique constraint + `ON CONFLICT DO NOTHING`.
7. **Order by `timestamp`**, not by arrival/processing order.
8. For media types, **enqueue a fetch** of the binary using the media `id`.
