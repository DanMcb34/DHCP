# Check Leases

## Description
This is to reclaim any leases that have expired:
1. Loads [ScopeFile](./ScopeFile.md) and iterates through each subnet, going into the [LeaseFile](./LeaseFile.md)
2. Checks the time on each active lease and deletes any expired leases by just deleting it from Leases.

---
```mermaid
flowchart TD
    Start[["CheckLeases()"]] --> LoadScope[["scopeFile =<br/>GetNetworkFile[ScopeConfig](SCOPEFILENAME)"]]
    
    LoadScope --> LoopScope["_, value := range scopeFile"]
    LoopScope --> LoadLease[["leaseFile =<br/>GetNetworkFile[SpecificScopeConfig](value.LeaseFile)"]]
    LoadLease --> GetLeases["leases := leaseFile.Leases"]
    
    GetLeases --> LoopLeases["hostnum, hostvalue := range leases"]
    LoopLeases --> ParseTime["leaseTime, _ :=<br/>time.Parse(time.RFC3339, hostvalue.LeaseTime)"]
    
    ParseTime --> CheckExp{"if time.Now().Compare(leaseTime) == 1"}
    CheckExp -- yes --> DelLease["delete(leases, hostnum)"]
    DelLease --> LoopLeases
    CheckExp -- no --> LoopLeases
    
    LoopLeases -- "done" --> SaveFile[["leaseFile.Leases = leases<br/>SaveNetworkFile(value.LeaseFile, leaseFile)"]]
    SaveFile --> LoopScope
    
    LoopScope -- "done" --> Return(["return"])
```
---
>[!NOTE]
>Doesn't correct the bitmap!
