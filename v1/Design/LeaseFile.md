# Lease File

## Description
This contains all the information that the DHCP server will need to properly give out IPs. Despite defining the subnet mask we still need the Pool Start and Pool end. This is for very small subnets (/30) that only routers will use. In that case we would want to use the entire range. Furthermore, we have a single exclusion range. This allows us to take a single chunk out of the pool, protecting a range of static IPs. The default gateway and DNS are used to help setup the requester with the correct details. Lease Length states how long the IP lease will be considered valid for. Then each Lease is stored in the Leases. This is kept track of by using the host number. Each holds the client's MAC address and the expiration timestamp

---
| Field | Value / Structure | Purpose |
| :--- | :--- | :--- |
| **`NetworkID`** | `[NETID]` | Network ID for the subnet in decimal |
| **`SubnetMask`** | `[SubnetMask]` | Subnet mask in decimal |
| **`PoolStart` / `PoolEnd`** | `[PoolStartIP]` – `[PoolEndID]` | States where IPs can be taken from |
| **`ExclusionStart` / `ExclusionEnd`** | `[ExclusionStartID]` – `[ExclusionEndID]` | Allows for a cut inside the pool for any exclusions |
| **`DefaultGateway`** | `[DefaultGatewayID]` | Router IP that all packets in this subnet will go to to leave this subnet |
| **`LeaseLength`** | `[LeaseLength]` | Length of the lease |
| **`DNS`** | `[DNSID]` | DNS for the subnet |
| **`bitmap`** | `bitmap` | Bit array of all the possible leases in the subnet. 1 for taken/not useable and 0 for free |
| **`Leases`** | `{ "[HostNum]": { "MAC", "LeaseTime" } }` | Nested map keyed by host number, storing the client's hardware address and `[LeaseDate]` expiration timestamp. |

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
