# DHCP Option 50

## Description
Extracts the 4 byte requested IPv4 address, saving it in YIADDR which will later be read by [SaveIP](./SaveIp.md).

---
```mermaid
flowchart TD
    Start[["50<br/>input []byte"]] --> SetYIADDR["p.yiaddr = input"]
```
---
