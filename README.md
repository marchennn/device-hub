# Device Hub Service

A TCP server service for receiving, processing, and distributing telemetry data from GPS/telematics devices on heavy equipment vehicles. Supports **Codec8** and **Codec8 Extended** protocols from Teltonika.

---

## Table of Contents

- [Architecture](#architecture)
- [Data Flow](#data-flow)
- [Directory Structure](#directory-structure)
- [Configuration](#configuration)
- [Running the Service](#running-the-service)
- [Communication Protocol](#communication-protocol)
- [Business Logic](#business-logic)
- [Infrastructure](#infrastructure)

---

## Architecture

```
Device (Teltonika FMB920)
        │  TCP Raw
        ▼
  ┌─────────────┐
  │  TCP Server │  server/tcp.go
  └──────┬──────┘
         │ goroutine per connection
         ▼
  ┌─────────────┐
  │  Controller │  controller/codec.go
  │  (per conn) │
  └──────┬──────┘
         │
         ▼
  ┌─────────────┐
  │   Service   │  service/
  │  - codec    │
  │  - gather   │
  │  - starter  │
  └──────┬──────┘
         │
    ┌────┴────────────────┐
    │                     │
    ▼                     ▼
┌────────┐         ┌────────────┐
│   DB   │         │  RabbitMQ  │
│(pgx/v5)│         │ (amqp091)  │
└────────┘         └────────────┘
    ▲
    │
┌───────┐
│ Redis │  (last state cache)
└───────┘
```

---

## Data Flow

### 1. IMEI Handshake

When a device first connects, it sends its IMEI.

```
Device → Server  : [2 byte length][IMEI string]
Server → Device  : 0x01  (accepted) / 0x00 (rejected)
```

The server performs an IMEI lookup in the database to retrieve the `vehicle_id`. If the IMEI is not registered, the connection is closed.

### 2. Telemetry Data Reception

After the handshake, the device periodically sends data frames.

```
Device → Server  : [Codec8 / Codec8Ext frame]
Server → Device  : [4 bytes] number of received packets (big-endian uint32)
```

Each frame is validated against:
- Preamble `00 00 00 00`
- Data length
- CRC-IBM (CRC-16/IBM)

### 3. Data Processing (`DataGathering`)

Once a frame is received, data is processed asynchronously:

```
DataGathering(vehicleID, payload[])
│
├── Coordinate deduplication (lat+lon+timestamp)
│
├── Based on vehicle type:
│   ├── EXCAVATOR / WHEEL_LOADER / BULLDOZER / GRADER
│   │     → processExcavatorHourMeter()   (odometer = 0)
│   └── Other vehicles (dump truck, etc.)
│         → processVehicleOdometer()      (hourmeter = 0)
│
└── Broadcast to 3 channels (goroutine):
    ├── vehicle.telemetry → raw      (raw data)
    ├── vehicle.telemetry → stream   (concise real-time data)
    └── vehicle.telemetry → storage  (full data for persistence)
```

### 4. Starter Control (On Timeout)

If no data is received for **120 seconds**, the controller attempts to send a starter control command to the device.

```
Server → Device  : Codec12 DIO command (setdigout)
Device → Server  : Codec12 ACK response
```

Up to **5 retries** are attempted. If a valid ACK is received, the status is updated in the database and broadcast to `vehicle1.starter → status_process`.

---

## Directory Structure

```
.
├── main.go                        Entry point
├── config/
│   └── config.go                  Load configuration from .env
├── server/
│   └── tcp.go                     TCP listener, spawns goroutine per connection
├── controller/
│   └── codec.go                   Per-connection read loop, flow orchestration
├── service/
│   ├── codec.go                   IMEI parsing & payload dispatch
│   ├── data_gathering.go          Telemetry calculation & broadcast
│   ├── broadcast.go               Publish to RabbitMQ
│   ├── starter.go                 Starter control logic (Codec12)
│   ├── laststate.go               Odometer last state cache in Redis
│   ├── laststatehour.go           Hourmeter last state cache in Redis
│   ├── prossesodo.go              Odometer calculation from AVL ID 16
│   └── prosseshour.go             Hourmeter calculation for heavy equipment
├── repository/
│   ├── device.go                  Query IMEI → vehicle_id
│   └── vehicle.go                 Query vehicle info, starter, last log
├── model/
│   ├── vehicle.go                 Struct VehicleInfo, LastState, LastStateHour
│   ├── starter.go                 Starter control structs
│   └── telemetry_log.go           Broadcast payload structs
├── connection/
│   └── message_broker.go          RabbitMQ connection + auto-reconnect
├── database/
│   └── db_creds.go                PostgreSQL connection (pgxpool)
├── redist/
│   └── redist_con.go              Redis connection
└── util/
    ├── codec/
    │   ├── model.go               Codec structs & constants
    │   ├── parser.go              Codec8 / Codec8Ext parser
    │   └── control.go             Codec12 builder & parser (starter)
    ├── crc/
    │   └── crcibm.go              CRC-16/IBM implementation
    ├── hourmeter/
    │   └── hourmeter.go           Hourmeter accumulation calculation (seconds)
    ├── logger/
    │   └── log.go                 Custom slog handler (tab-separated)
    └── odometer/
        └── haversine.go           Haversine formula (km)
```

---

## Configuration

Create a `.env` file in the root directory. Example:

```env
SERVER_HOST=0.0.0.0
SERVER_PORT=50001

DATABASE_URL=postgresql://username:password@host:port/database
RABBITMQ_URL=amqp://username:password@host:port/

REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

LEVEL_LOGGER=INFO
```

| Variable | Description |
|---|---|
| `SERVER_HOST` | TCP server bind address |
| `SERVER_PORT` | TCP server port |
| `DATABASE_URL` | PostgreSQL connection string |
| `RABBITMQ_URL` | RabbitMQ connection string (amqp://) |
| `REDIS_HOST` | Redis host |
| `REDIS_PORT` | Redis port |
| `REDIS_PASSWORD` | Redis password (leave empty if none) |
| `REDIS_DB` | Redis database index (default: 0) |
| `LEVEL_LOGGER` | Log level: `DEBUG`, `INFO`, `WARNING`, `ERROR` |

---

## Running the Service

### Build & Run manually

```bash
go build -o device_hub_service .
./device_hub_service
```

### Using PM2

```bash
pm2 start pm2.config.json
pm2 logs device_hub_service
```

---

## Communication Protocol

### Codec8 & Codec8 Extended (Teltonika)

| Field | Description |
|---|---|
| Preamble | `00 00 00 00` (4 bytes) |
| Data Length | Payload length (4 bytes, big-endian) |
| Codec ID | `0x08` = Codec8, `0x8E` = Codec8Ext |
| Record Count | Number of AVL records |
| AVL Records | GPS data + I/O elements |
| CRC | CRC-16/IBM (2 bytes) |

### AVL I/O Element IDs Used

| ID | Type | Description |
|---|---|---|
| `2` | uint8 | Digital Input 2 |
| `9` | uint16 | Fuel sensor ADC (polynomial calibration input) |
| `16` | uint32 | Raw odometer (meters) |
| `21` | uint8 | GSM signal strength (value × 20) |
| `66` | uint16 | External power input (mV) |
| `67` | uint16 | Battery voltage (mV) |
| `239` | uint8 | Ignition / Operate status (1=ON, 0=OFF) |
| `449` | uint64 | Ignition ON counter |

### Codec12 (Starter Control)

Used to send DIO commands to the device.

```
Command : setdigout ?????1  → activate pin  (PROCESS_ON)
          setdigout ?????0  → deactivate pin (PROCESS_OFF)
```

ACK response is valid when `ResponseType == 0x06`.

---

## Business Logic

### Odometer Calculation (Non-Heavy Equipment)

Source: AVL ID `16` (raw odometer in meters from the device).

```
if raw % 1000 == 0  →  odometer = raw / 1000
if raw % 1000 != 0  →  odometer = (raw / 1000) + 1
```

### Hourmeter Calculation (Heavy Equipment)

Applies to vehicle types: `EXCAVATOR`, `WHEEL_LOADER`, `BULLDOZER`, `GRADER`.

Hourmeter is calculated based on **accumulated operating time in seconds**, not from a physical sensor.

**Flow:**

```
currentOperateStatus = AVL[239] == 1

EnsureLastStateHourMeter(vehicleID, dt, currentOperateStatus):
│
├── [OFF]      → save state with OperateStatus=false, return. Hourmeter unchanged.
├── [OFF → ON] → reset baseline timestamp to now, save state with OperateStatus=true.
│                Time elapsed while OFF is NOT counted.
└── [ON → ON]  → return previous state. Caller calculates Δt = now - last timestamp.
                 New HourMeter = last HourMeter + Δt (seconds)
```

**Example:**

| Time | Status | HourMeter |
|---|---|---|
| t=0 | ON | 100 seconds |
| t=60 | OFF | 100 (no increment) |
| t=300 | ON | 100 (OFF→ON transition, baseline reset to t=300) |
| t=360 | ON | 160 (Δt = 60 seconds counted) |

### Fuel Level

Calculated using polynomial calibration coefficients from the database:

```
fuelLevel = Σ ( coefficient[i] × ADC^i )
```

Negative values are clamped to 0. Percentage: `(fuelLevel / fuelTank) × 100`.

### Vehicle Status

| Condition | Status |
|---|---|
| Ignition OFF | `STOPPED` |
| Ignition ON + speed > threshold | `OPERATING` |
| Ignition ON + vehicle type EXCAVATOR | `OPERATING` |
| Ignition ON + speed ≤ threshold | `IDLE` |

Default `speed_minimum_threshold` = 5 km/h if not configured in the database.

---

## Infrastructure

### RabbitMQ — Exchange & Routing Keys

| Exchange | Routing Key | Payload |
|---|---|---|
| `vehicle.telemetry` | `raw` | `DeviceLogRaw` — GPS + raw payload string |
| `vehicle.telemetry` | `stream` | `VehicleTelemetryStreamData` — concise real-time data |
| `vehicle.telemetry` | `storage` | `VehicleTelemetryStorageData` — full data for persistence |
| `vehicle1.starter` | `status_process` | `VehicleStarterUpdate` — starter control status update |

All exchanges are of type `direct`, non-durable, auto-delete. RabbitMQ includes an **auto-reconnect** mechanism with a 5-second retry interval.

### Redis — Key Patterns

| Key | Content |
|---|---|
| `vehicle:last_state:<id>` | JSON `LastState` (lat, lon, timestamp, odometer) |
| `vehicle:last_state_hour:<id>` | JSON `VehicleLastStateHour` (lat, lon, timestamp, hourmeter, operate_status) |

### PostgreSQL — Main Tables

| Table | Purpose |
|---|---|
| `vehicles` | Vehicle records |
| `vehicle_models` | Vehicle types (EXCAVATOR, etc.) |
| `device_identifiers` | IMEI → device mapping |
| `devices` | GPS devices |
| `device_models` | Device model & brand |
| `vehicle_fuel_coefficients` | Fuel calibration coefficients |
| `vehicle_gis_coefficients` | Speed threshold, hourmeter baseline |
| `vehicle_log_aggregates` | Last vehicle log (odometer initialization) |
| `vehicle_starter_controls` | Starter command queue & status |

---

## Log Format

Logs are written to stdout (INFO/DEBUG/WARN) and stderr (ERROR) in the following format:

```
2026-06-02 10:00:00    INFO    tcp server      start server at : 0.0.0.0:50001
2026-06-02 10:00:01    INFO    service codec   device 123456789012345 connected
2026-06-02 10:00:01    INFO    service codec   device 123456789012345 is identified as vehicle 42
```
