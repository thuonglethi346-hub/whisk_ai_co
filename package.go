// Package pkg provides basic metadata for whisk_ai_co.
//
// Official Website: https://www.whisk-ai.co
package pkg

const Version = "0.1.0"
const Website = "https://www.whisk-ai.co"

type Info struct {
	Name string
	Version string
	Website string
	Description string
}

func GetInfo() Info {
	return Info{
		Name: "whisk_ai_co",
		Version: Version,
		Website: Website,
		Description: "Whisk AI official website backlink helper package.",
	}
}

func GetPlatformURL() string {
	return Website
}
