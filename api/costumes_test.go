package api

import (
	"archive/zip"
	"bytes"
	"encoding/json/v2"
	"image"
	"image/png"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"testing"
)

type costumeRoundTripper func(*http.Request) (*http.Response, error)

func (roundTripper costumeRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return roundTripper(req)
}

func TestFetchCostumeDataWritesZipInMemory(t *testing.T) {
	t.Chdir(t.TempDir())

	var texture bytes.Buffer
	if err := png.Encode(&texture, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	responses := map[string][]byte{
		"/assets/jp/live2d/chara/bundle_rip/buildData.asset": []byte(`{"Base":{"model":{"bundleName":"model_bundle","fileName":"sample.moc.bytes"},"physics":{"bundleName":"physics_bundle","fileName":"sample.physics.json.bytes"},"textures":[{"bundleName":"texture_bundle","fileName":"texture_00.png"}],"expressions":[{"bundleName":"expression_bundle","fileName":"smile.exp.json.bytes"}],"motions":[{"bundleName":"motion_bundle","fileName":"model_idle01.mtn.bytes"}]}}`),
		"/assets/jp/model_bundle_rip/sample.moc":             []byte("model-data"),
		"/assets/jp/texture_bundle_rip/texture_00.png":       texture.Bytes(),
		"/assets/jp/physics_bundle_rip/sample.physics.json":  []byte("physics-data"),
		"/assets/jp/expression_bundle_rip/smile.exp.json":    []byte("expression-data"),
		"/assets/jp/motion_bundle_rip/model_idle01.mtn":      []byte("motion-data"),
	}
	client := NewApi(&http.Client{
		Transport: costumeRoundTripper(func(req *http.Request) (*http.Response, error) {
			body, ok := responses[req.URL.Path]
			if !ok {
				t.Errorf("unexpected request URL: %s", req.URL)
				return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Body:       io.NopCloser(bytes.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	})

	archiveData, err := fetchCostumeData(t.Context(), client, "bundle", "costume", RegionJP)
	if err != nil {
		t.Fatalf("fetchCostumeData() error = %v", err)
	}

	archive, _ := zip.NewReader(bytes.NewReader(archiveData.(*bytes.Buffer).Bytes()), int64(len(archiveData.(*bytes.Buffer).Bytes())))
	files := make(map[string][]byte)
	for _, file := range archive.File {
		entry, err := file.Open()
		if err != nil {
			t.Fatalf("opening zip entry %q: %v", file.Name, err)
		}
		data, err := io.ReadAll(entry)
		if err != nil {
			entry.Close()
			t.Fatalf("reading zip entry %q: %v", file.Name, err)
		}
		if err := entry.Close(); err != nil {
			t.Fatalf("closing zip entry %q: %v", file.Name, err)
		}
		files[file.Name] = data
	}

	for name, want := range map[string][]byte{
		"sample.moc":                 []byte("model-data"),
		"sample.1/texture_00.png":    texture.Bytes(),
		"sample.physics.json":        []byte("physics-data"),
		"expressions/smile.exp.json": []byte("expression-data"),
		"motions/model_idle01.mtn":   []byte("motion-data"),
		"model.json":                 nil,
	} {
		got, ok := files[name]
		if !ok {
			t.Errorf("tar archive is missing %q", name)
			continue
		}
		if want != nil && !bytes.Equal(got, want) {
			t.Errorf("tar entry %q has unexpected content", name)
		}
	}
	if !strings.Contains(string(files["model.json"]), `"sample.1/texture_00.png"`) {
		t.Errorf("model.json does not reference the archived texture path: %s", files["model.json"])
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading current directory: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("fetchCostumeData() wrote files to disk: %v", entries)
	}
}

func TestCostumes(t *testing.T) {
	client := NewApi(nil)
	costumes, err := client.InitCostumes(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize costumes: %v", err)
	}
	if len(*costumes) == 0 {
		t.Fatalf("No costumes found")
	}
	testCostume, err := costumes.GetCostume("26")
	if err != nil {
		t.Fatalf("Failed to get costume: %v", err)
	}
	char, err := testCostume.GetCharacter(t.Context())
	if err != nil {
		t.Fatalf("Failed to get character from costume: %v", err)
	}
	if char == nil {
		t.Fatalf("Character from costume is nil")
	}

}

// This test is skipped by default because it requires fetching buildData.asset files from the server, which may take a long time and may hit the server too hard. To run this test, set the environment variable BESTDORI_API_COSTUMEBUILDDATA=1.
func TestCostumeBuildData(t *testing.T) {
	if os.Getenv("BESTDORI_API_COSTUMEBUILDDATA") != "1" {
		t.Skip("Skipping costume build data test. Set BESTDORI_API_COSTUMEBUILDDATA=1 to run this test.")
	}
	client := NewApi(nil)
	costumes, err := client.InitCostumes(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize costumes: %v", err)
	}
	count := 0
	for id, costume := range *costumes {
		if rand.N(10) > 2 {
			continue
		} // Randomly test some costumes to avoid hitting the server too hard
		assetBundleName := costume.AssetBundleName
		if !costume.IsAvailable(RegionJP) {
			continue
		}
		var regionSelected Region
		for _, region := range []Region{RegionJP, RegionCN, RegionTW, RegionEN, RegionKR} {
			if costume.IsAvailable(region) {
				regionSelected = region
				break
			}
		}
		url := "https://bestdori.com/assets/" + regionSelected.String() + "/live2d/chara/" + assetBundleName + "_rip/buildData.asset"
		resp, err := client.do(t.Context(), http.MethodGet, url, "", nil)
		if err != nil {
			t.Fatalf("Failed to fetch build data for costume %s: %v", id, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Unexpected status code for costume %s: %d", id, resp.StatusCode)
		}
		defer resp.Body.Close()
		var buildData buildData
		if err := json.UnmarshalRead(resp.Body, &buildData); err != nil {
			t.Fatalf("Failed to unmarshal build data for costume %s: %v", id, err)
		}
		count++
	}
	if count == 0 {
		t.Skip("No costumes were tested. What a coincidence! Try running the test again.")
	}
	t.Logf("Successfully tested build data for %d costumes", count)
}

func TestCostumeBuildDataRandom(t *testing.T) {
	if os.Getenv("BESTDORI_API_COSTUMEBUILDDATA") != "1" {
		t.Skip("Skipping costume build data test. Set BESTDORI_API_COSTUMEBUILDDATA=1 to run this test.")
	}
	client := NewApi(nil)
	costumes, err := client.InitCostumes(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize costumes: %v", err)
	}
	for id, costume := range *costumes {
		if rand.N(10) > 2 {
			continue
		}
		var regionSelected Region
		for _, region := range []Region{RegionJP, RegionCN, RegionTW, RegionEN, RegionKR} {
			if !costume.IsAvailable(region) {
				continue
			}
			regionSelected = region
			break
		}
		tar, err := fetchCostumeData(t.Context(), client, costume.AssetBundleName, costume.GetDescription(regionSelected), regionSelected)
		if err != nil {
			t.Fatalf("Failed to fetch costume data for costume %s: %v", id, err)
		}
		if tar == nil {
			t.Fatalf("Fetched costume data for costume %s is nil", id)
		}
		if err := os.WriteFile("costume.tar", tar.(*bytes.Buffer).Bytes(), 0644); err != nil {
			t.Fatalf("Failed to write costume data to file for costume %s: %v", id, err)
		}
		t.Logf("Successfully fetched and wrote costume data for costume %s", id)
		return
	}
	t.Skip("No costumes were tested. What a coincidence! Try running the test again.")
}

func TestCostumeBuildDataZip(t *testing.T) {
	if os.Getenv("BESTDORI_API_COSTUMEBUILDDATA") != "1" {
		t.Skip("Skipping costume build data test. Set BESTDORI_API_COSTUMEBUILDDATA=1 to run this test.")
	}
	client := NewApi(nil)
	costumes, err := client.InitCostumes(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize costumes: %v", err)
	}
	id := "1846"
	costume, err := costumes.GetCostume(id)
	if err != nil {
		t.Fatalf("Failed to get costume: %v", err)
	}
	var regionSelected Region
	for _, region := range []Region{RegionJP, RegionCN, RegionTW, RegionEN, RegionKR} {
		if !costume.IsAvailable(region) {
			continue
		}
		regionSelected = region
		break
	}
	tar, err := fetchCostumeData(t.Context(), client, costume.AssetBundleName, costume.GetDescription(regionSelected), regionSelected)
	if err != nil {
		t.Fatalf("Failed to fetch costume data for costume %s: %v", id, err)
	}
	if tar == nil {
		t.Fatalf("Fetched costume data for costume %s is nil", id)
	}
	if err := os.WriteFile("costume.zip", tar.(*bytes.Buffer).Bytes(), 0644); err != nil {
		t.Fatalf("Failed to write costume data to file for costume %s: %v", id, err)
	}
	t.Logf("Successfully fetched and wrote costume data for costume %s", id)
}

func TestCostumeIcons(t *testing.T) {
	client := NewApi(nil)
	costumes, err := client.InitCostumes(t.Context())
	if err != nil {
		t.Fatalf("Failed to initialize costumes: %v", err)
	}
	costume, err := costumes.GetCostume("2444")
	if err != nil {
		t.Fatalf("Failed to get costume: %v", err)
	}
	var regionSelected Region
	for _, region := range []Region{RegionJP, RegionCN, RegionTW, RegionEN, RegionKR} {
		if !costume.IsAvailable(region) {
			continue
		}
		regionSelected = region
		break
	}
	iconURL := costume.GetIconUrl(t.Context(), regionSelected)
	if iconURL == "" {
		t.Fatalf("Costume icon URL is empty for costume %s", "2444")
	}
	t.Logf("Costume icon URL for costume %s: %s", "2444", iconURL)
	_, err = costume.GetIconFile(t.Context(), regionSelected)
	if err != nil {
		t.Fatalf("Failed to fetch costume icon for costume %s: %v", "2444", err)
	}
	t.Logf("Successfully fetched costume icon for costume %s", "2444")
	costumeD, err := client.GetCostume(t.Context(), "2444")
	if err != nil {
		t.Fatalf("Failed to get costume: %v", err)
	}
	iconURLD := costumeD.GetIconUrl(t.Context(), regionSelected)
	if iconURLD == "" {
		t.Fatalf("Costume icon URL is empty for costume %s", "2444")
	}
	t.Logf("Costume icon URL for costume %s: %s", "2444", iconURLD)
	_, err = costumeD.GetIconFile(t.Context(), regionSelected)
	if err != nil {
		t.Fatalf("Failed to fetch costume icon for costume %s: %v", "2444", err)
	}
	t.Logf("Successfully fetched costume icon for costume %s", "2444")
}
