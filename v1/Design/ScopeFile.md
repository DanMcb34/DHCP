# Scope File

## Description
JSON file that holds the NID and maps the NID to the subnet mask and location of the [Lease File](./LeaseFile.md).

---
```
json
{
  "NID in decimal": {
    "location": "FILE LOCATION",
    "subnet": "Subnet mask in decimal"
  }
  "3232235776": {
    "location": "./leases/3232235776.json",
    "subnet": "4294967040"
  }
}
```

>[!NOTE]
>Having the NID be the key and also the file name means that having 2 subnets with the same NID but different subnet masks won't work.
