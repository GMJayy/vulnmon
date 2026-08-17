package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type RespScemas struct {
	CVEID          string `json: id`
	Published      string `json: published`
	ExploitAdd     string `json: cisaExploitAdd`
	RequiredAction string `json: cisaRequiredAction`
	VulnName       string `json: cisaVulnerabilityName`
}

type RespTwo struct {
	Cve RespScemas `json: cve`
}

type RespOne struct {
	Vuln []RespTwo `json: vulnerabilities`
}

func GetCVE() {
	resp, err := http.Get("https://services.nvd.nist.gov/rest/json/cves/2.0?kevStartDate=2023-01-01T00:00:00.000Z&kevEndDate=2023-04-30T23:59:59.000Z") // Endpoint masi comtoh
	if err != nil {
		log.Fatalf("Error Fetch API: %v", err)
	}

	defer resp.Body.Close()

	// Debug Area
	fmt.Print(resp.StatusCode)

	// This Variable use data from struct `RespOne`
	var result RespOne

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Debug Area 2
	fmt.Print(len(result.Vuln))

	for _, item := range result.Vuln[:5] {
		fmt.Printf("cve %v, pub %v, expl %v, action %v, name %v",
			item.Cve.CVEID,
			item.Cve.Published,
			item.Cve.ExploitAdd,
			item.Cve.RequiredAction,
			item.Cve.VulnName,
		)
	}

}
