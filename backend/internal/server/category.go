package server

import (
	"slices"
	"strings"
)

func firstCategory(values []string) string {
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" && len([]rune(v)) <= 100 {
			return v
		}
	}
	return ""
}

func suggestCategory(m Metadata) string {
	// Prefer a specific publisher category. Broad platform labels offer little help on a child's board.
	category := strings.ToLower(m.Category)
	if category != "" && category != "education" && category != "entertainment" {
		return m.Category
	}
	words := " " + strings.Join(strings.FieldsFunc(strings.ToLower(m.Title+" "+m.Series+" "+m.Creator+" "+m.Playlist), func(r rune) bool { return !(r >= 'a' && r <= 'z') }), " ") + " "
	for _, rule := range subjectGuesses {
		for _, word := range rule.keywords {
			if strings.Contains(words, " "+word+" ") {
				return rule.label
			}
		}
	}
	return m.Category
}

func (s *Server) storeScanItem(item Media, existing bool) (int, error) {
	if !existing {
		// A parent who chose children when adding a link has approved the video.
		item.Review.Profiles = slices.DeleteFunc(slices.Clone(item.Review.Profiles), func(id string) bool {
			p, ok := s.profile(id)
			return !ok || p.Kind == "together"
		})
		if len(item.Review.Profiles) == 0 {
			item.Review.Profiles = nil
			return s.insertMedia(item)
		}
		item.Reviewed = true
		log := s.data.ApprovalLog
		s.logApproval("approve", "Added from YouTube", []string{item.Title}, item.Review.Profiles)
		status, err := s.insertMedia(item)
		if status != 201 {
			s.data.ApprovalLog = log
		}
		return status, err
	}
	for i, m := range s.data.Media {
		if m.Path != item.Path || m.CategoryChecked {
			continue
		}
		category := suggestCategory(item.Original)
		next := m
		next.CategoryChecked = true
		if next.Review.Category == "" {
			next.Review.Category = category
		}
		if next.Review.Subject == "" {
			next.Review.Subject = next.Review.Category
		}
		if next.Review.Subject != m.Review.Subject || next.Review.Category != m.Review.Category {
			next.ReviewVersion++
		}
		s.data.Media[i] = next
		if err := s.persist(); err != nil {
			s.data.Media[i] = m
			return 500, err
		}
		break
	}
	return 409, nil
}

// Guesses a subject from the words in a video's title, series, creator or
// playlist, with no network. The parent can change it. Earlier rules win, so
// the more specific subjects come first.
var subjectGuesses = []struct {
	label    string
	keywords []string
}{
	{"Cooking", []string{"cooking", "cook", "cooks", "baking", "bake", "bakes", "recipe", "recipes", "kitchen", "chef", "chefs", "food", "foods", "snack", "snacks"}},
	{"Space", []string{"space", "artemis", "astronomy", "astronaut", "astronauts", "planet", "planets", "solar system", "moon", "rocket", "rockets", "nasa", "stars"}},
	{"Dinosaurs", []string{"dinosaur", "dinosaurs", "dino", "dinos", "fossil", "fossils", "t rex", "jurassic"}},
	{"Ocean", []string{"ocean", "oceans", "sea", "seas", "underwater", "shark", "sharks", "whale", "whales", "coral", "octonauts"}},
	{"Nature", []string{"wildlife", "zoo", "forest", "forests", "bbc earth", "animal", "animals", "habitat", "habitats", "nature", "bugs", "insects", "birds", "garden", "gardening", "plants", "trees", "farm"}},
	{"Weather", []string{"weather", "rain", "snow", "storm", "storms", "seasons", "clouds"}},
	{"Mathematics", []string{"math", "maths", "mathematics", "numberblocks", "counting", "numbers", "addition", "subtraction", "multiplication", "fractions", "shapes", "geometry"}},
	{"Reading", []string{"phonics", "alphabet", "alphablocks", "letters", "reading", "read aloud", "storytime", "story time", "spelling", "sight words"}},
	{"Stories", []string{"story", "stories", "storybook", "fairy tale", "fairy tales", "fable", "fables", "bedtime"}},
	{"Languages", []string{"spanish", "french", "german", "mandarin", "chinese", "japanese", "sign language", "asl", "languages"}},
	{"History", []string{"history", "historic", "historical", "ancient", "pyramids", "egypt", "romans", "vikings", "presidents"}},
	{"Geography", []string{"geography", "mountains", "map", "maps", "countries", "continents", "volcano", "volcanoes", "rivers"}},
	{"Science", []string{"science", "physics", "chemistry", "biology", "engineering", "experiment", "experiments", "stem", "inventions", "how it works", "human body"}},
	{"Machines", []string{"trucks", "truck", "diggers", "digger", "construction", "machines", "trains", "train", "cars", "tractor", "tractors", "airplanes", "planes"}},
	{"Building", []string{"lego", "building", "blocks"}},
	{"Art", []string{"art", "artist", "draw", "drawing", "paint", "painting", "crafts", "craft", "origami", "colors", "colours"}},
	{"Music", []string{"song", "songs", "music", "musical", "symphony", "orchestra", "sing", "singing", "piano", "nursery rhymes", "lullaby", "lullabies"}},
	{"Movement", []string{"yoga", "exercise", "dance", "dancing", "workout", "stretch", "cosmic kids", "gonoodle", "sports"}},
	{"Feelings", []string{"feelings", "emotions", "kindness", "friendship", "friends", "sharing", "mindfulness", "calm", "neighborhood", "neighbourhood", "manners"}},
}
