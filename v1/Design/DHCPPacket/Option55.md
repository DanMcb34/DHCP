# DHCP Option 55

## Description
This is to determine what options the packet is requesting to learn about its [LeasePool](../LeasePool.md). This is done by saving the requests in p.requestlist so that later the function [CreateOfferPacket](./CreateOfferPacket.md) knows which network parameter to give.


---
```mermaid
flowchart TD
    Start[["55<br/>input []byte"]] --> InitList["intlist = integer list with<br/>length(input)"]
    InitList --> LoopSetup["i = 0 -> length(input)<br/>v = input[i]"]
    LoopSetup --> CastInt["intlist[i] = int(v)"]
    CastInt --> CheckEnd{"i ++<br/>i > length(input)?"}
    CheckEnd -- no --> CastInt
    CheckEnd -- yes --> SaveList["p.requestlist = intlist"]
```
---
