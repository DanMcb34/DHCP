# Description

### Introduction
This is my first ever attempt in handling any packets ever. So I was naturally very hesitant to start reading raw packets right from a socket. So I started slow with some constant packets that I needed to properly manipulate as if I was a DHCP server. I did this whilst studying for Comptia Network+. My goal was to take what I'm learning and use it! With the eventual dream of having my own home lab that I can personally edit to exactly what I like. DHCP seemed very basic to me, but yes I was wrong. The pure amount of DHCP options is insane. I only managed to cover the basic ones that would get the DHCP working for normal devices. It contains loads of security issues that I can't wait to hack.

## Functions

### Start()
[Flowchart](./Design/Start.md)
[Code](./Code/mainScript.go)

**Logic:** This takes the hardcoded values that should be the same for every single DHCP ever and saves them as global variables or constants. This will later be used to trace the packet and create a response. It also loads a [ScopeFile](./Design/ScopeFile.md). This maps each subnet's NID to the subnet mask and the location of the [LeasePool](./LeasePool.md)

### Main()
[Flowchart](./Design/Main.md)
[Code](./Code/mainScript.go)

**Logic:** This sets up the listening socket and creates [DHCPPacket](./Design/DHCPPacket/Object.md) objects, which will create a response packet. After it will send the created response packet and run the [CheckLeases](./Design/CheckLeases.md) script to clean out any expired leases.

### DHCPPacket Object
[Object Flowchart](./Design/DHCPPacket/Object.md)
[Constructor Flowchart](./Design/DHCPPacket/Constructor.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This object holds all the details about the clients request packet. The constructor will walk up the packet and collect the details, then setup a list of DHCP Options the client requested and the message type. This was a prime example of me trying to hold onto my OOP coding. 

### DHCPPacket > StandardIP()
[Flowchart](./Design/DHCPPacket/StandardIP.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This handles the DHCPDiscover broadcasts. It will find the subnet file required and look for a free place by using the bitmap. Ensuring it doesn't take from the exclusion zone and verifying its not in [LeaseTemp](./Design/LeaseTemp.md), which is a file that holds all other DHCPDiscover requests that haven't been resolved just yet. It then calls [CreateOfferPacket](./Design/DHCPPacket/CreateOfferPacket.md) to create the resposne packet. 

### CreateOfferPacket()
[Flowchart](./Design/DHCPPacket/CreateOfferPacket.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This is used after a DHCPOffer or DHCPDiscover request, it will create the response packet and place the requested options that the client needs (Lease time and server ID) as well as any Option 55 parameters the client requested.

### DHCPPacket > SaveIP()
[Flowchart](./Design/DHCPPacket/SaveIP.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** When a client accepts the IP the DHCP offered, it sends a DHCPRequest. This function handles that. It will check the [LeaseTemp](./Design/LeaseTemp.md) file for the XID of the client and then confirm the IP. After confirmed it will correct the bitmap in the [LeasePool](./Design/LeasePool.md) and add a Lease with the correct expiration time and MAC. If its a direct renewal (an IP asking for an extension on its lease) then it will check the requested [LeasePool](./Design/LeasePool.md) and ensure the MACs match, returning a DHCPACK or DHCPNACK on the result.

### DHCPPacket > RejectIP()
[Flowchart](./Design/DHCPPacket/RejectIP.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** When a client detects that the IP given by the DHCP server is already in use (GARP) the client will sent DHCPDecline. The DHCP server responds to this by removing the Lease in [LeaseTemp](./Design/LeaseTemp.md) and blocking it from being used for 15 minutes by placing a false record in [LeasePool](./Design/LeasePool.md)

### DHCPPacket > ReleaseIP()
[Flowchart](./Design/DHCPPacket/ReleaseIP.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This handles DHCPRelease packets, when a client disconnects gracefully. It checks the client's MAC against the one in the lease and removes it if correct, flipping the bitmap as well.

### DHCPPacket > InformIP()
[Flowchart](./Design/DHCPPacket/InformIP.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This handles the DHCPInform packets. This should be from static IPs requesting local options without asking for a new lease. It verifies that the client's IP matches the one in its [LeasePool](./Design/LeasePool.md) or the IP is sitting inside the Exclusion zone. If all correct it sends the options requested using [CreateOfferPacket](./Design/DHCPPacket/CreateOfferPacket.md) by sending a DHCPACK.

### DHCPPacket > Option()
[Flowchart for Option 50](./Design/DHCPPacket/Option50.md)
[Flowchart for Option 53](./Design/DHCPPacket/Option53.md)
[Flowchart for Option 55](./Design/DHCPPacket/Option55.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** 
- Option 53: (**DHCP Message Type**) This will inform the DHCP what type of message is being sent. So it is saved in p.messagetype in the [DHCPPacket](./Design/DHCPPacket/Object.md) object class.
- Option 50: (**Requested IP address**) This extracts the client's requested IP address. Places it in p.yiaddr in the [DHCPPacket](./Design/DHCPPacket/Object.md) object class.
- Option 55: (**Parameter Request List**) This is used when the client wants specific data from the DHCP, that could be the subnet mask or default gateway or DNS etc. Each request (typically 1,3, or 6) is saved in the p.requestlist in the [DHCPPacket](./Design/DHCPPacket/Object.md) object class.

### GetLeaseFile()
[Flowchart](./Design/GetLeaseFile.md)
[Code](./Code/DHCPPacketScript.go)

**Logic:** This will iterate through [ScopeFile](./Design/ScopeFile.md) and compare the current IP with the NID. It will perform a bitwise AND operation with the subnet mask. If this matches the NID then the IP belongs in there.

### CheckLeases()
[Flowchart](./Design/CheckLeases.md)
[Code](./Code/ManagementScript.go)

**Logic:** This will iterate through [ScopeFile](./Design/ScopeFile.md) getting each [LeasePool](./Design/LeasePool.md). From there it will get every single lease and check if it has expired. Deleting it if it has.

## RFC Compliance

### RFC 2131
**Definition:** *The Dynamic Host Configuration Protocol (DHCP) provides a framework for passing configuration information to hosts on a TCPIP network.*

**Applied:** This takes in inputs from 67 and handles DISCOVER, REQUEST, DECLINE, RELEASE and INFORM packets correctly

### RFC 2132
**Definition:** *Configuration parameters and other control information are carried in tagged data items that are stored in the 'options' field of the DHCP message.*

**Applied:** This manages the options: 53,50 and 55 correctly.

### RFC 951
**Definition:** *This RFC describes an IP/UDP bootstrap protocol (BOOTP) which allows a diskless client machine to discover its own IP address...*

**Applied:** Binding ports 67/68 in [Start](./Design/Start.md), parsing the exact 236-byte header layout up to the mcookie magic cookie, flipping OP from 1 (BOOTREQUEST) to 2 (BOOTREPLY).

### RFC 1542
**Definition:** *Some aspects of the BOOTP protocol were rather loosely defined in its original specification. In particular, only a general description was provided for the behavior of 'BOOTP relay agents'...*

**Applied:** Using GIADDR in [GetLeaseFile](./Design/GetLeaseFile.md) to resolve relayed subnet scopes.



