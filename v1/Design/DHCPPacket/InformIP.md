# InformIP

## Description
This handles the DHCPINFORM packets which are sent by hosts with static IPs.
1. Uses [GetLeaseFile](../GetLeaseFile.md) with the YIADDR instead of a relay agent. This determines the [LeaseFile](../LeaseFile.md)
2. Verifies that the client's IP is a legit lease. By: Matching the MAC with the one stated or the IP falls in the exclusion zone
3. If the request is bad, it drops it silently. If not it sends a DHCPACK back to them

---
```mermaid
flowchart TD
    Start[["(p *DHCPPacket) InformIP()"]] --> GetFile[["filefound, leaseFileName =<br/>GetLeaseFile(BigEndian.Uint32(p.yiaddr))"]]
    GetFile --> CheckFile{"if filefound"}
    
    CheckFile -- no --> Return(["return"])
    
    CheckFile -- yes --> LoadScope[["leaseFile =<br/>GetNetworkFile[SpecificScopeConfig](leaseFileName)"]]
    LoadScope --> CalcHost["leases = leaseFile.Leases<br/>hostnum = Uint32(p.yiaddr) - leaseFile.PoolStart"]
    
    CalcHost --> CheckExists{"ip, exists :=<br/>leases[strconv.FormatUint(hostnum, 10)]<br/>if exists?"}
    
    %% Branch 1: IP exists in Leases -> verify MAC ownership
    CheckExists -- yes --> CheckMAC["clientmac = hex.EncodeToString(p.chaddr)"]
    CheckMAC --> MatchMAC{"if ip.MAC ==<br/>clientmac"}
    MatchMAC -- yes --> Grant1[["p.CreateOfferPacket(leaseFile, 5, true)"]]
    MatchMAC -- no --> Deny1["p.send = false"]
    
    %% Branch 2: Not in Leases -> check if inside Static Exclusion Range
    CheckExists -- no --> CheckExcl{"if (PoolStart + hostnum) >= ExclusionStart<br/>&amp;&amp; (PoolStart + hostnum) <= ExclusionEnd"}
    CheckExcl -- yes --> Grant2[["p.CreateOfferPacket(leaseFile, 5, true)"]]
    CheckExcl -- no --> Deny2["p.send = false"]
    
    Grant1 --> Return
    Deny1 --> Return
    Grant2 --> Return
    Deny2 --> Return
```
---
>[!NOTE]
>Well if the client can guess the exclusion zone. It can get a free static IP permanently.
