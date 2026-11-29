package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccArtistDataSource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Unauthorized
			{
				Config:      testAccArtistDataSourceConfig("\"999\"") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Not found testing
			{
				Config:      testAccArtistDataSourceConfig("\"999\""),
				ExpectError: regexp.MustCompile("Unable to find artist"),
			},
			// Read testing
			{
				Config: testAccArtistResourceConfig("Linkin Park", "Linkin_Park", "f59c5520-5f46-4d2c-b2c4-822eabf53419") + testAccArtistDataSourceConfig("lidarr_artist.test.foreign_artist_id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.lidarr_artist.test", "id"),
					resource.TestCheckResourceAttr("data.lidarr_artist.test", "artist_name", "Linkin Park"),
				),
			},
		},
	})
}

func testAccArtistDataSourceConfig(id string) string {
	return fmt.Sprintf(`
	data "lidarr_artist" "test" {
		foreign_artist_id = %s
	}
	`, id)
}
