# Spec Delta

## Purpose

GateMart is a small multivendor marketplace that runs behind NexusGate to demonstrate gateway features with realistic, synthetic traffic.

## ADDED Requirements

### Requirement: Separate admin and vendor panels
The system SHALL provide an admin panel and a vendor panel with separate sign-in, where vendors can manage only their own products and see only orders that contain their products.

#### Scenario: Vendor sees only their own products
- **WHEN** a vendor opens the product list in the vendor panel
- **THEN** only that vendor's products are listed

#### Scenario: Vendor cannot open another vendor's product
- **WHEN** a vendor requests another vendor's product by ID
- **THEN** the request is denied

### Requirement: Vendor API with per-vendor tokens
The system SHALL expose a vendor API authenticated with per-vendor Sanctum tokens whose abilities limit what each token can do.

#### Scenario: Create a product through the API
- **WHEN** a vendor token with the `products:write` ability posts a valid product to the vendor API
- **THEN** the product is created for that vendor and the response is `201`

#### Scenario: Token without the ability
- **WHEN** a vendor token without `products:write` posts a product
- **THEN** the response is `403`

### Requirement: Customer API and simulated checkout
The system SHALL expose public product listing and search, and an authenticated customer API that places orders through a simulated checkout without contacting a payment provider.

#### Scenario: List products without signing in
- **WHEN** a client requests the public product list
- **THEN** the response is `200` with published products only

#### Scenario: Place an order
- **WHEN** an authenticated customer places an order for products in stock
- **THEN** the order is created with status `paid` and no external payment call is made

### Requirement: AI product descriptions
The system SHALL let a vendor generate a product description and tags from the product name, category and optional notes, returning structured output that the vendor reviews before saving.

#### Scenario: Generate a description
- **WHEN** a vendor requests a description for a product draft
- **THEN** the system returns a description and a list of tags, and the product is not changed until the vendor saves

### Requirement: Semantic product search
The system SHALL support searching products by meaning using stored embeddings, in addition to keyword search.

#### Scenario: Search by intent
- **WHEN** a customer searches for "warm clothes for a toddler"
- **THEN** relevant products are returned even if they do not contain those exact words

### Requirement: Shopping assistant
The system SHALL provide a chat assistant that can search products and report the status of the signed-in customer's own orders, and SHALL NOT disclose other customers' orders.

#### Scenario: Ask about an order
- **WHEN** a signed-in customer asks the assistant about one of their orders
- **THEN** the assistant reports that order's status

#### Scenario: Ask about someone else's order
- **WHEN** a customer asks about an order that belongs to another customer
- **THEN** the assistant says it cannot find that order

### Requirement: Configurable AI provider endpoint
The system SHALL read the AI provider and its base URL from configuration, and SHALL run its demo and tests without paid API keys.

#### Scenario: Route AI calls through another endpoint
- **WHEN** the AI provider URL is set to a NexusGate AI gateway address
- **THEN** all AI requests go to that address without code changes

#### Scenario: Run without paid keys
- **WHEN** the demo runs with a local Ollama provider or the test suite runs with faked AI responses
- **THEN** all features work without paid API credentials

### Requirement: Synthetic demo data
The system SHALL provide seeders that create synthetic vendors, products, customers and orders, and SHALL NOT include real personal or business data.

#### Scenario: Seed the demo
- **WHEN** the database seeders run on an empty database
- **THEN** at least three vendors with products, sample customers and sample orders exist
