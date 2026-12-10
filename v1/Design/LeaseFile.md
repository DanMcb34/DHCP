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
 "NetworkID": 3232235776,
 "SubnetMask": 4294967040,
 "PoolStart": 3232235777,
 "PoolEnd": 3232235786,
 "ExclusionStart": 3232235786,
 "ExclusionEnd": 3232235791,
 "DefaultGateway": 3232236030,
 "LeaseLength": 86400,
 "DNS": 84215045,
 "bitmap": "1100000001",
 "Leases": {
  "0": {
   "MAC": "",
   "LeaseTime": "*"
  },
  "1": {
   "MAC": "",
   "LeaseTime": "static"
  },
  "10": {
   "MAC": "",
   "LeaseTime": "*"
  }
 }
}
```
