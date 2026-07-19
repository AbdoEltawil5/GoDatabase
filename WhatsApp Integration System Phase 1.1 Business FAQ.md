# Title
WhatsApp Integration System – Phase 1.1: Business FAQ & Decision Tree Automated Resolution

---

## Feature Overview

This feature covers the customer-facing conversational layer of the new Integration System: receiving customer messages on WhatsApp, guiding them through a structured Decision Tree built from Business Team–supplied FAQs/business scenarios, and resolving the request automatically wherever possible. This phase owns the conversation from the moment a customer messages the company on WhatsApp until either (a) their issue is resolved automatically, or (b) the conversation is flagged as requiring a Human Agent — at which point ownership passes to Phase 1.2.

The term "FAQs" in this context refers to the business conversation flows and scenarios supplied by the Business Team, which are structured into a Decision Tree that guides the customer step by step.

---

## Business Objective

- Resolve as many customer inquiries as possible automatically, without any Human Agent involvement.
- Give the Business Team direct ownership of the conversational content (FAQs/scenarios) that drives customer self-service.
- Replace Widebot's conversational handling with an internally owned, extensible Decision Tree engine.
- Capture and store any customer-sent attachments (images, videos, documents, Voice Notes) so they are available to any downstream system (CRM, Marketplace, or future systems) .

---

## Current Flow (Using Widebot) vs. Future Flow (Using the Integration System)

### Current Flow (Widebot)
- Widebot receives the customer's WhatsApp message.
- Widebot runs its own FAQ/Decision Tree logic (configured and maintained on Widebot's platform).
- Resolution logic, conversation content, and customer interaction all live outside company infrastructure.
- The Business Team depends on Widebot's tooling and constraints to update FAQs/scenarios.

**Pain Points / Limitations**
- No ownership of the conversation flow or its underlying logic.
- Changes to FAQs/scenarios depend on a third-party platform's capabilities and turnaround.
- No visibility or stored copy of conversation data inside company infrastructure.
- Limited or no ability to extend the flow to integrate with internal systems (CRM, Marketplace) without vendor involvement.

### Future Flow (Integration System)
- The Integration System receives the customer's WhatsApp message directly.
- The message is routed to the Decision Tree Engine, built from Business Team–supplied FAQs/scenarios.
- The customer is guided step by step (via list messages) until either resolved or flagged for handover.
- All conversation data and attachments are stored inside company infrastructure.

**Benefits**
- Full ownership and control of conversational content and logic.
- Faster, more flexible updates to FAQs/scenarios by the Business Team.
- Conversation data owned internally, available to any future integrated system.
- Foundation for CRM (Phase 1.2) and Marketplace (Phase 1.3) integrations, released independently.

---

## Scope

- Receiving customer-initiated messages on WhatsApp.
- Presenting the Decision Tree as a list-message-based guided flow.
- Handling customer selections and free-text input during Decision Tree navigation.
- Resolving customer inquiries automatically where the Decision Tree provides a resolution.
- Detecting when the Decision Tree cannot resolve the inquiry and flagging the conversation as requiring a Human Agent (the flag itself — not what happens after).
- Receiving and storing customer-sent attachments (images, videos, documents, Voice Notes) for later consumption by downstream systems.
- Persisting all conversations and their resolution outcome.

---

## Out of Scope

- Any CRM functionality: handover processing, ticket creation, agent assignment, conversation history sync to/from CRM (Phase 1.2).
- Any Marketplace functionality: order status lookups, product information, inventory checks (Phase 1.3) — even though the Decision Tree may later route to Marketplace, that routing and the Marketplace interaction itself belong to Phase 1.3.
- Human Agent involvement of any kind.
- Session window tracking and template message rules (owned by Phase 1.2, since CRM/agent availability governs them).
- Widebot decommissioning or migration activities.

---

## Business Process

1. A customer sends a message to the company's WhatsApp number.
2. The Integration System receives the message and begins (or continues) the customer's conversation.
3. The customer is presented with the Decision Tree (a list message reflecting Business Team–defined categories/scenarios).
4. The customer selects an option, or sends free text.
5. If free text is sent instead of a valid selection, the list message is re-presented with a prompt to select an option.
6. Based on the selection, the Decision Tree either provides a resolution directly, or continues to a deeper step in the flow.
7. If fully resolved, the conversation is marked complete and the customer receives the final automated response.
8. If the Decision Tree reaches a point where it cannot resolve the request, the conversation is flagged as requiring a Human Agent — this flag is the handoff point to Phase 1.2.
9. If the customer sends any attachment during the conversation, it is received and stored regardless of the conversation's resolution path.

---

## End-to-End Process Flow

```mermaid
flowchart TD
    Customer[Customer sends WhatsApp message] --> IS[Integration System receives message]
    IS --> Store[Store message / attachment]
    Store --> DT[Present Decision Tree - list message]
    DT --> Input{Customer response type}
    Input -->|Valid selection| Step[Process Decision Tree step]
    Input -->|Free text| RePrompt[Re-present list message with prompt]
    RePrompt --> Input
    Step --> Resolved{Fully resolved?}
    Resolved -->|Yes| Complete[Send final automated response - Conversation resolved]
    Resolved -->|No, deeper step exists| DT
    Resolved -->|No resolution available| Flag[Flag conversation as requiring Human Agent]
    Flag -.->|Handoff to Phase 1.2| CRM[CRM Integration - Phase 1.2]
```

---

## User Journey

**Scenario: Customer resolves an issue automatically**
1. Customer messages WhatsApp asking about a general topic.
2. Receives the Decision Tree list message with relevant categories.
3. Selects the matching category.
4. Follows one or two more guided steps.
5. Receives a complete answer and the conversation ends — no agent involved.

**Scenario: Customer sends free text instead of selecting**
1. Customer types a full sentence instead of tapping a list option.
2. System re-sends the list message with a prompt asking them to select an option.
3. Customer selects an option and the flow continues normally.

**Scenario: Customer's issue cannot be resolved automatically**
1. Customer follows the Decision Tree but reaches a category with no automated resolution.
2. The conversation is flagged as requiring a Human Agent.
3. (What happens next is entirely covered by Phase 1.2.)

---

## Functional Requirements

- The system shall receive customer-initiated WhatsApp messages.
- The system shall present the Decision Tree as a list message at the start of a conversation (or at the appropriate resumption point).
- The system shall interpret customer selections and advance the Decision Tree accordingly.
- The system shall re-present the list message with a prompt when the customer sends free text instead of a valid selection.
- The system shall determine whether a given Decision Tree branch results in full resolution or requires escalation.
- The system shall send the automated resolution message to the customer when the Decision Tree resolves the inquiry.
- The system shall flag a conversation as requiring a Human Agent when no further automated resolution is available.
- The system shall receive and store any attachments (images, videos, documents, Voice Notes) sent by the customer, regardless of the conversation's resolution outcome.
- The system shall persist every conversation and its outcome (resolved automatically vs. flagged for handover).

---

## Business Rules

- All conversations in this phase are customer-initiated.
- The Decision Tree is built entirely from FAQs/business scenarios supplied and maintained by the Business Team.
- The Decision Tree always uses list messages (not reply buttons) to support up to 10 options per step.
- Free-text input during Decision Tree navigation always triggers a re-prompt, never automatic interpretation of intent.
- This phase's responsibility ends at the point of resolution or the point of flagging for Human Agent — it does not manage what happens after the flag is raised.
- Attachments must be stored regardless of whether the conversation is resolved automatically or escalated, since downstream systems may need them.

---

## Validation Rules

- An inbound message must be successfully attributed to an existing or new conversation before Decision Tree processing begins.
- A customer selection must match one of the currently presented list options to be processed as a valid selection; anything else is treated as free text.
- An attachment must be successfully received and stored before the conversation can proceed; a failed attachment reception must not silently drop the customer's turn in the conversation.

---

## Process Scenarios

| # | Scenario | Outcome |
|---|---|---|
| 1 | Customer selects a valid option that leads to full resolution | Conversation resolved, automated response sent |
| 2 | Customer selects a valid option that leads to another Decision Tree step | Next list message presented |
| 3 | Customer sends free text at any point in the Decision Tree | List message re-presented with prompt |
| 4 | Customer's issue has no automated resolution path | Conversation flagged for Human Agent |
| 5 | Customer sends an attachment during any step | Attachment received and stored; conversation continues normally |

---

## Exception Scenarios

- Customer sends an unsupported message type not handled by the current Decision Tree step — system should respond with a clarifying prompt rather than failing silently.
- Customer sends multiple messages in rapid succession before the system responds to the first — conversation state must not become inconsistent or process messages out of order.
- Customer sends an attachment that fails to be stored (e.g., corrupted or unsupported format) — the customer's conversation should continue without blocking the flow, and the failure should be logged.
- Customer restarts a conversation after a long gap — the Decision Tree should resume in a sensible state rather than assuming stale context.

---

## Acceptance Criteria

1. **Decision Tree Presentation**
   - Given a customer's first message in a conversation, the Decision Tree list message is presented.
   - Given a customer at any intermediate step, the correct next list message is presented based on their prior selection.

2. **Free-Text Handling**
   - Given the customer sends free text instead of selecting a list option, the system re-presents the list message with a prompt to select an option.

3. **Automated Resolution**
   - Given a Decision Tree path that fully resolves the inquiry, the system sends the final automated response and marks the conversation as resolved.

4. **Escalation Flagging**
   - Given a Decision Tree path with no further automated resolution, the system flags the conversation as requiring a Human Agent and takes no further automated action itself.

5. **Attachment Handling**
   - Given a customer sends an image, video, document, or PDF at any point, the system receives and stores it, regardless of the conversation's resolution path.

6. **Conversation Persistence**
   - Every conversation, including its full message history and outcome, is persisted.

---

## Dependencies

- **Business Team:** must supply and maintain the FAQ/business scenario content that defines the Decision Tree structure.
- **Phase 1.2 (CRM Integration):** consumes the "flagged for Human Agent" outcome produced by this phase; this phase does not depend on Phase 1.2 to function, but its escalation flag has no effect until Phase 1.2 exists.
- **Phase 1.3 (Marketplace Integration):** the Decision Tree may eventually route certain categories (e.g., "Where is my order?") to Marketplace; until Phase 1.3 exists, such categories simply have no automated resolution and will be flagged for Human Agent instead.

---

## Assumptions

- The Business Team will provide FAQ/scenario content in a structured, maintainable format compatible with list-message navigation.
- A category with no defined resolution is, by default, treated as requiring escalation rather than being silently dropped.
- Attachments are stored purely for downstream consumption; no processing, moderation, or content analysis is performed in this phase.

---

## Risks

- **Decision Tree coverage gaps:** if the Business Team's FAQ/scenario content doesn't cover common customer needs, escalation volume may be higher than expected once Phase 1.2 exists.
- **Free-text loops:** customers unfamiliar with list-message interaction may repeatedly send free text, creating a frustrating experience if re-prompting isn't clear enough.
- **Attachment storage growth:** without a retention or size policy, stored attachments could accumulate significantly over time.

---

## Team Responsibilities

| Team | Responsibility |
|---|---|
| Business Team | Defines and maintains FAQ/business scenario content that forms the Decision Tree. |
| Technical Team | Builds and maintains the Integration System's message reception, Decision Tree engine, and attachment storage. |
| Customer Service | Provides input on common customer scenarios to help shape Decision Tree content; not involved in this phase's automated flow itself. |
| QA | Validates Decision Tree navigation, free-text handling, resolution outcomes, and attachment handling against defined scenarios. |