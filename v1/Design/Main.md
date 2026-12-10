# Main

## Description
This holds the main loop. Simply puts the packet into the DHCP packet constructor: [DHCPPacket](./DHCPConstructor/DHCPPacket.md). If no packet was detected or after the constructor function has run, the function [CheckLease](./CheckLease.md) runs to clean up any expired leases.

---
```mermaid
flowchart TD
    Start[["Main"]] --> Detect{"packet<br/>detected?"}
    
    Detect -- yes --> Handle["<b>new DHCPPacket(packet)</b><br/><i>Parses raw bytes &amp; builds response</i>"]
    Handle --> Send["Send packet"]
    Send --> Clean[["CheckLease"]]
    
    Detect -- no --> Clean
    Clean --> Detect
```
---
