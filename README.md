# go-grpc

An Order Management System (OMS) built with **Go**, exposing its order
operations through a **gRPC service layer** and an **HTTP layer**.

The project uses Protocol Buffers to define the order-service contract.
The gRPC API provides the service interface, while the HTTP layer
provides an HTTP-facing entry point to the system.

> **Project status:** This README documents the API contract supplied
> with the project. Add the actual run commands, HTTP routes, storage
> details, and configuration values as those parts of the implementation
> are finalized.

## Overview

The initial OMS scope covers:

- Creating an order.
- Retrieving orders for a customer.
- Exposing order functionality through gRPC and HTTP layers.

## Architecture

```text
                  Client
                    |
          +---------+---------+
          |                   |
       HTTP API            gRPC API
          |                   |
          +---------+---------+
                    |
              Order Service
                    |
             Order Management
                    |
          (Persistence layer,
           when implemented)
```

- **HTTP layer:** HTTP-facing interface for clients.
- **gRPC layer:** RPC interface defined using Protocol Buffers.
- **Order service:** Contains the order operations shared by the
  transport layers.
- **Persistence:** The storage implementation is project-specific and
  is not defined in the current protobuf contract.

## gRPC API

The service is defined in the Protocol Buffers contract.

### Service: `OrderService`

---

RPC Request Response Purpose

---

`CreateOrder` `CreateOrderRequest` `CreateOrderResponse` Creates an order.

`GetOrders` `GetOrdersRequest` `GetOrderResponse` Retrieves orders
for a customer.
----------------------------------------------------------------------------------

### Messages

#### `Order`

Field Type Field number Description

---

`OrderID` `int32` 1 Order identifier.
`CustomerID` `int32` 2 Customer identifier.
`ProductID` `int32` 3 Product identifier.
`Quantity` `int32` 4 Number of units ordered.

#### `CreateOrderRequest`

Field Type Field number Description

---

`customerID` `int32` 1 Customer placing the order.
`productID` `int32` 2 Product being ordered.
`quantity` `int32` 3 Requested quantity.

#### `CreateOrderResponse`

Field Type Field number Description

---

`status` `string` 1 Result status returned by the service.

#### `GetOrdersRequest`

---

Field Type Field number Description

---

`customerID` `int32` 1 Customer whose
orders should be
retrieved.

---

#### `GetOrderResponse`

---

Field Type Field number Description

---

`orders` `repeated Order` 1 Orders returned
for the
requested
customer.

---

## Protocol Buffers

The service contract uses `proto3` syntax and declares the Go package
as:

```protobuf
option go_package = "github.com/prajat/common/orders";
```

The `.proto` file is the source of truth for the gRPC service and
message definitions. Generate Go protobuf and gRPC code from that file
using the versions of `protoc` and the Go plugins configured by the
project.

## HTTP API

The project also includes an HTTP layer. Document the implemented routes
here as they become available.

Method Route Description

---

--- --- Add the implemented HTTP endpoint(s).

If the HTTP layer translates HTTP requests into calls to `OrderService`,
document the request and response formats, status codes, and any error
mapping for each route.

## Getting started

### Prerequisites

- Go (use the version specified by the project, if present).
- Protocol Buffers compiler (`protoc`).
- Go protobuf plugins required to generate the service code.

### Clone the repository

```bash
git clone <repository-url>
cd go-grpc
```

### Install dependencies

```bash
go mod download
```

### Generate protobuf code

Run the generation command configured by the project. A typical command
for Go protobuf and gRPC output is:

```bash
protoc \
  --go_out=. \
  --go-grpc_out=. \
  path/to/orders.proto
```

Replace `path/to/orders.proto` with the actual path to the project's
`.proto` file. Ensure the output paths and `go_package` option match the
repository layout.

### Run the application

Add the project's actual entry point and startup command here. For
example, if the application has a Go main package:

```bash
go run ./path/to/main
```

The HTTP and gRPC listening addresses/ports depend on the application
configuration.

## Example gRPC requests

The following are illustrative Protocol Buffers text-format payloads;
use the generated client or `grpcurl` with the actual server address and
package/service reflection or proto definitions.

Create an order:

```text
customerID: 101
productID: 501
quantity: 2
```

Get a customer's orders:

```text
customerID: 101
```

## Development notes

- Keep the protobuf contract and generated Go code in sync.
- Keep order-business logic in the service layer rather than
  duplicating it across HTTP and gRPC handlers.
- Validate incoming identifiers and quantities at the service
  boundary.
- Define consistent error handling for both transports.
- Add tests for service logic and for each transport layer.

## Roadmap

- [ ] Document the HTTP routes and payloads.
- [ ] Document application configuration and server ports.
- [ ] Add persistence/storage documentation.
- [ ] Add exact protobuf generation and application startup commands.
- [ ] Add examples for successful and failed API requests.
- [ ] Add test and build instructions.
