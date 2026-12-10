# Lease Temp file

## Description
Maps active client requests using XID to their IP

---
| Key / Value | Type | Example | Purpose |
| :--- | :---: | :--- | :--- |
| **`[xid]` (Key)** | `string` | `"9a4f21c8"` | Client's 4-byte Transaction ID (`p.xid`) serialized as a string key for **O(1)** lookup. |
| **`[ip]` (Value)** | `int` (`uint32`) | `3232235786` | Provisionally reserved IPv4 address in integer form (`3232235786` = `192.168.1.10`), deleted once confirmed in `SaveIP` or quarantined in `RejectIP`. |

**Example `temp.json`:**
```json
{
  "9a4f21c8": 3232235786,
  "3b80e412": 3232235787,
  "f1029d7a": 3232235791
}
```
---
