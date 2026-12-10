# Reject IP

## Description
Used when a client rejects our IP request using a DHCPDECLINE. This can be for a number of reasons but normally caused by the client getting a response from their gratuitous ARP (an ARP to inform the local network of their new found IP). This script will do 2 things:

1. Find the XID in [LeaseTemp](../LeaseTemp.md) and delete the record. But saves the IP for further checks.
2. Writes a placeholder lease in [LeasePool](../LeasePool.md) this places an empty MAC (0) with a 15 minute expiration timer

---
```mermaid
flowchart TD
    Start[["RejectIP"]] --> LoadTemp[["tempFile =<br/>GetNetworkFile(TEMPFILENAME)"]]
    LoadTemp --> GetXID["strxid = string version<br/>of p.xid"]
    GetXID --> FindSub[["xidfail, subnetFileName =<br/>GetLeaserFile(tempFile[strxid])"]]
    FindSub --> LoadSub[["subnetFile =<br/>GetNetworkFile(subnetFileName)"]]
    
    LoadSub --> GetLeases["leases =<br/>subnetFile['Leases']<br/>(string:any)"]
    GetLeases --> BuildQuarantine["leaseData = {<br/>'MAC' : 0<br/>'LeaseTime':<br/>GetExpiration(15mins)"]
    BuildQuarantine --> CalcHost["Calculate hostnum<br/>from ip in xid and<br/>poolstart"]
    
    CalcHost --> AddLease["add leaseData to<br/>leases[hostnum]<br/>and leases to<br/>subnetFile"]
    AddLease --> SaveSub[["SaveNetworkFile(subnetFileName,<br/>subnetFile)"]]
    SaveSub --> DelTemp["delete strxid from<br/>tempFile"]
    DelTemp --> SaveTemp[["SaveNetworkFile(TEMPFILENAME,<br/>tempFile)"]]
    SaveTemp --> Done(["Done"])
```
---
>[!NOTE]
>This should be logged! DHCP is in charge of all IPs so it should setup the IPS for intervention!
