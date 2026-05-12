package image

// Slug identifies an image endpoint by its URL path component.
//
// For sync endpoints the request URL is /v3/{slug}; for async endpoints
// it is /v3/async/{slug}. The IsAsync method declares the dispatch mode.
type Slug string

// Documented image endpoint slugs (URL path components), grouped by
// product family. Use Service.Sync or Service.Async to invoke any of
// these by slug.
const (
	// ----- Sync (POST /v3/{slug}) -----

	SlugFlux1KontextDev Slug = "flux-1-kontext-dev"
	SlugFlux1KontextPro Slug = "flux-1-kontext-pro"
	SlugFlux1KontextMax Slug = "flux-1-kontext-max"

	SlugSeedream30Txt2Img Slug = "seedream-3-0-txt2img"
	SlugSeedream40        Slug = "seedream-4.0"
	SlugSeedream45        Slug = "seedream-4.5"
	SlugSeedream50Lite    Slug = "seedream-5.0-lite"

	SlugQwenImageTxt2Img Slug = "qwen-image-txt2img"
	SlugQwenImageEdit    Slug = "qwen-image-edit"

	// GPT image endpoints (OpenAI-style "generations" / "edits").
	SlugGPTImageGenerations Slug = "generations"
	SlugGPTImageEdits       Slug = "edits"
	SlugGPTImage2Txt2Img    Slug = "gpt-image-2-text-to-image"
	SlugGPTImage2Edit       Slug = "gpt-image-2-edit"

	SlugGemini25FlashImageT2I  Slug = "gemini-2.5-flash-image-text-to-image"
	SlugGemini25FlashImageEdit Slug = "gemini-2.5-flash-image-edit"
	SlugGemini3ProImageT2I     Slug = "gemini-3-pro-image-text-to-image"
	SlugGemini3ProImageEdit    Slug = "gemini-3-pro-image-edit"
	SlugGemini31FlashImageT2I  Slug = "gemini-3.1-flash-image-text-to-image"
	SlugGemini31FlashImageEdit Slug = "gemini-3.1-flash-image-edit"

	SlugNanoBanana2T2I        Slug = "nano-banana-2-t2i"
	SlugNanoBanana2I2I        Slug = "nano-banana-2-i2i"
	SlugNanoBananaLightT2I    Slug = "nano-banana-light-t2i"
	SlugNanoBananaLightI2I    Slug = "nano-banana-light-i2i"
	SlugNanoBananaProLightT2I Slug = "nano-banana-pro-light-t2i"
	SlugNanoBananaProLightI2I Slug = "nano-banana-pro-light-i2i"

	SlugHunyuanImage3 Slug = "hunyuan-image-3"

	SlugFlux2Dev  Slug = "flux-2-dev"
	SlugFlux2Flex Slug = "flux-2-flex"
	SlugFlux2Pro  Slug = "flux-2-pro"

	SlugImageEraser           Slug = "image-eraser"
	SlugImageUpscaler         Slug = "image-upscaler"
	SlugImageRemoveBackground Slug = "image-remove-background"

	SlugZImageTurbo     Slug = "z-image-turbo"
	SlugZImageTurboLoRA Slug = "z-image-turbo-lora"

	SlugGLMImage Slug = "glm-image"

	SlugGrokImagineImageEdit Slug = "grok-imagine-image-edit"
	SlugGrokImagineImageT2I  Slug = "grok-imagine-image-t2i"

	// ----- Async (POST /v3/async/{slug}) -----

	SlugMidjourneyText2Image Slug = "mj-txt2img"
	SlugMidjourneyVariation  Slug = "mj-variation"
	SlugMidjourneyUpscale    Slug = "mj-upscale"
	SlugMidjourneyReroll     Slug = "mj-reroll"
	SlugMidjourneyOutpaint   Slug = "mj-outpaint"
	SlugMidjourneyInpaint    Slug = "mj-inpaint"
	SlugMidjourneyRemix      Slug = "mj-remix"
	SlugMidjourneyRemoveBg   Slug = "mj-remove-background"
)

// asyncSlugs lists the slugs that are dispatched as async tasks.
// Membership is consulted by Service.Auto to pick the right endpoint.
var asyncSlugs = map[Slug]bool{
	SlugMidjourneyText2Image: true,
	SlugMidjourneyVariation:  true,
	SlugMidjourneyUpscale:    true,
	SlugMidjourneyReroll:     true,
	SlugMidjourneyOutpaint:   true,
	SlugMidjourneyInpaint:    true,
	SlugMidjourneyRemix:      true,
	SlugMidjourneyRemoveBg:   true,
}

// IsAsync reports whether the slug is dispatched via /v3/async/{slug}.
// Slugs not registered here default to the sync path.
func (s Slug) IsAsync() bool { return asyncSlugs[s] }

// Path returns the absolute URL path for the slug.
func (s Slug) Path() string {
	if s.IsAsync() {
		return "/v3/async/" + string(s)
	}
	return "/v3/" + string(s)
}
