// Owned By Daniel McBride

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type DHCPPacket struct {
	xid         []byte
	giaddr      uint32
	response    []byte
	requestlist []uint32
	yiaddr      []byte
	messagetype byte
	write_value uint32
	chaddr      []byte
	send        bool
}

func (p *DHCPPacket) fifty(input []byte) {
	p.yiaddr = input
}

func (p *DHCPPacket) fiftythree(input []byte) {
	p.messagetype = input[0]
}

// Request List
func (p *DHCPPacket) fiftyfive(input []byte) {
	//Convert to int list
	intlist := make([]uint32, uint32(len(input)))
	for i, v := range input {
		intlist[i] = uint32(v)
	}
	p.requestlist = intlist
}

// Finds Lease File Name by searching all network IDs in scope.json and compares it to the subnetmask
func GetLeaseFile(ip uint32) (bool, string) {
	var filefound = false
	var leaseFileName = ""
	var scopeJson = GetNetworkFile[map[string]ScopeConfigDetails](SCOPEFILENAME)
	//Get lease File Name
	for key, value := range scopeJson {
		var netid, _ = strconv.ParseUint(key, 10, 32)
		if uint32(netid) == (value.SubnetMask & ip) { //Compare NETID to the subnet and ip using a bitwise and operation, should make it equal
			filefound = true
			leaseFileName = value.LeaseFile
			break
		}
	}
	return filefound, leaseFileName
}

func (p *DHCPPacket) StandardIP() {
	//Get Lease File Name
	var filefound, leaseFileName = GetLeaseFile(p.giaddr)
	if filefound {
		var leaseFile = GetNetworkFile[SpecificScopeConfig](leaseFileName)
		var tempJson = GetNetworkFile[map[string]uint32](TEMPFILENAME)
		//get bitmap
		var bitmap = leaseFile.Bitmap
		var NID = leaseFile.NetworkID
		var ip = uint32(0)
		for index := uint32(0); index < uint32(len(bitmap)); index++ { //add ip != 0 here
			if bitmap[index]-'0' == 0 && !(leaseFile.ExclusionStart >= NID+index && leaseFile.ExclusionEnd <= NID+index) { //Ensuring bitmap is - ascii no. 48
				//Confirmed that the ip is not being used AND is not in the exclusion zone
				//Now to check the temp
				ip = NID + index
				for _, value := range tempJson {
					fmt.Println(NID + index)
					fmt.Println(value)
					if value == NID+index {
						ip = 0
						break
					}
				}
				if ip != 0 {
					break
				}
			}
		}
		if ip != 0 {
			//good to lend
			//Save it
			tempJson[fmt.Sprintf("%x", p.xid)] = ip
			SaveNetworkFile(TEMPFILENAME, tempJson)

			ipbyte := intToIPArray(uint32(ip))
			//add to yiaddr
			copy(p.response[YIADDROFFSET:YIADDROFFSET+YIADDRLEN], ipbyte[0:YIADDRLEN])
			p.CreateOfferPacket(leaseFile, 2, false)

		} else {
			//no ip error
			fmt.Println("No Ip Error")
		}
	} else {
		//error
		fmt.Println("No File Found Error")
	}
}

func intToIPArray(ipNum uint32) [4]byte {
	return [4]byte{
		byte(ipNum >> 24), // High byte (First octet)
		byte(ipNum >> 16), // Second octet
		byte(ipNum >> 8),  // Third octet
		byte(ipNum),       // Low byte (Fourth octet)
	}
}

func (p *DHCPPacket) CreateOfferPacket(leaseFile SpecificScopeConfig, message uint32, isinform bool) {
	//add message type to options and put 2 (offer) onto it
	var option = CreateOption(byte(53), []byte{byte(message)})
	copy(p.response[p.write_value:p.write_value+uint32(len(option))], option)
	p.write_value += uint32(len(option))

	//LeaseTime
	if isinform { //ensures its not an inform message
		var leaseTime = leaseFile.LeaseLength
		leaseByte := make([]byte, 4)
		binary.BigEndian.PutUint32(leaseByte, uint32(leaseTime))
		option = CreateOption(byte(51), leaseByte)
		copy(p.response[p.write_value:p.write_value+uint32(len(option))], option)
		p.write_value += uint32(len(option))
	}

	//DHCP IP
	dhcpByte := make([]byte, 4)
	binary.BigEndian.PutUint32(dhcpByte, uint32(dhcpip))
	option = CreateOption(byte(54), dhcpByte)
	copy(p.response[p.write_value:p.write_value+uint32(len(option))], option)
	p.write_value += uint32(len(option))

	//Option 55, have to go through the each add to it

	dic55 := map[uint32]uint32{
		1: leaseFile.SubnetMask,
		3: leaseFile.DefaultGateway,
		6: leaseFile.DNS,
	}

	for i := uint32(0); i < uint32(len(p.requestlist)); i++ {
		tempByte := make([]byte, 4)
		binary.BigEndian.PutUint32(tempByte, uint32(dic55[p.requestlist[i]]))
		option = CreateOption(byte(p.requestlist[i]), tempByte)
		copy(p.response[p.write_value:p.write_value+uint32(len(option))], option)
		p.write_value += uint32(len(option))
	}
}

// Get Formatted Expiration Date
func GetExpiration(seconds uint32) string {
	//Get current Time
	now := time.Now()
	expiration := now.Add(time.Duration(seconds) * time.Second)
	return expiration.Format(time.RFC3339)
}

// Save IP to leases, very similar format to the reject IP -> see if you can make it the exact same
func (p *DHCPPacket) SaveIP() {
	tempFile := GetNetworkFile[map[string]uint32](TEMPFILENAME)
	//Add ip as declined IP in lease pool

	strxid := fmt.Sprintf("%x", p.xid) //Get xid as int string value
	var xidfail, subnetFileName = GetLeaseFile(tempFile[strxid])
	if xidfail { //Normal
		subnetFile := GetNetworkFile[SpecificScopeConfig](subnetFileName)

		leases := subnetFile.Leases //Get the Leases subsection

		//Create Leases data
		leaseData := LeaseInfo{}
		leaseData.MAC = hex.EncodeToString(p.chaddr)                //Map mac to ip
		leaseData.LeaseTime = GetExpiration(subnetFile.LeaseLength) //Lease Length

		//Get host number
		var hostNum = tempFile[strxid] - subnetFile.PoolStart       //get host number (ip - pool start just leaves like 1 if 192.168.0.1 is ur ip)
		leases[strconv.FormatUint(uint64(hostNum), 10)] = leaseData //Save data into leases subsection under tempfiles ip

		//Update Bitmap
		bitmapbytes := []byte(subnetFile.Bitmap)
		bitmapbytes[hostNum] = '1'
		subnetFile.Bitmap = string(bitmapbytes)

		//Add data to subnetFile

		subnetFile.Leases = leases

		SaveNetworkFile(subnetFileName, subnetFile)

		//Remove from tempFile
		delete(tempFile, strxid)
		SaveNetworkFile(TEMPFILENAME, tempFile)

		p.CreateOfferPacket(subnetFile, DHCPACKMSG, false)
	} else {
		//Get the subnetfile from the yiaddr which should hold the ip if its an inform request or a specific ip request
		var _, subnetFileName = GetLeaseFile(uint32(binary.BigEndian.Uint32(p.yiaddr)))
		subnetFile := GetNetworkFile[SpecificScopeConfig](subnetFileName)
		leases := subnetFile.Leases
		var hostnum = uint32(binary.BigEndian.Uint32(p.yiaddr)) - subnetFile.PoolStart // Get host number as before
		var clientmac = hex.EncodeToString(p.chaddr)
		if _, exists := leases[strconv.FormatUint(uint64(hostnum), 10)]; !exists { //No Ip detected Meaning the specific IP request is good
			//Add IP and offer packet
			leaseData := LeaseInfo{}
			leaseData.MAC = hex.EncodeToString(p.chaddr)                //Map mac to ip
			leaseData.LeaseTime = GetExpiration(subnetFile.LeaseLength) //Lease Length

			//Save it all
			leases[strconv.FormatUint(uint64(hostnum), 10)] = leaseData
			subnetFile.Leases = leases
			SaveNetworkFile(subnetFileName, subnetFile)
			copy(p.response[YIADDROFFSET:YIADDROFFSET+YIADDRLEN], p.yiaddr[0:YIADDRLEN])
			p.CreateOfferPacket(subnetFile, DHCPACKMSG, false)

		} else {
			//Get MAC
			//Specific Ip request not good OR its the Inform Packet
			specificLease := leases[strconv.FormatUint(uint64(hostnum), 10)]
			if specificLease.MAC == clientmac { //Lease Mac is the same so this must be an inform packet!
				//Inform DHCPACK
				if p.messagetype == 3 {
					//Specific Ip request that has reqeusted its still valid old ip
					copy(p.response[YIADDROFFSET:YIADDROFFSET+YIADDRLEN], p.yiaddr[0:YIADDRLEN])

					//Update lease time
					leaseData := LeaseInfo{}
					leaseData.MAC = hex.EncodeToString(p.chaddr) //Map mac to ip
					leaseData.LeaseTime = GetExpiration(subnetFile.LeaseLength)

					//Update Bitmap
					bitmapbytes := []byte(subnetFile.Bitmap)
					bitmapbytes[hostnum] = '1'
					subnetFile.Bitmap = string(bitmapbytes)

					//Save Network File
					leases[strconv.FormatUint(uint64(hostnum), 10)] = leaseData
					subnetFile.Leases = leases
					SaveNetworkFile(subnetFileName, subnetFile)

					p.CreateOfferPacket(subnetFile, DHCPACKMSG, false)
				} else {
					//Just an inform DHCP packet
					emptyByte := []byte{0, 0, 0, 0}
					copy(p.response[YIADDROFFSET:YIADDROFFSET+YIADDRLEN], emptyByte[0:YIADDRLEN])
					p.CreateOfferPacket(subnetFile, DHCPACKMSG, true)
				}
			} else if p.messagetype == 3 {
				//DHCPNACK
				emptyByte := []byte{0, 0, 0, 0}
				copy(p.response[YIADDROFFSET:YIADDROFFSET+YIADDRLEN], emptyByte[0:YIADDRLEN])
				var option = CreateOption(byte(53), []byte{byte(6)})
				copy(p.response[p.write_value:p.write_value+uint32(len(option))], option)
				p.write_value += uint32(len(option))
			} else {
				p.send = false //Dont Sennd nothing
			}
		}
	}
}

func (p *DHCPPacket) RejectIP() {
	tempFile := GetNetworkFile[map[string]uint32](TEMPFILENAME)
	//Add ip as declined IP in lease pool

	strxid := fmt.Sprintf("%x", p.xid) //Get xid as int string value
	var _, subnetFileName = GetLeaseFile(tempFile[strxid])

	subnetFile := GetNetworkFile[SpecificScopeConfig](subnetFileName)

	leases := subnetFile.Leases //Get the Leases subsection

	//Create Leases data
	//Add IP and offer packet
	leaseData := LeaseInfo{}
	leaseData.MAC = "0"                                 //Map mac to ip
	leaseData.LeaseTime = GetExpiration(REJECTLEASELEN) //Lease Length

	//Get host number
	var hostNum = tempFile[strxid] - subnetFile.PoolStart       //get host number (ip - pool start just leaves like 1 if 192.168.0.1 is ur ip)
	leases[strconv.FormatUint(uint64(hostNum), 10)] = leaseData //Save data into leases subsection under tempfiles ip

	//Update Bitmap
	bitmapbytes := []byte(subnetFile.Bitmap)
	bitmapbytes[hostNum] = '1'
	subnetFile.Bitmap = string(bitmapbytes)

	//Add data to subnetFile
	subnetFile.Leases = leases

	SaveNetworkFile(subnetFileName, subnetFile)

	//Remove from tempFile
	delete(tempFile, strxid)
	SaveNetworkFile(TEMPFILENAME, tempFile)
	p.send = false
}

// Allows a device using the proper MAC to get rid of their IP
func (p *DHCPPacket) ReleaseIP() {
	//Find IP
	var filefound, leaseFileName = GetLeaseFile(uint32(binary.BigEndian.Uint32(p.yiaddr)))
	if filefound {
		var leaseFile = GetNetworkFile[SpecificScopeConfig](leaseFileName)
		var leases = leaseFile.Leases
		var hostnum = uint32(binary.BigEndian.Uint32(p.yiaddr)) - leaseFile.PoolStart

		var ip = leases[strconv.FormatUint(uint64(hostnum), 10)]
		//calculate MAC
		var clientmac = hex.EncodeToString(p.chaddr)
		if ip.MAC == clientmac { //ensure the mac is requesting the release
			delete(leases, strconv.FormatUint(uint64(hostnum), 10))
			//Update Bitmap
			bitmapbytes := []byte(leaseFile.Bitmap)
			bitmapbytes[hostnum] = '0'
			leaseFile.Bitmap = string(bitmapbytes)
			//Done
			leaseFile.Leases = leases
			SaveNetworkFile(leaseFileName, leaseFile)
			p.send = false
		}
	}
}

func (p *DHCPPacket) InformIP() {
	//Check to see if static ip is valid i.e within exclusion range or an ip and mac that is static
	//Find Subnet File
	var filefound, leaseFileName = GetLeaseFile(uint32(binary.BigEndian.Uint32(p.yiaddr)))
	if filefound {
		var leaseFile = GetNetworkFile[SpecificScopeConfig](leaseFileName)
		var leases = leaseFile.Leases
		var hostnum = uint32(binary.BigEndian.Uint32(p.yiaddr)) - leaseFile.PoolStart
		//If host is not within exclusion zone
		//Check if already exists
		if ip, exists := leases[strconv.FormatUint(uint64(hostnum), 10)]; exists {
			//If does exist!
			//Check MAC right nowwwwww
			var clientmac = hex.EncodeToString(p.chaddr)
			if ip.MAC == clientmac {
				//Grant
				p.CreateOfferPacket(leaseFile, 5, true)
			} else {
				//Dont grant and log
				p.send = false
			}
		} else if (leaseFile.PoolStart+hostnum) >= leaseFile.ExclusionStart && (leaseFile.PoolStart+hostnum) <= leaseFile.ExclusionEnd {
			//Is within exclusion zone
			//Grant
			p.CreateOfferPacket(leaseFile, 5, true)
		} else {
			//Dont grant and log
			p.send = false
		}
	}
}

// Creates a []byte thats the right format for the options
func CreateOption(option byte, input []byte) []byte {
	var returnvar = make([]byte, len(input)+2)
	returnvar = append([]byte{option, byte(len(input))}, input...)
	return returnvar
}

func SaveNetworkFile[T any](filename string, data T) {
	format, _ := json.MarshalIndent(data, "", " ")

	os.WriteFile(filename, format, 0644)
}

func GetNetworkFile[T any](filename string) T {
	var target T

	content, err := os.ReadFile(filename)
	if err != nil {
		return target // Return empty target and the read error
	}

	err = json.Unmarshal(content, &target)
	return target // Returns the perfectly filled structure or error
}

// Creates the reponse packet
func createPacket(packet []byte) *DHCPPacket {
	response := new(DHCPPacket)
	response.xid = make([]byte, XIDLEN)
	response.yiaddr = make([]byte, YIADDRLEN)
	response.chaddr = make([]byte, packet[HLENOFFSET])
	response.response = make([]byte, 1024)
	response.send = true
	var read_value, write_value = uint32(0), uint32(0)
	emptyByte := []byte{0, 0, 0, 0}

	optiondictionary := map[byte]func([]byte){
		50: response.fifty,
		53: response.fiftythree,
		55: response.fiftyfive,
	}

	messagetypedict := map[byte]func(*DHCPPacket){
		1: (*DHCPPacket).StandardIP,
		3: (*DHCPPacket).SaveIP,
		4: (*DHCPPacket).RejectIP,
		7: (*DHCPPacket).ReleaseIP,
		8: (*DHCPPacket).InformIP,
	}

	//OP header, adds to outgoing packet that its a reply
	response.response[write_value] = byte(uint64(OPVALUE2))
	read_value += OPLEN
	write_value += OPLEN

	//Htype, hlen, and hop assumed to be the same
	copy(response.response[write_value:write_value+HTYPELEN], packet[read_value:read_value+HTYPELEN])
	write_value += HTYPELEN
	read_value += HTYPELEN
	copy(response.response[write_value:write_value+HLENLEN], packet[read_value:read_value+HLENLEN])
	write_value += HLENLEN
	read_value += HLENLEN

	//Make hops 0
	response.response[write_value] = 0
	write_value += HOPLEN
	read_value += HOPLEN

	//Yoinking the xid
	copy(response.xid[0:XIDLEN], packet[read_value:read_value+XIDLEN])
	copy(response.response[write_value:write_value+XIDLEN], packet[read_value:read_value+XIDLEN])
	read_value += XIDLEN
	write_value += XIDLEN

	//Make Secs 0
	copy(response.response[write_value:write_value+SECLEN], emptyByte[0:SECLEN])
	write_value += SECLEN
	read_value += SECLEN

	//you need to check at some point
	copy(response.response[write_value:write_value+FLAGSLEN], packet[read_value:read_value+FLAGSLEN])
	write_value += FLAGSLEN
	read_value += FLAGSLEN

	//Ciaddr yoink
	copy(response.yiaddr, packet[read_value:read_value+CIADDRLEN])
	//Ciaddr should be empty
	copy(response.response[write_value:write_value+CIADDRLEN], emptyByte[0:CIADDRLEN])
	write_value += CIADDRLEN
	read_value += CIADDRLEN

	//yiaddr set empty for now
	copy(response.response[write_value:write_value+YIADDRLEN], emptyByte[0:YIADDRLEN])
	write_value += YIADDRLEN
	read_value += YIADDRLEN

	//set as empty
	copy(response.response[write_value:write_value+SIADDRLEN], emptyByte[0:SIADDRLEN])
	write_value += SIADDRLEN
	read_value += SIADDRLEN

	//giaddr yoink and copy exactly onto response
	//Takes the giaddr and if it equals 0 then it will add the dhcpip to the temp giaddr, if not adds the packet giaddr to the temp giaddr
	if bytes.Equal(packet[read_value:read_value+GIADDRLEN], emptyByte[0:GIADDRLEN]) {
		response.giaddr = dhcpip
	} else {
		response.giaddr = uint32(binary.BigEndian.Uint32(packet[read_value : read_value+GIADDRLEN]))
	}
	copy(response.response[write_value:write_value+GIADDRLEN], packet[read_value:read_value+GIADDRLEN])
	write_value += GIADDRLEN
	read_value += GIADDRLEN

	//Take chaddr and copy exactly onto response
	copy(response.chaddr, packet[read_value:read_value+CHADDRLEN])
	copy(response.response[write_value:write_value+CHADDRLEN], packet[read_value:read_value+CHADDRLEN])
	write_value += CHADDRLEN
	read_value += CHADDRLEN

	//Make sname (if empty then so be it)
	copy(response.response[write_value:write_value+SNAMELEN], []byte(sname))
	write_value += SNAMELEN
	read_value += SNAMELEN

	//Should be Empty
	copy(response.response[write_value:write_value+BNAMELEN], []byte(bname))
	write_value += BNAMELEN
	read_value += BNAMELEN

	//Options time
	copy(response.response[write_value:write_value+MCOOKIELEN], packet[read_value:read_value+MCOOKIELEN])
	read_value += MCOOKIELEN
	write_value += MCOOKIELEN
	response.write_value = write_value

	//Run through all options past the mcookie, looking for the 255 whilst running functions storing certain variables that will be needed to create the reply
	for read_value < uint32(len(packet)) {
		//compare first byte to dictionary
		if packet[read_value] != uint8(255) {
			if handler, exists := optiondictionary[packet[read_value]]; exists {
				handler(packet[read_value+2 : read_value+2+uint32(packet[read_value+1])])
			} else {
				//print something
			}
			read_value = read_value + 2 + uint32(packet[read_value+1])
		} else {
			break
		}
	}

	//Now splits part into the different message types
	if handler, exists := messagetypedict[response.messagetype]; exists {
		handler(response)
	} else {
		//print messagetype error
	}
	//Add final end option
	response.response[response.write_value] = byte(255)
	return response
}
