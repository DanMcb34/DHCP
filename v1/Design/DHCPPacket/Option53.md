# DHCP Option 53

## Description
Extracts the single byte (DHCP Message Type) from the packet. Then places it in p.messagetype so the [Constructor](./Constructor.md) can know what to do with the entire packet.

---
```mermaid
flowchart TD
    Start[["53<br/>input []byte"]] --> SetType["p.messagetype = input[0]"]
```
---
