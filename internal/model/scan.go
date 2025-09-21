package model

import "time"

type ScanResult struct {
	IP             string                `json:"ip"`
	Port           uint16                `json:"port"`
	Protocol       string                `json:"protocol"`
	SSL            bool                  `json:"ssl/tls"`
	UsedProbes     map[string]string     `json:"used_probes"`
	ScanTries      uint8                 `json:"scan_tries"`
	SendedProbes   uint8                 `json:"sended_probes"`
	Banners        map[string]string     `json:"banners"`
	Products       []Product             `json:"products"`
	Timestamp      int64                 `json:"timestamp"`
	TotalTimeSpent string                `json:"total_time_spent"`
	HexBanners     map[string]string     `json:"hex_banners"`
	BannersHashes  map[string]BannerHash `json:"banners_hashes"`
}

type Product struct {
	Probe             string   `json:"probe"`
	Service           string   `json:"service"`
	Regex             string   `json:"regex"`
	Softmatch         bool     `json:"softmatch"`
	VendorProductName *string  `json:"vendorproductname"`
	Info              *string  `json:"info"`
	OS                *string  `json:"os"`
	DeviceType        *string  `json:"devicetype"`
	CPE               []string `json:"cpe"`
	Version           *string  `json:"version"`
	Hostname          *string  `json:"hostname"`
	Error             *string  `json:"error"`
}

type BannerHash struct {
	MD5     string `json:"md5"`
	SHA256  string `json:"sha256"`
	Simhash string `json:"simhash"`
}

func (sr *ScanResult) ToClickHouseValues() []interface{} {
	bhCap := len(sr.BannersHashes)
	bhProbeName := make([]string, 0, bhCap)
	bhMD5 := make([]string, 0, bhCap)
	bhSHA256 := make([]string, 0, bhCap)
	bhSimhash := make([]string, 0, bhCap)

	for name, hash := range sr.BannersHashes {
		bhProbeName = append(bhProbeName, name)
		bhMD5 = append(bhMD5, hash.MD5)
		bhSHA256 = append(bhSHA256, hash.SHA256)
		bhSimhash = append(bhSimhash, hash.Simhash)
	}

	prodCap := len(sr.Products)
	prodProbe := make([]string, 0, prodCap)
	prodService := make([]string, 0, prodCap)
	prodRegex := make([]string, 0, prodCap)
	prodSoftmatch := make([]bool, 0, prodCap)
	prodVendorProductName := make([]*string, 0, prodCap)
	prodInfo := make([]*string, 0, prodCap)
	prodOS := make([]*string, 0, prodCap)
	prodDeviceType := make([]*string, 0, prodCap)
	prodCPE := make([][]string, 0, prodCap)
	prodVersion := make([]*string, 0, prodCap)
	prodHostname := make([]*string, 0, prodCap)
	prodError := make([]*string, 0, prodCap)

	for _, p := range sr.Products {
		prodProbe = append(prodProbe, p.Probe)
		prodService = append(prodService, p.Service)
		prodRegex = append(prodRegex, p.Regex)
		prodSoftmatch = append(prodSoftmatch, p.Softmatch)
		prodVendorProductName = append(prodVendorProductName, p.VendorProductName)
		prodInfo = append(prodInfo, p.Info)
		prodOS = append(prodOS, p.OS)
		prodDeviceType = append(prodDeviceType, p.DeviceType)
		prodCPE = append(prodCPE, p.CPE)
		prodVersion = append(prodVersion, p.Version)
		prodHostname = append(prodHostname, p.Hostname)
		prodError = append(prodError, p.Error)
	}

	return []interface{}{
		sr.IP, sr.Port, sr.Protocol, sr.SSL, sr.UsedProbes, sr.ScanTries, sr.SendedProbes, sr.Banners,
		prodProbe, prodService, prodRegex, prodSoftmatch, prodVendorProductName, prodInfo, prodOS,
		prodDeviceType, prodCPE, prodVersion, prodHostname, prodError,
		time.Unix(sr.Timestamp, 0), sr.TotalTimeSpent, sr.HexBanners,
		bhProbeName, bhMD5, bhSHA256, bhSimhash,
	}
}
