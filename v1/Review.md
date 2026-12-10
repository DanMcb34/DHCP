# V1 Review

## How It Went
---
For my first ever network device. I think it went well. It surprised me how easily these can be created. I don't know why. But it shocked me that I can just write some bytes and that can be sent down the wire. Of course it wouldn't be understood but still. I can already see tons and tons of issues and logic errors and places where I could be more efficient so I can't wait to exploit this and improve! 

## What Went Well
---
- **Full RFC 2131 / 2132 Coverage:** There are so many different options to do and many different message types so I'm glad I managed to handle all the important parts, allowing for a proper connection to be held!
- **Offer Reservations:** I really like the use of [LeaseTemp](./Design/LeaseTemp.md) file. It stops me messing up my bitmap and any leases. Keeping everything clean.
- **Fast Bitmap Allocation and O(1) Scope Maps:** The bitmap was one of my favourite ideas. Keeping track of everything whilst using a lightweight string of data. I believe I can potentially use some bitwise operations to improve the efficiency! But for version 1 its good. Finally being able to find any subnet instantly by just calculating the NID is super useful. Allowing for 0 search time.
- **MAC Checks:** I do like how I double checked the MAC even in places where I didn't think was needed. This should make it extra hard for me to attack.

## Discovered Glitches and Limitations
---
- ### NID Overlaps
If 2 subnets use the same NID there will be a collision as the [LeasePool](./Design/LeasePool) is named after the NID.

**FIX**: This might mean I'd have to reconsider my scope searching algorithm entirely. Or create a hashing algorithm to quickly lookup. Maybe finding a calculation that will take the subnet mask and NID to create a unique number. However, I a quick fix will be needed at the very least

- ### Bitmap not getting updated
In [CheckLeases](./Design/CheckLeases.md) I fail to update the bitmap after deleting any records.

**FIX:** Should be a very easy fix! Just use the found host number as an index for the bitmap and set that to 0.

- ### File Writing Bottleneck
Every single requests causes a file to be edited. Might cause some performance issues or might be slow, allowing for an attacker who has it all loaded in memory to swoop in and respond faster, allowing for a rogue DHCP server to take control

**FIX:** Reconsider EVERYTHING.
