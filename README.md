# DHCP Engineering Respository
*Made By Daniel McBride*
---
## Introduction
This is my first ever low level system engineering project! My eventual goal is to setup a home lab by using several virtual machines. This will be for my DHCP server. The DHCP is in charge of granting IP addresses in the local network. Although there are so many different DHCP options, I only look in implementing the ones I need. Eventually, I should be able to cover them all. This repository contains several versions. Although normally updates will be focused on adding new features, here updates will be focused on improving security. As after each completed version, I will run a vulnerability test as if I was a hacker trying to break in. Then I will act as a security engineer, creating different ways of defending said attack. I aim to avoid directly googling issues, however I will be using the RFCs to aid me in standardisation.

### File Structure
```text
main/
└── SecurityMain.md
└── AttacksMain.md
└── ReviewMain.md
├── v1/
│   ├── Description.md
│   ├── Review.md
│   ├── Design/            <-- Contains the planning phase of this version, will include mistakes that I anticipated and prepared for.
│   ├── Code/              <-- Just the code to make a running copy of this version.
│   ├── Security/          <-- Defence changes made from the previous version's vulnerabilities. Can also include anticipated defences
│   │   └── Security.md
│   ├── Attacks/           <-- Attacks that I made which hurt this version. Ranges from a full RCE to a slight outcome change
│   │   └── Attacks.md
└── v2/
```
---

## Markdowns

### Overview Markdowns 
Placed in the main folder, gives a general description of all versions

#### [SecurityMain](./SecurityMain.md)
This is an overview of all the security throughout the versions. To be used as a timeline to see how I've adapted to my attacks

#### [AttacksMain](./AttacksMain.md)
This is an overview of all the bypasses and attacks throughout the versions. As with all the main markdowns, this will be a timeline portraying my adaptations overtime

#### [ReviewMain](./ReviewMain.md)
This is an overview of how I've changed and adapted my logical thinking towards coding and software design throughout the versions.

### Individual Markdowns
Placed in individual versions folders, includes a detail overview of each design aspect.

#### Description
Describes my logical thinking and different coding ideas that i've used.

#### Review
An overview of the entire version. This is me looking back and seeing where I could improve and what went well

#### Security
Specific security concepts I included to defend against the previous version's vulnerabilities.

#### Attacks
Attacks that I made. Will include attacks that got through as well as attacks that were successfully defended.

# DHCP
My custom made DHCP server
DATE: 01/07/2026

V0.1:
This aims to just simply work with pretty much no deliberate attempt in securing it. Covers DHCP Options: 1,3,6,50,51,53,54,55,56
