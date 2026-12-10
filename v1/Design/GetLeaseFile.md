# Get Lease File

## Description
Resolves which subnet lease belongs to the DHCP relay. This is important as relays will be on all different subnets so its important to know which is which and give the client the proper IP.

1. Loads the [ScopeFile](./ScopeFile.md) and safely validates that the structure is correct.
2. Computes the relay IP with the subnet mask and checks if it matches the current NID, if not it moves onto the next
3. Once matches then we have found what subnet the client belongs to returns the correct [LeaseFile](./LeaseFile.md)

---
```mermaid
flowchart TD
    Start[["GetLeaseFile<br/>ip int"]] --> Init["filefound = false<br/>leaseFileName = ''"]
    Init --> LoadScope[["scopeJson =<br/>GetNetworkFile('scope.json')"]]
    
    LoadScope --> IterScope["key, value =<br/>scopeJson"]
    IterScope --> CheckMap{"if scopeData =<br/>value.(map[string]any)<br/>-> arrived ok"}
    
    CheckMap -- no --> IterScope
    CheckMap -- yes --> CheckSub{"if scopesub =<br/>scopeData['SubnetMask'].(int)<br/>-> arrived ok"}
    
    CheckSub -- no --> IterScope
    CheckSub -- yes --> GetNetID["netid convert to<br/>string(key)"]
    
    GetNetID --> BitwiseMatch{"if netid ==<br/>(scopesub binop(and) ip)"}
    BitwiseMatch -- no --> IterScope
    BitwiseMatch -- yes --> CheckFileStr{"if data =<br/>scopeData['LeaseFile'].(string)<br/>has been found"}
    
    CheckFileStr -- no --> IterScope
    CheckFileStr -- yes --> SetFound["filefound = true<br/>leaseFileName = data"]
    
    SetFound --> Return(["Return filefound,<br/>leaseFileName"])
    IterScope -- "done" --> Return
```
---
>[!NOTE]
>A very broad network ID will match the relay IP and so the IP may be completely wrong.
