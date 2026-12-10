# Save IP

## Description
This handles DHCPREQUESTS packets across 2 scenarios:

1. Confirms a new DHCP offer by looking it up in the [LeaseTemp](../LeaseTemp.md). This is done by looking at the client's requested XID. After, it calculates the host number by looking at the Pool Start offset in [LeasePool](../LeasePool.md) and saves it in both Leases and the bitmap and finally removes it from [LeaseTemp](../LeaseTemp.md)

2. Renews an IP or static IP. This checks leases in [LeasePool](../LeasePool.md), if the slot is unclaimed it commits the lease. Otherwise it checks the MAC address to the client's MAC, returning a DHCPACK or DHCPNACK if its renewed or not. 
---
```mermaid
flowchart TD
    subgraph SaveIPGroup [" "]
        Start[["SaveIP"]] --> LoadTemp[["tempFile =<br/>GetNetworkFile(TEMPFILENAME)"]]
        LoadTemp --> GetXID["strxid = string version<br/>of p.xid"]
        GetXID --> CheckTemp[["xidfail, subnetFileName =<br/>GetLeaserFile(tempFile[strxid])"]]
        CheckTemp --> IsXID{"if xidfail"}
        
        %% Right Branch: Provisional Offer Found in temp.json
        IsXID -- yes --> LoadSubR[["subnetFile =<br/>GetNetworkFile(subnetFileName)"]]
        LoadSubR --> GetLeasesR["leases =<br/>subnetFile['Leases']<br/>(string:any)"]
        GetLeasesR --> BuildDataR["leaseData = {<br/>'MAC' : int(p.chaddr)<br/>'LeaseTime': GetExpiration(subnetFile['LeaseLength'])"]
        BuildDataR --> CalcHostR["Calculate hostnum<br/>from ip in xid and<br/>poolstart"]
        CalcHostR --> AddLeaseR["add leaseData to<br/>leases[hostnum]<br/>and leases to<br/>subnetFile"]
        AddLeaseR --> SaveSubR[["SaveNetworkFile(subnetFileName,<br/>subnetFile)"]]
        SaveSubR --> DelTemp["delete strxid from<br/>tempFile"]
        DelTemp --> SaveTemp[["SaveNetworkFile(TEMPFILENAME,<br/>tempFile)"]]
        SaveTemp --> Done(["Done"])
        
        %% Left Branch: Direct Renewal / Existing IP via p.yiaddr
        IsXID -- no --> FindSubL[["_, subnetFileName =<br/>GetLeaseFileName(p.yiaddr)"]]
        FindSubL --> LoadSubL[["subnetFile =<br/>GetNetworkFile(subnetFileName)"]]
        LoadSubL --> GetLeasesL["leases =<br/>subnetFile['Leases']"]
        GetLeasesL --> CalcHostL["create hostnum from<br/>yiaddr and pool start<br/>put clientmac into a<br/>uint64 var"]
        CalcHostL --> CheckNil{"if<br/>leases[hostnum] == nil"}
        
        %% Unclaimed IP Path
        CheckNil -- yes --> BuildDataL["leaseData = {<br/>'MAC' : int(p.chaddr)<br/>'LeaseTime': GetExpiration(subnetFile['LeaseLength'])"]
        BuildDataL --> CalcHostL2["Calculate hostnum<br/>from ip in xid and<br/>poolstart"]
        CalcHostL2 --> AddLeaseL["add leaseData to<br/>leases[hostnum] and leases to<br/>subnetFile"]
        AddLeaseL --> SaveSubL[["SaveNetworkFile(subnetFileName,<br/>subnetFile)"]]
        SaveSubL --> Done
        
        %% Existing Lease Ownership Verification Path
        CheckNil -- no --> GetSpec["specificLease =<br/>leases[hostnum]"]
        GetSpec --> CheckMAC1{"if<br/>specificLease['MAC'] ==<br/>clientmac"}
        
        CheckMAC1 -- yes --> SendACK["DHCPACK"]
        SendACK --> Done
        
        CheckMAC1 -- no --> CheckMAC2{"if<br/>specificLease['MAC'] !=<br/>clientmac"}
        CheckMAC2 -- yes --> SendNACK["DHCPNACK"]
        SendNACK --> Done
        CheckMAC2 -- no --> Done
    end

    style SaveIPGroup fill:transparent,stroke:#8957e5,stroke-width:2px
```
---
>[!NOTE]
>If a client just asks for an IP. It will be given if its free. This could be used to fill up the subnet pool if not checked. Furthermore it can be used for host discovery.
