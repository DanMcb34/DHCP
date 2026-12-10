# Create DHCP Offer Packet

## Description
Mandatory adjustments to the response packet to make it a DHCPOFFER packet. This will give send a valid IP to the client, allowing the client to choose to accept or not.

Appends Options: 52 -> States that this packet is a DHCP message type 2 (DHCPOFFER), 51 -> States the Lease length, 54 -> States the DHCP IP address, 55 -> Maps the clients requested details (Subnet mask, default gateway etc)


---
```mermaid
flowchart TD
    Start[["CreateOfferPacket<br/>leaseFile map[string]any"]] --> Opt53[["option = CreateOption(byte(53),<br/>[]byte{2})"]]
    Opt53 --> Copy53["copy to<br/>p.response[write_value:len(option)], option<br/>p.write_value += len(option)"]
    
    Copy53 --> Prep51["leaseTime = lease from<br/>leaseFile<br/>leaseByte = 4 length byte[]<br/>put leaseTime in byte format<br/>into leaseByte"]
    Prep51 --> Opt51[["option =<br/>CreateOption(byte(51), leaseByte)"]]
    Opt51 --> Copy51["copy to<br/>p.response[write_value:len(option)], option<br/>p.write_value += len(option)"]
    
    Copy51 --> Prep54["dhcpByte -> 4 long byte array<br/>convert dhcpip const to<br/>binary and put in dhcpByte"]
    Prep54 --> Opt54[["option =<br/>CreateOption(byte(54), dhcpByte)"]]
    Opt54 --> Copy54["copy to<br/>p.response[write_value:len(option)], option<br/>p.write_value += len(option)"]
    
    Copy54 --> MapDict["create dictionary that maps<br/>1 -> 'SubnetMask'<br/>3 -> 'DefaultGateway'<br/>6 -> 'DNS'"]
    MapDict --> LoopInit["loop with i = 0 until i is bigger<br/>than p.requestlist"]
    
    LoopInit --> PrepReq["tempByte -> temp 4 byte long<br/>array<br/>put leaseFile[dict[p.requestlist[i]]]<br/>into byte form and slap it into<br/>tempByte"]
    PrepReq --> OptReq[["option =<br/>CreateOption(byte(requestlist[i]), tempByte)"]]
    OptReq --> CopyReq["copy to<br/>p.response[write_value:len(option)], option<br/>p.write_value += len(option)"]
    
    CopyReq -- "i++" --> PrepReq
    CopyReq -- "done" --> Done(["Done"])
```
---
>[!NOTE]
>Never appends a time limit to the temporary IPs, so potentially could fill the entire subnet with DHCPDISCOVER requests and ruin the subnet.
