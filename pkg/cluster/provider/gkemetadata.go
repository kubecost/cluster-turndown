package provider

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"strings"

	"cloud.google.com/go/compute/metadata"

	"github.com/rs/zerolog/log"
)

const (
	KubecostTurndownUserAgent = "cluster-turndown"
	GKEMetaDataProjectIDKey   = "projectid"
	GKEMetaDataZoneKey        = "zone"
	GKEMetaDataMasterZoneKey  = "master-zone"
	GKEMetaDataClusterNameKey = "cluster-name"
)

type GKEMetaData struct {
	client *metadata.Client
	cache  map[string]string
}

type UserAgentTransport struct {
	userAgent string
	base      http.RoundTripper
}

func (t UserAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", t.userAgent)
	return t.base.RoundTrip(req)
}

func NewGKEMetaData() *GKEMetaData {
	c := metadata.NewClient(&http.Client{
		Transport: UserAgentTransport{
			userAgent: KubecostTurndownUserAgent,
			base:      http.DefaultTransport,
		},
	})

	return &GKEMetaData{
		client: c,
		cache:  make(map[string]string),
	}
}

func (md *GKEMetaData) GetProjectID() string {
	pid, ok := md.cache[GKEMetaDataProjectIDKey]
	if ok {
		return pid
	}

	projectID, err := md.client.ProjectID()
	if err != nil {
		log.Error().Msgf("Getting Project ID: %s", err.Error())
		return ""
	}

	md.cache[GKEMetaDataProjectIDKey] = projectID
	return projectID
}

func (md *GKEMetaData) GetClusterID() string {
	cn, ok := md.cache[GKEMetaDataClusterNameKey]
	if ok {
		return cn
	}

	attribute, err := md.client.InstanceAttributeValue("cluster-name")
	if err != nil {
		log.Error().Msgf("Failed getting cluster-name instance attribute: %s", err.Error())
		return ""
	}

	md.cache[GKEMetaDataClusterNameKey] = attribute
	return attribute
}

func (md *GKEMetaData) GetMasterZone() string {
	z, ok := md.cache[GKEMetaDataMasterZoneKey]
	if ok {
		return z
	}

	masterZone := md.getMasterZoneFromKubeEnv()
	if masterZone == "" {
		masterZone = md.getMasterZoneFromClusterLocation()
	}
	if masterZone == "" {
		return ""
	}

	md.cache[GKEMetaDataMasterZoneKey] = masterZone
	return masterZone
}

// getMasterZoneFromClusterLocation is the fallback used when kube-env is
// hidden (GKE metadata concealment or Workload Identity). The cluster-location
// attribute holds the cluster's zone (zonal clusters) or region (regional
// clusters).
func (md *GKEMetaData) getMasterZoneFromClusterLocation() string {
	location, err := md.client.InstanceAttributeValue("cluster-location")
	if err != nil {
		log.Error().Msgf("Failed getting Master Zone from cluster-location instance attribute: %s", err.Error())
		return ""
	}

	return strings.TrimSpace(location)
}

func (md *GKEMetaData) getMasterZoneFromKubeEnv() string {
	results, err := md.client.InstanceAttributeValue("kube-env")
	if err != nil {
		log.Warn().Msgf("Failed getting Master Zone from kube-env instance attribute: %s", err.Error())
		return ""
	}

	ioReader := bufio.NewReader(bytes.NewReader([]byte(results)))
	for {
		line, err := ioReader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Error().Msgf("Failed to read kube-env data: %s", err.Error())
			}

			return ""
		}

		kv := strings.Split(line, ": ")
		if len(kv) != 2 {
			continue
		}

		if kv[0] == "ZONE" {
			return strings.TrimSpace(kv[1])
		}
	}
}

func (md *GKEMetaData) GetZone() string {
	z, ok := md.cache[GKEMetaDataZoneKey]
	if ok {
		return z
	}

	zone, err := md.client.Zone()
	if err != nil {
		log.Error().Msgf("Failed getting zone: %s", err.Error())
		return ""
	}

	md.cache[GKEMetaDataZoneKey] = zone
	return zone
}
