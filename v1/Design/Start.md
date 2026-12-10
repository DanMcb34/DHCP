# Start

## Description
Sets up the constant and global variables. These should NEVER change and are stated in RFC. Also loads the [scope file](./ScopeFile.md). This file is a way of identifying the NID the IP is requesting. It contains the NID and the subnet mask and the location of the Lease file. After the setup is complete it calls [Main](./Main.md).

---
```mermaid
flowchart TD
    Start(["Start()"]) --> Print[/"Print:<br/>Starting DHCP"/]
    Print --> LoadScope["scopejson =<br/>file.open('scope.json')"]
    
    LoadScope --> Constants["<b>hardcoded values:</b><br/>OPVALUE1, OPVALUE2<br/>HTYPELEN, HLEN, HOPLEN<br/>XIDLEN, SECLEN, FLAGSLEN<br/>CIADDRLEN, YIADDRLEN, SIADDRLEN, GIADDRLEN<br/>CHADDRLEN, SNAMELEN, BNAMELEN<br/>mcookie, MCOOKIELEN<br/>optionsDictionary<br/>messagetypeDictionary"]
    
    Constants --> Sockets["Open Ports 67 and 68<br/>and prepare listener<br/>and sender"]
    Sockets --> Main[["Main"]]
```
---
