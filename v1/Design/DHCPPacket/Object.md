# DHCP Packet Object class

Has the constructor [DHCPPacket](./Constructor) to place the values. The constructor will then make a decision based on what the packet needs. Having the different options be self contained lets me do them in any order without expecting a result from the function.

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
