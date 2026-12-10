# DHCP Packet Object class

## Description
Has the constructor [DHCPPacket](./Constructor) to place the values. The constructor will then make a decision based on what the packet needs. Having the different options be self contained lets me do them in any order without expecting a result from the function. 

## Header and Option Meaning


| Category | Code / Field | Constant / ID | Length | Role in DHCP Server |
| :--- | :--- | :--- | :---: | :--- |
| **Header** | **`OP`** | `OPLEN` (`OPVALUE1`/`2`) | 1B | `1` (`BOOTREQUEST`) from client; flipped to `2` (`BOOTREPLY`) in server response. |
| **Header** | **`HTYPE`** | `HTYPELEN` | 1B | Hardware type (`1` = Ethernet). |
| **Header** | **`HLEN`** | `HLENLEN` | 1B | Hardware address length (`6` bytes for MAC). |
| **Header** | **`HOPS`** | `HOPLEN` | 1B | Relay hop count which is incremented by the DHCP Relays |
| **Header** | **`XID`** | `XIDLEN` | 4B | Client Transaction ID echoed back to match requests with replies and will be used to store the temporary IPs in Offer requests. |
| **Header** | **`SECS`** | `SECLEN` | 2B | Seconds elapsed since client began IP acquisition/renewal. |
| **Header** | **`FLAGS`** | `FLAGSLEN` | 2B | Broadcast flag (`0x8000`) telling server whether to broadcast reply. |
| **Header** | **`CIADDR`** | `CIADDRLEN` | 4B | Client IP address, will be nothing at the start but the server populates it depending on the request. |
| **Header** | **`YIADDR`** | `YIADDRLEN` | 4B | "Your" IP address—filled by server with the offered/assigned client IP. |
| **Header** | **`SIADDR`** | `SIADDRLEN` | 4B | Next bootstrap server IP. I ignore this for now. |
| **Header** | **`GIADDR`** | `GIADDRLEN` | 4B | IP that the relay agent used. Currently not implemented |
| **Header** | **`CHADDR`** | `CHADDRLEN` | 16B | Client MAC address. |
| **Header** | **`SNAME`** | `SNAMELEN` | 64B | Optional server hostname string. Not used.|
| **Header** | **`BNAME`** | `BNAMELEN` | 128B | Optional boot file path. Not used. |
| **Header** | **`Magic Cookie`** | `MCOOKIELEN` (`mcookie`) | 4B | Fixed `0x63825363` marker signaling RFC 2132 DHCP options begin. |
| **Option** | **Subnet Mask** | Option `1` | 4B | Delivers `SubnetMask` from `[NETID].json`. |
| **Option** | **Router / Gateway** | Option `3` | 4B | Delivers `DefaultGateway` from `[NETID].json`. |
| **Option** | **DNS Server** | Option `6` | 4B+ | Delivers `DNS` server IP from `[NETID].json`. |
| **Option** | **Requested IP** | Option `50` | 4B | Parsed by `Option50()` when client requests a specific IP. |
| **Option** | **IP Lease Time** | Option `51` | 4B | Delivers `LeaseLength` (seconds) from `[NETID].json`. |
| **Option** | **Message Type** | Option `53` | 1B | Parsed by `Option53()` to set `this.messagetype` for DORA routing. |
| **Option** | **Server Identifier** | Option `54` | 4B | Identifies your DHCP server's IP address to clients. |
| **Option** | **Parameter Request List** | Option `55` | Var | Parsed by `Option55()` into `requestlist` (options requested by client). |
| **Option** | **End Option** | Option `255` (`0xFF`) | 1B | Signals the end of the options |
| **Message** | **`DHCPDISCOVER`** | Type `1` | — | Client broadcasts for server → triggers `Standard IP` (`DHCPOFFER`). |
| **Message** | **`DHCPOFFER`** | Type `2` | — | Server offers available IP (`YIADDR`) and lease parameters. |
| **Message** | **`DHCPREQUEST`** | Type `3` | — | Client accepts offer / renews lease → triggers `Save IP` (`DHCPACK`). |
| **Message** | **`DHCPDECLINE`** | Type `4` | — | Client reports IP conflict → triggers `Reject`. |
| **Message** | **`DHCPACK`** | Type `5` | — | Server confirms IP lease and configuration options. |
| **Message** | **`DHCPNAK`** | Type `6` | — | Server rejects invalid or unavailable IP request. |
| **Message** | **`DHCPRELEASE`** | Type `7` | — | Client releases IP early → triggers `Release Ip`. |
| **Message** | **`DHCPINFORM`** | Type `8` | — | Static-IP client requests local options → triggers `Inform`. |


---
```mermaid
classDiagram
    class DHCPPacket {
        +byte[] xid
        +int giaddr
        +byte[] response
        +int[] requestlist
        +byte[] yiaddr
        +byte messagetype
        +int write_value
        +byte[] chaddr
        +DHCPPacket(byte[] packet)
        +Option53()
        +Option50()
        +Option55()
        +StandardIP()
        +CreateOfferPacket()
        +SaveIP()
        +RejectIP()
    }
```
---
