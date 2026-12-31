package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"image/png"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Due to the "Zero-Dependency" commitment, we will NOT provide a method to display the costume.
// We may create another package that do not have the "Zero-Dependency" commitment, and provide a method to display the costume in that package in the future.
// In this package, we will only provide metadata about the costume, such as the description, how to get it, and the publish time.

var (
	ErrCostumeNotFound = errors.New("costume not found")
)

type Costumes struct {
	api             *Api
	id              string
	etag            string
	CharacterId     int         `json:"characterId"`
	AssetBundleName string      `json:"assetBundleName"`
	Description     []string    `json:"description"`
	PublishedAt     []Timestamp `json:"publishedAt"`
}

type CostumesMap map[string]Costumes

type Costume struct {
	api             *Api
	id              string
	CharacterId     int         `json:"characterId"`
	AssetBundleName string      `json:"assetBundleName"`
	SdResourceName  string      `json:"sdResourceName"`
	Description     []string    `json:"description"`
	HowToGet        []string    `json:"howToGet"`
	PublishedAt     []Timestamp `json:"publishedAt"`
	Cards           []int       `json:"cards"`
}

// InitCostumes fetches the list of costumes from the Bestdori API and initializes the CostumesMap.
func (a *Api) InitCostumes(ctx context.Context) (*CostumesMap, error) {
	resp, err := a.do(ctx, http.MethodGet, costumesURL, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var costumes CostumesMap
	if err := json.UnmarshalRead(resp.Body, &costumes); err != nil {
		return nil, err
	}
	etag := resp.Header.Get("ETag")
	for id, costume := range costumes {
		costume.api = a
		costume.id = id
		costume.etag = etag
		costumes[id] = costume
	}
	return &costumes, nil
}

func (c *CostumesMap) UpdateCostumes(ctx context.Context) error {
	var a *Api
	var etag string
	for _, costume := range *c {
		a = costume.api
		if a == nil {
			continue
		}
		etag = costume.etag
		if etag == "" {
			continue
		}
		break
	}
	if a == nil {
		return errors.New("api is nil, cannot update costumes")
	}
	resp, err := a.do(ctx, http.MethodGet, costumesURL, etag, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	var costumes CostumesMap
	if err := json.UnmarshalRead(resp.Body, &costumes); err != nil {
		return err
	}
	newEtag := resp.Header.Get("ETag")
	for id, costume := range costumes {
		costume.api = a
		costume.id = id
		costume.etag = newEtag
		costumes[id] = costume
	}
	maps.Copy(*c, costumes)
	return nil
}

// GetCostume retrieves a specific costume by its ID from the CostumesMap.
//
// If the costume is not found, it returns an error.
func (c *CostumesMap) GetCostume(costumeId string) (*Costumes, error) {
	if costume, ok := (*c)[costumeId]; ok {
		return &costume, nil
	}
	return nil, ErrCostumeNotFound
}

// GetCostume retrieves a specific costume by its ID from the Bestdori API.
//
// If the costume is not found, it returns an error.
//
// This method returns the full costume data, including the related cards and how to get it.
func (a *Api) GetCostume(ctx context.Context, costumeId string) (*Costume, error) {
	url := "https://bestdori.com/api/costumes/" + costumeId + ".json"
	resp, err := a.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var costume Costume
	if err := json.UnmarshalRead(resp.Body, &costume); err != nil {
		return nil, err
	}
	costume.api = a
	costume.id = costumeId
	return &costume, nil
}

// GetDescription returns the description of the costume for the specified region.
func (c *Costumes) GetDescription(region Region) string {
	return c.Description[region.Idx()]
}

// GetDescription returns the description of the costume for the specified region.
func (c *Costume) GetDescription(region Region) string {
	return c.Description[region.Idx()]
}

// GetPublishTime returns the publish time of the costume for the specified region.
func (c *Costumes) GetPublisheTime(region Region) time.Time {
	return c.PublishedAt[region.Idx()].Time
}

// GetPublishTime returns the publish time of the costume for the specified region.
func (c *Costume) GetPublishTime(region Region) time.Time {
	return c.PublishedAt[region.Idx()].Time
}

// IsAvailable checks if the costume is available for the specified region.
func (c *Costumes) IsAvailable(region Region) bool {
	return !c.GetPublisheTime(region).IsZero()
}

// IsAvailable checks if the costume is available for the specified region.
func (c *Costume) IsAvailable(region Region) bool {
	return !c.GetPublishTime(region).IsZero()
}

// GetHowToGet returns the "how to get" information of the costume for the specified region.
func (c *Costume) GetHowToGet(region Region) string {
	return c.HowToGet[region.Idx()]
}

// GetCards returns the list of card IDs associated with the costume.
func (c *Costume) GetCards() []int {
	return c.Cards
}

// URL: https://bestdori.com/assets/${region}/live2d/chara/${assetBundleName}_rip/buildData.asset

// buildData is the structure of the buildData.asset file for a costume. It contains information about the model, textures, physics, motions, and expressions of the costume.
//
// We can not make sure that every buildData.asset file has the same structure, nor that every file is in JSON format. But we have tested multiple times using TestCostumeBuildData, and the structure is consistent for all costumes we have tested. Therefore, we will use this structure to parse the buildData.asset file for a costume.
type buildData struct {
	Base struct {
		M_GameObject struct {
			M_FileID int    `json:"m_FileID"`
			M_PathID string `json:"m_PathID"`
		} `json:"m_GameObject"`
		M_Enabled int `json:"m_Enabled"`
		M_Script  struct {
			M_FileID int    `json:"m_FileID"`
			M_PathID string `json:"m_PathID"`
		} `json:"m_Script"`
		M_Name string `json:"m_Name"`
		Model  struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"model"`
		Physics struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"physics"`
		Textures []struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"textures"`
		Transitions struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"transitions"`
		Motions []struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"motions"`
		Expressions []struct {
			BundleName string `json:"bundleName"`
			FileName   string `json:"fileName"`
		} `json:"expressions"`
		PraramGeneralA struct {
			Enabled  int     `json:"enabled"`
			Type     int     `json:"type"`
			Duration float64 `json:"duration"`
		} `json:"praramGeneralA"`
		ParamLoop struct {
			Enabled  int     `json:"enabled"`
			Type     int     `json:"type"`
			Duration float64 `json:"duration"`
		} `json:"paramLoop"`
	} `json:"Base"`
}

// model is the structure of the model.json file for a costume. It contains information about the model, textures, physics, motions, and expressions of the costume.
type model struct {
	Type     string   `json:"type"`
	Name     string   `json:"name"`
	Model    string   `json:"model,omitempty"`
	Textures []string `json:"textures,omitempty"`
	Physics  string   `json:"physics,omitempty"`
	Pose     string   `json:"pose,omitempty"`
	Layout   struct {
		CenterX float64 `json:"center_X"`
		Y       float64 `json:"y"`
		Width   float64 `json:"width"`
	} `json:"layout,omitzero"`
	HitAreas []struct {
		Name string `json:"name"`
		Id   string `json:"id"`
	} `json:"hit_areas,omitzero"`
	Expressions []struct {
		Name string `json:"name"`
		File string `json:"file"`
	} `json:"expressions,omitzero"`
	Motions map[string][]struct {
		File    string `json:"file"`
		FadeIn  int    `json:"fade_in,omitempty"`
		FadeOut int    `json:"fade_out,omitempty"`
		Sound   string `json:"sound,omitempty"`
	} `json:"motions,omitzero"`
}

/*
A typical Cubism 2 model structure for a costume is as follows:
models/
	model.json
	model.moc
	model.physics.json
	model.pose.json
	model.1024/
		texture_00.png
		...
	motions/
		model_idle01.mtn
		...
	expressions/
		sad01.exp.json
		...
*/

// We will pack those files into a zip file, with no compression.
// A new library will be created to solve the leftover problems.

// fetchCostumeData downloads a costume's assets and builds the zip archive in memory.
func fetchCostumeData(ctx context.Context, api *Api, assetBundleName, name string, region Region) (io.Writer, error) {
	var buildData buildData
	url := "https://bestdori.com/assets/" + region.String() + "/live2d/chara/" + assetBundleName + "_rip/buildData.asset"
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch build data: " + resp.Status)
	}
	if err := json.UnmarshalRead(resp.Body, &buildData); err != nil {
		return nil, err
	}

	var tarData bytes.Buffer
	// tw := tar.NewWriter(&tarData)
	zw := zip.NewWriter(&tarData)

	// There is no model.json file available for costumes, so build one from buildData.asset.
	var modelData model
	modelData.Type = "Live2D Model Setting"
	modelData.Name = name

	//
	// Model Section
	//
	mocName := strings.TrimSuffix(buildData.Base.Model.FileName, ".bytes")
	mocUrl := "https://bestdori.com/assets/" + region.String() + "/" + buildData.Base.Model.BundleName + "_rip/" + mocName
	mocData, err := fetchCostumeFiles(ctx, api, mocUrl)
	if err != nil {
		return nil, err
	}
	//if err := writeDataToTar(tw, mocData, filepath.Base(mocName)); err != nil {
	//	return nil, err
	//}
	if err := writeDataToZip(zw, mocData, filepath.Base(mocName), zip.Deflate); err != nil {
		return nil, err
	}
	modelData.Model = filepath.Base(mocName)
	internalName := strings.TrimSuffix(buildData.Base.Model.FileName, ".moc.bytes")

	//
	// Texture Section
	//
	for _, texture := range buildData.Base.Textures {
		filename := texture.FileName
		// 抽象buildData.asset导致的抽象判定
		// 有概率出现texture.FileName不带.png后缀的情况，导致无法正确下载纹理文件
		if !strings.HasSuffix(filename, ".png") {
			filename += ".png"
		}
		urlTexture := "https://bestdori.com/assets/" + region.String() + "/" + texture.BundleName + "_rip/" + filename
		textureData, err := fetchCostumeFiles(ctx, api, urlTexture)
		if err != nil {
			return nil, err
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(textureData))
		if err != nil {
			return nil, fmt.Errorf("failed to decode texture PNG: %v, with url: %s", err, urlTexture)
		}
		texturePath := filepath.ToSlash(filepath.Join(internalName+"."+strconv.Itoa(cfg.Width), filepath.Base(filename)))
		//if err := writeDataToTar(tw, textureData, texturePath); err != nil {
		if err := writeDataToZip(zw, textureData, texturePath, zip.Store); err != nil {
			return nil, err
		}
		modelData.Textures = append(modelData.Textures, texturePath)
	}

	//
	// Physics Section
	//
	physicsName := strings.TrimSuffix(buildData.Base.Physics.FileName, ".bytes")
	urlPhysics := "https://bestdori.com/assets/" + region.String() + "/" + buildData.Base.Physics.BundleName + "_rip/" + physicsName
	physicsData, err := fetchCostumeFiles(ctx, api, urlPhysics)
	if err != nil {
		return nil, err
	}
	//if err := writeDataToTar(tw, physicsData, filepath.Base(physicsName)); err != nil {
	if err := writeDataToZip(zw, physicsData, filepath.Base(physicsName), zip.Deflate); err != nil {
		return nil, err
	}
	modelData.Physics = filepath.Base(physicsName)

	//
	// Expressions Section
	//
	for _, expression := range buildData.Base.Expressions {
		expressionName := strings.TrimSuffix(expression.FileName, ".bytes")
		urlExpression := "https://bestdori.com/assets/" + region.String() + "/" + expression.BundleName + "_rip/" + expressionName
		expressionData, err := fetchCostumeFiles(ctx, api, urlExpression)

		if err != nil {
			return nil, err
		}
		expressionPath := "expressions/" + filepath.Base(expressionName)
		//if err := writeDataToTar(tw, expressionData, expressionPath); err != nil {
		if err := writeDataToZip(zw, expressionData, expressionPath, zip.Deflate); err != nil {
			return nil, err
		}
		modelData.Expressions = append(modelData.Expressions, struct {
			Name string `json:"name"`
			File string `json:"file"`
		}{
			Name: strings.TrimSuffix(expression.FileName, ".exp.json"),
			File: expressionPath,
		})
	}

	//
	// Motion Section
	//
	modelData.Motions = make(map[string][]struct {
		File    string `json:"file"`
		FadeIn  int    `json:"fade_in,omitempty"`
		FadeOut int    `json:"fade_out,omitempty"`
		Sound   string `json:"sound,omitempty"`
	})
	for _, motion := range buildData.Base.Motions {
		motionFileName := strings.TrimSuffix(motion.FileName, ".bytes")
		urlMotion := "https://bestdori.com/assets/" + region.String() + "/" + motion.BundleName + "_rip/" + motionFileName
		motionData, err := fetchCostumeFiles(ctx, api, urlMotion)
		if err != nil {
			return nil, err
		}
		motionPath := "motions/" + filepath.Base(motionFileName)
		//if err := writeDataToTar(tw, motionData, motionPath); err != nil {
		if err := writeDataToZip(zw, motionData, motionPath, zip.Deflate); err != nil {
			return nil, err
		}
		motionName := strings.TrimSuffix(motion.FileName, ".mtn.bytes")
		modelData.Motions[motionName] = append(modelData.Motions[motionName], struct {
			File    string `json:"file"`
			FadeIn  int    `json:"fade_in,omitempty"`
			FadeOut int    `json:"fade_out,omitempty"`
			Sound   string `json:"sound,omitempty"`
		}{
			File: motionPath,
		})
	}

	modelJsonData, err := json.Marshal(modelData, json.OmitZeroStructFields(true))
	if err != nil {
		return nil, err
	}
	//if err := writeDataToTar(tw, modelJsonData, "model.json"); err != nil {
	if err := writeDataToZip(zw, modelJsonData, "model.json", zip.Deflate); err != nil {
		return nil, err
	}
	// Close the zip writer to flush the data to the buffer.
	// The err here has to be checked, because if the zip writer is not closed properly, the zip archive will be corrupted and cannot be extracted.
	//if err := tw.Close(); err != nil {
	if err := zw.Close(); err != nil {
		return nil, err
	}

	return &tarData, nil
}

func fetchCostumeFiles(ctx context.Context, api *Api, url string) ([]byte, error) {
	resp, err := api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch costume files: " + resp.Status)
	}
	return io.ReadAll(resp.Body)
}

/*
func writeDataToTar(tw *tar.Writer, data []byte, nameInTar string) error {
	header := &tar.Header{
		Name:     filepath.ToSlash(nameInTar),
		Mode:     0644,
		Size:     int64(len(data)),
		Typeflag: tar.TypeReg,
		ModTime:  time.Now(),
	}
	if err := tw.WriteHeader(header); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}
*/

func writeDataToZip(zipWriter *zip.Writer, data []byte, nameInZip string, compress uint16) error {
	header := &zip.FileHeader{
		Name:     filepath.ToSlash(nameInZip),
		Method:   compress,
		Modified: time.Now(),
	}
	f, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}

// FetchCostumeData downloads a costume's assets and returns them as Cubism 2 model files in a zip archive in memory.
//
// The returned zip archive contains the following files:
//
// - model.json: The model settings file.
// - ${assetBundleName}.moc: The model data file.
// - ${assetBundleName}.physics.json: The physics settings file.
// - expressions/*.exp.json: The expression settings files.
// - motions/*.mtn: The motion files.
// - ${assetBundleName}.<width>/texture_*.png: The texture files, where <width> is the width of the texture(almost always 1024).
func (c *Costume) FetchCostumeData(ctx context.Context, region Region) (io.Writer, error) {
	name := c.GetDescription(region)
	return fetchCostumeData(ctx, c.api, c.AssetBundleName, name, region)
}

// FetchCostumeData downloads a costume's assets and returns them as Cubism 2 model files in a zip archive in memory.
//
// The returned zip archive contains the following files:
//
// - model.json: The model settings file.
// - ${assetBundleName}.moc: The model data file.
// - ${assetBundleName}.physics.json: The physics settings file.
// - expressions/*.exp.json: The expression settings files.
// - motions/*.mtn: The motion files.
// - ${assetBundleName}.<width>/texture_*.png: The texture files, where <width> is the width of the texture(almost always 1024).
func (c *Costumes) FetchCostumeData(ctx context.Context, region Region) (io.Writer, error) {
	name := c.GetDescription(region)
	return fetchCostumeData(ctx, c.api, c.AssetBundleName, name, region)
}

// GetIconUrl returns the URL of the costume's icon for the specified region.
//
// If the icon does not exist, it returns an empty string.
func (c *Costumes) GetIconUrl(ctx context.Context, region Region) string {
	id, _ := strconv.Atoi(c.id)
	url := fmt.Sprintf("https://bestdori.com/assets/%s/thumb/costume/group%s_rip/%s.png", region.String(), fmt.Sprintf("%02d", id/50), c.AssetBundleName)
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetIconUrl returns the URL of the costume's icon for the specified region.
//
// If the icon does not exist, it returns an empty string.
func (c *Costume) GetIconUrl(ctx context.Context, region Region) string {
	id, _ := strconv.Atoi(c.id)
	url := fmt.Sprintf("https://bestdori.com/assets/%s/thumb/costume/group%s_rip/%s.png", region.String(), fmt.Sprintf("%02d", id/50), c.AssetBundleName)
	if !isValidPNG(ctx, c.api, url) {
		return ""
	}
	return url
}

// GetIconFile returns the icon file for the specified region.
//
// If the icon does not exist, it returns an error.
func (c *Costume) GetIconFile(ctx context.Context, region Region) ([]byte, error) {
	url := c.GetIconUrl(ctx, region)
	if url == "" {
		return nil, errors.New("icon URL is empty, the costume may not have an icon for this region")
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch icon: " + resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// GetIconFile returns the icon file for the specified region.
//
// If the icon does not exist, it returns an error.
func (c *Costumes) GetIconFile(ctx context.Context, region Region) ([]byte, error) {
	url := c.GetIconUrl(ctx, region)
	if url == "" {
		return nil, errors.New("icon URL is empty, the costume may not have an icon for this region")
	}
	resp, err := c.api.do(ctx, http.MethodGet, url, "", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch icon: " + resp.Status)
	}
	return io.ReadAll(resp.Body)
}
