# Standard IP

## Description
This handles incoming DHCPDISCOVER requests by selecting an available IPV4 from the client's requested subnet pool and preparing the DHCP offer reply.

I determine the subnet pool by looking at the relay agent IP. This will make it impossible for the client to get the wrong subnet pool. I load the matching subnet's lease database using the [LeasePool](../LeaseFile.md) file. I also load the [LeaseTemp](../LeaseTemp.md) file.

I iterate through the subnet's bitmap to find the first unallocated host number. Ensuring it doesn't fall inside the exclusion zone. And also checking the [LeaseTemp](../LeaseTemp.md) file to ensure this IP hasn't already been lent before.

Once confirmed I reserve it by adding a entry to the [LeaseTemp](../LeaseTemp.md) using the XID and the selected IP.

Finally, I prepare the response packet by appending the IP to YIADDR field and calls [CreateOfferPacket](./CreateOfferPacket.md)

---
```mermaid
flowchart TD
    Start[["StandardIP"]] --> GetFile[["filefound, leaseFileName =<br/>GetLeaseFile(p.giaddr)"]]
    GetFile --> CheckFile{"if filefound"}
    
    CheckFile -- no --> Return(["return"])
    
    CheckFile -- yes --> LoadLease[["leaseFile =<br/>GetNetworkFile(leaseFileName)"]]
    LoadLease --> LoadTemp[["tempJson =<br/>GetNetworkFile('temp.json')"]]
    LoadTemp --> InitVars["bitmap = leaseFile['bitmap'].([]byte)<br/>NID = leaseFile['NetworkID'].(int)<br/>ip = 0"]
    
    InitVars --> LoopInit["index = 0 and index &lt; len(bitmap)"]
    LoopInit --> CheckBit{"if bitmap[index] == 0 and<br/>leaseFile['ExclusionStart'].(int) &gt; NID + index &amp;&amp;<br/>leaseFile['ExclusionEnd'].(int) &lt; NID + index"}
    
    CheckBit -- no --> IncIndex["index++"]
    IncIndex --> LoopInit
    
    CheckBit -- yes --> SetIP["ip = NID + index"]
    SetIP --> IterTemp["_, value = tempJson"]
    IterTemp --> CheckTemp{"if value ==<br/>NID + index"}
    
    CheckTemp -- no --> IterTemp
    CheckTemp -- yes --> IncIndex
    
    IterTemp -- "done" --> CheckFound1{"if ip != 0"}
    CheckFound1 -- no --> IncIndex
    CheckFound1 -- yes --> CheckFound2{"if ip != 0"}
    
    CheckFound2 -- no --> ErrNoIP["error cannot find ip"]
    ErrNoIP --> Return
    
    CheckFound2 -- yes --> SaveTemp["tempJson[string(p.xid)] = ip"]
    SaveTemp --> WriteTemp[["SaveNetworkFile('temp.json', tempJson)"]]
    WriteTemp --> WriteYIADDR["p.response[16] = p.xid[0]<br/>p.response[17] = p.xid[1]<br/>p.response[18] = p.xid[2]<br/>p.response[19] = p.xid[3]"]
    WriteYIADDR --> Offer[["CreateOfferPacket"]]
    Offer --> Return
```
---
