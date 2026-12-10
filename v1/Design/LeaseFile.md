# Lease File

## Description
This contains all the information that the DHCP server will need to properly give out IPs.

---
| Field | Value / Structure | Purpose |
| :--- | :--- | :--- |
| **`NetworkID`** | `[NETID]` | Target IPv4 network identifier (matches the filename). |
| **`SubnetMask`** | `[SubnetMask]` | Subnet mask distributed via **DHCP Option 1**. |
| **`PoolStart` / `PoolEnd`** | `[PoolStartIP]` – `[PoolEndID]` | Allocatable IP address range for this scope. |
| **`ExclusionStart` / `ExclusionEnd`** | `[ExclusionStartID]` – `[ExclusionEndID]` | Reserved static IP range excluded from dynamic allocation. |
| **`DefaultGateway`** | `[DefaultGatewayID]` | Router IP distributed to clients via **DHCP Option 3**. |
| **`LeaseLength`** | `[LeaseLength]` | Default lease duration in seconds (**DHCP Option 51**). |
| **`DNS`** | `[DNSID]` | DNS server IP distributed to clients via **DHCP Option 6**. |
| **`bitmap`** | `bitmap` | Bit-array tracking free (`0`) vs. allocated/excluded (`1`) host slots for fast IP assignment. |
| **`Leases`** | `{ "[HostNum]": { "MAC", "LeaseTime" } }` | Nested map keyed by host number, storing the client's hardware address (`CHADDR`) and `[LeaseDate]` expiration timestamp. |

```json
{
  "NetworkID": "192.168.1.0",
  "SubnetMask": "255.255.255.0",
  "PoolStart": "192.168.1.10",
  "PoolEnd": "192.168.1.250",
  "ExclusionStart": "192.168.1.1",
  "ExclusionEnd": "192.168.1.9",
  "DefaultGateway": "192.168.1.1",
  "LeaseLength": 86400,
  "DNS": "1.1.1.1",
  "bitmap": "11111111110000...",
  "Leases": {
    "10": {
      "MAC": "AA:BB:CC:DD:EE:FF",
      "LeaseTime": "2026-12-11T13:50:00Z"
    }
  }
}
```
