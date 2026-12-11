package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "docker_image_being_used_by_container",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "image is being used by running container")
		}, "docker"),
		GetNewCommand: func(c *Command) []string {
			// Prepend `docker container rm -f <container ID>` to the
			// original `docker image rm <image ID>` command.
			parts := strings.Split(strings.TrimSpace(c.Output), " ")
			containerID := parts[len(parts)-1]
			return one(shells.Current.And("docker container rm -f "+containerID, c.Script))
		},
	})
}
