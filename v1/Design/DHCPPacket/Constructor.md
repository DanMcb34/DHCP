# DHCP Packet Object Constructor.

## Description
This first creates a buffer for our response and sets up our read and write pointers. I then go down the DHCP headers setting up a basic response. With all the locations of each header being hardcoded, I can comfortably write them to our response buffer without worrying if I need to change them later or not as I have their standardised location. I start by flipping the BOOTP byte. This is to say whether the message is a response or a request. However, when coding I just hardcode it to be a response as the DHCP won't make any requests in this class. I then walk through: HTYPE,HLEN,HOPS,XID,SECS,FLAGS,CIADDR,YIADDR,SIADDR,GIADDR,CHADDR,SNAME, and BNAME. I simply copy these request headers and place them onto the response headers. 

This progresses the response packet forward and also captures any details I need to send the correct response. Then finally the magic cookie which tells me that everything beyond this point is DHCP options.
I then begin to make decisions based on the options the client requested. To do this I use a dictionary of functions. I compare the first byte given to find the option type, put that into the dictionary to get the function that needs to be performed. Then progress the packet forward until the next option. Once Option 255 (End Option) has been detected or the max size for DHCP has exceeded (1024) the loop closes.

Now that all the options are complete, I set up the actual response. Sending the packet down to the specific function it requires.

---
```mermaid
flowchart TD
    Start[["DHCPPacket(packet)"]] --> Vars["<i>Fields:</i><br/>packet, xid, giaddr"]
    Vars --> Init["response = buffer(1024)<br/>read_value = 0<br/>write_value = 0"]
    
    Init --> CheckOp{"packet[read_value]<br/>== OPVALUE1?"}
    CheckOp -- no --> Op1["response[write_value] += OPVALUE1<br/>read_value += OPLEN<br/>write_value += OPLEN"]
    CheckOp -- yes --> Op2["response[write_value] += OPVALUE2<br/>read_value += OPLEN<br/>write_value += OPLEN"]
    
    Op1 --> Hdr1["response[write_value] = packet[read_value]<br/>write_value += HTYPELEN<br/>read_value += HTYPELEN<br/>response[write_value] = packet[read_value]<br/>write_value += HLENLEN<br/>read_value += HLENLEN<br/>response[write_value] = packet[read_value]<br/>write_value += HOPLEN<br/>read_value += HOPLEN"]
    Op2 --> Hdr1
    
    Hdr1 --> ParseXID["xid = packet[read_value]<br/>response[write_value] = packet[read_value]<br/>read_value += XIDLEN<br/>write_value += XIDLEN"]
    
    ParseXID --> Hdr2["response[write_value] = packet[read_value]<br/>write_value += SECLEN, read_value += SECLEN<br/>response[write_value] = packet[read_value]<br/>write_value += FLAGSLEN, read_value += FLAGSLEN<br/>response[write_value] = packet[read_value]<br/>write_value += CIADDRLEN, read_value += CIADDRLEN<br/>response[write_value] = packet[read_value]<br/>write_value += YIADDRLEN, read_value += YIADDRLEN<br/>response[write_value] = packet[read_value]<br/>write_value += SIADDRLEN, read_value += SIADDRLEN"]
    
    Hdr2 --> ParseGI["giaddr = packet[read_value]<br/>response[write_value] = packet[read_value]<br/>write_value += GIADDRLEN<br/>read_value += GIADDRLEN"]
    
    ParseGI --> Hdr3["response[write_value] = packet[read_value]<br/>write_value += CHADDRLEN, read_value += CHADDRLEN<br/>response[write_value] = packet[read_value]<br/>write_value += SNAMELEN, read_value += SNAMELEN<br/>response[write_value] = packet[read_value]<br/>write_value += BNAMELEN, read_value += BNAMELEN"]
    
    Hdr3 --> Magic["packet[read_value] = mcookie<br/>read_value += MCOOKIELEN<br/>write_value += MCOOKIELEN"]
    
    %% TLV Option Parsing Loop
    Magic --> ParseOpt["compare first byte to dictionary<br/>find the subroutine it talks about and this =<br/>input(packet[read_value+2 + packet[read_value+1]],<br/>response, packet, this)<br/>read_value ++<br/>read_value += packet[read_value+1] + 1"]
    
    ParseOpt --> CheckEndOpt{"if read_value &gt; 1024 and<br/>packet[read_value] != 255"}
    CheckEndOpt -- yes --> ParseOpt
    
    %% RFC 2131 Message Type Switch
    CheckEndOpt -- no --> SwitchMsg{"Dictionary switch<br/>subroutine"}
    SwitchMsg --> CheckNull{"is null?"}
    CheckNull -- yes --> Drop[["Drop packet"]]
    
    CheckNull -- no --> Is1{"Is 1?<br/><i>(DHCPDISCOVER)</i>"}
    Is1 -- yes --> CallStd[["Standard IP"]]
    
    Is1 -- no --> Is3{"Is 3?<br/><i>(DHCPREQUEST)</i>"}
    Is3 -- yes --> CallSave[["Save IP<br/>xid, Ip"]]
    
    Is3 -- no --> Is4{"Is 4?<br/><i>(DHCPDECLINE)</i>"}
    Is4 -- yes --> CallRej[["Reject<br/>xid, Ip"]]
    
    Is4 -- no --> Is7{"Is 7?<br/><i>(DHCPRELEASE)</i>"}
    Is7 -- yes --> CallRel[["Release Ip"]]
    
    Is7 -- no --> Is8{"Is 8?<br/><i>(DHCPINFORM)</i>"}
    Is8 -- yes --> CallInf[["Inform"]]
    
    Is8 -- no --> Opt255[["Option 255, final"]]
    CallStd --> Opt255
    CallSave --> Opt255
    CallRej --> Opt255
    CallRel --> Opt255
    CallInf --> Opt255

    style Magic fill:transparent,stroke:#8957e5,stroke-width:2px
```
---

>[!NOTE]
>After doing a lot of buffer overflow exploitations, I'm willing to bet that this is vulnerable. I set up buffers with no canaries and assume what I'm getting is safe. 
