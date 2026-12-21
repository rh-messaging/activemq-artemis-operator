package version

import (
	"os"
	"strings"

	"github.com/blang/semver/v4"
)

var (
	Version = "7.14.2.OPR.2"

	//Vars injected at build-time
	BuildTimestamp = ""
)

const (
	// LatestVersion product version supported
	LatestVersion        = "7.14.2"
	CompactLatestVersion = "7142"

	LatestKubeImage = "registry.redhat.io/amq7/amq-broker-rhel9:7.14.2"
	LatestInitImage = "registry.redhat.io/amq7/amq-broker-init-rhel9:7.14.2"
)

var (
	defaultVersion        string
	defaultCompactVersion string

	defaultKubeImage string
	defaultInitImage string
)

func GetDefaultVersion() string {
	if defaultVersion == "" {
		defaultVersion = os.Getenv("DEFAULT_BROKER_VERSION")
		if defaultVersion == "" {
			defaultVersion = LatestVersion
		}
	}
	return defaultVersion
}

func GetDefaultCompactVersion() string {
	if defaultCompactVersion == "" {
		defaultCompactVersion = os.Getenv("DEFAULT_BROKER_COMPACT_VERSION")
		if defaultCompactVersion == "" {
			defaultCompactVersion = CompactLatestVersion
		}
	}
	return defaultCompactVersion
}

func GetDefaultKubeImage() string {
	if defaultKubeImage == "" {
		defaultKubeImage = os.Getenv("DEFAULT_BROKER_KUBE_IMAGE")
		if defaultKubeImage == "" {
			defaultKubeImage = LatestKubeImage
		}
	}
	return defaultKubeImage
}

func GetDefaultInitImage() string {
	if defaultInitImage == "" {
		defaultInitImage = os.Getenv("DEFAULT_BROKER_INIT_IMAGE")
		if defaultInitImage == "" {
			defaultInitImage = LatestInitImage
		}
	}
	return defaultInitImage
}

func DefaultImageName(archSpecificRelatedImageEnvVarName string) string {
	if strings.Contains(archSpecificRelatedImageEnvVarName, "_Init_") {
		return GetDefaultInitImage()
	} else {
		return GetDefaultKubeImage()
	}
}

var FullVersionFromCompactVersion map[string]string = map[string]string{
	"7120": "7.12.0",
	"7121": "7.12.1",
	"7122": "7.12.2",
	"7123": "7.12.3",
	"7124": "7.12.4",
	"7125": "7.12.5",
	"7130": "7.13.0",
	"7131": "7.13.1",
	"7132": "7.13.2",
	"7133": "7.13.3",
	"7140": "7.14.0",
	"7126": "7.12.6",
	"7134": "7.13.4",
	"7127": "7.12.7",
	"7135": "7.13.5",
	"7141": "7.14.1",
	"7136": "7.13.6",
	"7142": "7.14.2",
	"7137": "7.13.7",
}

// The yacfg profile to use for a given full version of broker
var YacfgProfileVersionFromFullVersion map[string]string = map[string]string{
	"7.12.0": "7.10.0",
	"7.12.1": "7.10.0",
	"7.12.2": "7.10.0",
	"7.12.3": "7.10.0",
	"7.12.4": "7.10.0",
	"7.12.5": "7.10.0",
	"7.13.0": "7.10.0",
	"7.13.1": "7.10.0",
	"7.13.2": "7.10.0",
	"7.13.3": "7.10.0",
	"7.14.0": "7.10.0",
	"7.12.6": "7.10.0",
	"7.13.4": "7.10.0",
	"7.12.7": "7.10.0",
	"7.13.5": "7.10.0",
	"7.14.1": "7.10.0",
	"7.13.6": "7.10.0",
	"7.14.2": "7.10.0",
	"7.13.7": "7.10.0",
}

var YacfgProfileName string = "amq_broker"

// Sorted array of supported Apache ActiveMQ Artemis versions
var SupportedActiveMQArtemisVersions = []string{
	"7.12.0",
	"7.12.1",
	"7.12.2",
	"7.12.3",
	"7.12.4",
	"7.12.5",
	"7.13.0",
	"7.13.1",
	"7.13.2",
	"7.13.3",
	"7.14.0",
	"7.12.6",
	"7.13.4",
	"7.12.7",
	"7.13.5",
	"7.14.1",
	"7.13.6",
	"7.14.2",
	"7.13.7",
}

var ActiveMQArtemisVersionfromFullVersion map[string]string = map[string]string{
	"7.12.0": "2.33.0.redhat-00010",
	"7.12.1": "2.33.0.redhat-00013",
	"7.12.2": "2.33.0.redhat-00015",
	"7.12.3": "2.33.0.redhat-00016",
	"7.12.4": "2.33.0.redhat-00017",
	"7.12.5": "2.33.0.redhat-00018",
	"7.13.0": "2.40.0.redhat-00004",
	"7.13.1": "2.40.0.redhat-00006",
	"7.13.2": "2.40.0.redhat-00008",
	"7.13.3": "2.40.0.redhat-00009",
	"7.14.0": "2.53.0.redhat-00003",
	"7.12.6": "2.33.0.redhat-00022",
	"7.13.4": "2.40.0.redhat-00012",
	"7.12.7": "2.33.0.redhat-00025",
	"7.13.5": "2.40.0.redhat-00015",
	"7.14.1": "2.53.0.redhat-00008",
	"7.13.6": "2.40.0.redhat-00024",
	"7.14.2": "2.53.0.redhat-00010",
	"7.13.7": "2.40.0.redhat-00025",
}

func CompactActiveMQArtemisVersion(version string) string {
	return strings.Replace(version, ".", "", -1)
}

var supportedActiveMQArtemisSemanticVersions []semver.Version

func SupportedActiveMQArtemisSemanticVersions() []semver.Version {
	if supportedActiveMQArtemisSemanticVersions == nil {
		supportedActiveMQArtemisSemanticVersions = make([]semver.Version, len(SupportedActiveMQArtemisVersions))
		for i := 0; i < len(SupportedActiveMQArtemisVersions); i++ {
			supportedActiveMQArtemisSemanticVersions[i] = semver.MustParse(SupportedActiveMQArtemisVersions[i])
		}
		semver.Sort(supportedActiveMQArtemisSemanticVersions)
	}

	return supportedActiveMQArtemisSemanticVersions
}

func IsSupportedActiveMQArtemisVersion(version string) bool {
	for i := 0; i < len(SupportedActiveMQArtemisVersions); i++ {
		if SupportedActiveMQArtemisVersions[i] == version {
			return true
		}
	}
	return false
}
