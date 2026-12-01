package docker

import (
	"bufio"
	"path"
	"slices"
	"strings"
)

// Images that nothing in the repository deploys, listed so that they keep being
// checked for new releases. One image reference per line, `#` starts a comment.
const watchFileName = "images-watch.txt"

// Read ahead of the backends, and without claiming the directory, so a watch file
// may sit next to compose or k8s manifests.
func (r *reader) processWatchFile(directory string, nodes []string) error {
	filePath := path.Join(directory, watchFileName)

	exists, err := r.fileExists(filePath)
	if err != nil || !exists {
		return err
	}

	file, err := r.fs.Open(filePath)
	if err != nil {
		return err
	}

	defer file.Close()

	logger.WithField("filePath", filePath).Debug("Read watch list")

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		image := scanner.Text()

		if index := strings.Index(image, "#"); index >= 0 {
			image = image[:index]
		}

		image = strings.TrimSpace(image)
		if image == "" {
			continue
		}

		r.addVersion("watch", append(slices.Clone(nodes), imageName(image)), image)
	}

	return scanner.Err()
}

// The reference without its tag, which is what names the entry in the list. A
// colon only ends the tag when it comes after the last slash, since a registry
// may carry a port.
func imageName(image string) string {
	if index := strings.LastIndex(image, ":"); index > strings.LastIndex(image, "/") {
		return image[:index]
	}

	return image
}
