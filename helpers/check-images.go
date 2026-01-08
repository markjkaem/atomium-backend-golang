package helpers

func CheckImages(images []string, ImageNames []string) []string {

	// Create a map to quickly check if an image is in the list
	imageMap := make(map[string]bool)
	for _, image := range images {
		imageMap[image] = true
	}

	// Create a new variable to store the found image names
	var foundImageNames []string
	for _, imageName := range ImageNames {
		if imageMap[imageName] {
			foundImageNames = append(foundImageNames, imageName)
		}
	}

	return foundImageNames
}
