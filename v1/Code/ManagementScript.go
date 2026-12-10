//Owned By Daniel McBride

package main

import (
	"os"
	"strconv"
	"time"
)

// Check the leases havent expired: if so expire them
func CheckLeases() {
	//either: open scope.json and find all lease Files
	var scopeFile = GetNetworkFile[ScopeConfig](SCOPEFILENAME)
	for _, value := range scopeFile {
		//Goes through each scopeythingy

		//Get Lease File
		leaseFile := GetNetworkFile[SpecificScopeConfig](value.LeaseFile)
		//Open Lease File
		leases := leaseFile.Leases
		for hostnum, hostvalue := range leases { //Go through each lease
			leaseTime, _ := time.Parse(time.RFC3339, hostvalue.LeaseTime)
			if time.Now().Compare(leaseTime) == 1 { //If leasetime has occured
				//Get rid of
				delete(leases, hostnum)
				//Log
			}
		}
		//Save
		leaseFile.Leases = leases
		SaveNetworkFile(value.LeaseFile, leaseFile)
	}
}

// Add Subnet to the lease poolah Also technically a modify subnet as well
func AddSubnet(nid uint32, mask uint32, poolstart uint32, poolend uint32, exstart uint32, exend uint32, leaselen uint32, gateway uint32, dns uint32) {
	//Add details to the leasePool file
	leaseFile := new(SpecificScopeConfig{})
	leaseFile.NetworkID = nid
	leaseFile.SubnetMask = mask
	leaseFile.PoolStart = poolstart
	leaseFile.PoolEnd = poolend
	leaseFile.ExclusionStart = exstart
	leaseFile.ExclusionEnd = exend
	leaseFile.LeaseLength = leaselen
	leaseFile.DefaultGateway = gateway
	leaseFile.DNS = dns

	//Save The File
	strnid := strconv.FormatUint(uint64(nid), 10)
	newscopeFileName := "../Config/LeasePool" + strnid
	SaveNetworkFile(newscopeFileName, leaseFile)

	//Save to scope.json
	scopeFile := GetNetworkFile[ScopeConfig](SCOPEFILENAME)
	scopeData := new(ScopeConfigDetails)
	scopeData.LeaseFile = newscopeFileName
	scopeData.SubnetMask = mask
	scopeFile[strnid] = *scopeData

	SaveNetworkFile(SCOPEFILENAME, scopeFile)
}

func DeletSubnet(nid uint32) {
	//Convert to string form
	strnid := strconv.FormatUint(uint64(nid), 10)
	oldscopeFileName := "../Config/LeasePool" + strnid
	scopeFile := GetNetworkFile[ScopeConfig](SCOPEFILENAME)
	//Delete from scope.json
	delete(scopeFile, strnid)
	SaveNetworkFile(SCOPEFILENAME, oldscopeFileName)

	//Delete from LeasePool
	os.Remove(oldscopeFileName)
}
