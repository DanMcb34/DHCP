# Release IP

## Description 
This handles the DHCPREALSE packets when a client wants to give up its IPv4
1. Looks for the IP in the scope file by using yiaddr in [GetLeaseFile](../GetLeaseFile.md) and finds the [LeaseFile](../LeaseFile.md). It finds the host number by doing `hostnum = yiaddr - PoolStart`
2. Before any deletion, it checks that the client's MAC is the same as the one on the lease
3. If safe, it deletes the lease and flips the bitmap in the correct space.

---
```mermaid
flowchart TD
    Start[["(p *DHCPPacket) ReleaseIP()"]] --> GetFile[["filefound, leaseFileName =<br/>GetLeaseFile(BigEndian.Uint32(p.yiaddr))"]]
    GetFile --> CheckFile{"if filefound"}
    
    CheckFile -- no --> Return(["return"])
    
    CheckFile -- yes --> LoadScope[["leaseFile =<br/>GetNetworkFile[SpecificScopeConfig](leaseFileName)"]]
    LoadScope --> CalcHost["leases = leaseFile.Leases<br/>hostnum = Uint32(p.yiaddr) - leaseFile.PoolStart<br/>ip = leases[strconv.FormatUint(hostnum, 10)]<br/>clientmac = hex.EncodeToString(p.chaddr)"]
    
    CalcHost --> CheckMAC{"if ip.MAC ==<br/>clientmac"}
    CheckMAC -- no --> Return
    
    CheckMAC -- yes --> UpdateState["delete(leases, strconv.FormatUint(hostnum, 10))<br/>bitmapbytes := []byte(leaseFile.Bitmap)<br/>bitmapbytes[hostnum] = '0'<br/>leaseFile.Bitmap = string(bitmapbytes)<br/>leaseFile.Leases = leases"]
    
    UpdateState --> SaveFile[["SaveNetworkFile(leaseFileName, leaseFile)"]]
    SaveFile --> NoSend["p.send = false"]
    NoSend --> Return
```
---
>[!NOTE]
>If the client spoofs the MAC, then it will be able to remove any IP it wants.
