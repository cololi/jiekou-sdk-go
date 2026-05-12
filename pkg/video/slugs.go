package video

// Slug identifies a per-model async video endpoint.
type Slug string

// Path returns the absolute URL path for the slug.
func (s Slug) Path() string { return "/v3/async/" + string(s) }

// Documented video endpoint slugs.
const (
	// Hunyuan
	SlugHunyuanVideoFast Slug = "hunyuan-video-fast"

	// Wan / Wan 2.x / Wanxiang 2.7
	SlugWan21T2V        Slug = "wan-t2v"
	SlugWan21I2V        Slug = "wan-i2v"
	SlugWan22T2V        Slug = "wan-2.2-t2v"
	SlugWan22I2V        Slug = "wan-2.2-i2v"
	SlugWan25PreviewT2V Slug = "wan-2.5-t2v-preview"
	SlugWan25PreviewI2V Slug = "wan-2.5-i2v-preview"
	SlugWan26T2V        Slug = "wan2.6-t2v"
	SlugWan26I2V        Slug = "wan2.6-i2v"
	SlugWan26V2V        Slug = "wan2.6-v2v"
	SlugWan27T2V        Slug = "wan2.7-t2v"
	SlugWan27I2V        Slug = "wan2.7-i2v"
	SlugWan27R2V        Slug = "wan2.7-r2v"
	SlugWan27VideoEdit  Slug = "wan2.7-videoedit"

	// Kling
	SlugKlingV16T2V           Slug = "kling-v1.6-t2v"
	SlugKlingV16I2V           Slug = "kling-v1.6-i2v"
	SlugKlingV21T2VMaster     Slug = "kling-v2.1-t2v-master"
	SlugKlingV21I2V           Slug = "kling-v2.1-i2v"
	SlugKlingV21I2VMaster     Slug = "kling-v2.1-i2v-master"
	SlugKlingV25TurboT2V      Slug = "kling-2.5-turbo-t2v"
	SlugKlingV25TurboI2V      Slug = "kling-2.5-turbo-i2v"
	SlugKlingV26ProT2V        Slug = "kling-v2.6-pro-t2v"
	SlugKlingV26ProI2V        Slug = "kling-v2.6-pro-i2v"
	SlugKlingV26ProMotion     Slug = "kling-v2.6-pro-motion-control"
	SlugKlingO1T2V            Slug = "kling-o1-t2v"
	SlugKlingO1I2V            Slug = "kling-o1-i2v"
	SlugKlingO1Ref2V          Slug = "kling-o1-ref2v"
	SlugKlingO1VideoEdit      Slug = "kling-o1-video-edit"
	SlugKlingV30StdT2V        Slug = "kling-v3.0-std-t2v"
	SlugKlingV30StdI2V        Slug = "kling-v3.0-std-i2v"
	SlugKlingV30ProT2V        Slug = "kling-v3.0-pro-t2v"
	SlugKlingV30ProI2V        Slug = "kling-v3.0-pro-i2v"
	SlugKlingV304kT2V         Slug = "kling-v3.0-4k-t2v"
	SlugKlingV304kI2V         Slug = "kling-v3.0-4k-i2v"
	SlugKlingV30MotionControl Slug = "kling-v3.0-motion-control"

	// MiniMax (video & Hailuo)
	SlugMinimaxVideo01         Slug = "minimax-video-01"
	SlugMinimaxHailuo02        Slug = "minimax-hailuo-02"
	SlugMinimaxHailuo23T2V     Slug = "minimax-hailuo-2.3-t2v"
	SlugMinimaxHailuo23I2V     Slug = "minimax-hailuo-2.3-i2v"
	SlugMinimaxHailuo23FastI2V Slug = "minimax-hailuo-2.3-fast-i2v"

	// Vidu Q1, 2.0, Q2, Q2 Pro, Q3 Pro, Q3 Turbo
	SlugViduQ1Text2Video          Slug = "vidu-q1-text2video"
	SlugViduQ1Img2Video           Slug = "vidu-q1-img2video"
	SlugViduQ1StartEnd2Video      Slug = "vidu-q1-startend2video"
	SlugViduQ1Reference2Video     Slug = "vidu-q1-reference2video"
	SlugVidu20Img2Video           Slug = "vidu-2.0-img2video"
	SlugVidu20StartEnd2Video      Slug = "vidu-2.0-startend2video"
	SlugVidu20Reference2Video     Slug = "vidu-2.0-reference2video"
	SlugViduQ2Text2Video          Slug = "vidu-q2-text2video"
	SlugViduQ2Reference2Video     Slug = "vidu-q2-reference2video"
	SlugViduQ2Template2Video      Slug = "vidu-q2-template2video"
	SlugViduQ2TurboImg2Video      Slug = "vidu-q2-turbo-img2video"
	SlugViduQ2TurboMultiframe     Slug = "vidu-q2-turbo-multiframe"
	SlugViduQ2TurboStartEnd2Video Slug = "vidu-q2-turbo-startend2video"
	SlugViduQ2ProImg2Video        Slug = "vidu-q2-pro-img2video"
	SlugViduQ2ProMultiframe       Slug = "vidu-q2-pro-multiframe"
	SlugViduQ2ProStartEnd2Video   Slug = "vidu-q2-pro-startend2video"
	SlugViduQ2ProFastImg2Video    Slug = "vidu-q2-pro-fast-img2video"
	SlugViduQ2ProFastStartEnd2V   Slug = "vidu-q2-pro-fast-startend2video"
	SlugViduQ2ProFastReference2V  Slug = "viduq2-pro-fast"
	SlugViduQ3ProT2V              Slug = "vidu-q3-pro-t2v"
	SlugViduQ3ProI2V              Slug = "vidu-q3-pro-i2v"
	SlugViduQ3ProF2V              Slug = "vidu-q3-pro-f2v"
	SlugViduQ3TurboT2V            Slug = "vidu-q3-turbo-t2v"
	SlugViduQ3TurboI2V            Slug = "vidu-q3-turbo-i2v"
	SlugViduQ3TurboF2V            Slug = "vidu-q3-turbo-f2v"

	// PixVerse
	SlugPixverseV45T2V       Slug = "pixverse-v4.5-t2v"
	SlugPixverseV45I2V       Slug = "pixverse-v4.5-i2v"
	SlugPixverseV6T2V        Slug = "pixverse-v6-t2v"
	SlugPixverseV6I2V        Slug = "pixverse-v6-i2v"
	SlugPixverseV6Extend     Slug = "pixverse-v6-extend"
	SlugPixverseV6Transition Slug = "pixverse-v6-transition"
	SlugPixverseC1T2V        Slug = "pixverse-c1-text-to-video"
	SlugPixverseC1I2V        Slug = "pixverse-c1-image-to-video"
	SlugPixverseC1Ref2V      Slug = "pixverse-pixverse-c1-reference-to-video"
	SlugPixverseC1Transition Slug = "pixverse-pixverse-c1-transition"

	// Seedance V1 / 1.5 Pro / 2.0
	SlugSeedanceV1LiteT2V Slug = "seedance-v1-lite-t2v"
	SlugSeedanceV1LiteI2V Slug = "seedance-v1-lite-i2v"
	SlugSeedanceV1ProT2V  Slug = "seedance-v1-pro-t2v"
	SlugSeedanceV1ProI2V  Slug = "seedance-v1-pro-i2v"
	SlugSeedanceV15ProT2V Slug = "seedance-v1.5-pro-t2v"
	SlugSeedanceV15ProI2V Slug = "seedance-v1.5-pro-i2v"
	SlugSeedance20        Slug = "seedance-2.0"

	// OpenAI Sora 2
	SlugSora2Text2Video   Slug = "sora-2-text2video"
	SlugSora2Img2Video    Slug = "sora-2-img2video"
	SlugSora2VideoReverse Slug = "sora-2-video-reverse"
	SlugSora2RemixReverse Slug = "sora-2-remix-reverse"

	// Google Veo
	SlugVeo30Text2Video         Slug = "veo-3.0-generate-001-text2video"
	SlugVeo30PreviewText2Video  Slug = "veo-3.0-generate-preview-text2video"
	SlugVeo30PreviewImg2Video   Slug = "veo-3.0-generate-preview-img2video"
	SlugVeo31Text2Video         Slug = "veo-3.1-generate-text2video"
	SlugVeo31Img2Video          Slug = "veo-3.1-generate-img2video"
	SlugVeo31FastText2Video     Slug = "veo-3.1-fast-generate-text2video"
	SlugVeo31FastImg2Video      Slug = "veo-3.1-fast-generate-img2video"
	SlugVeo31Reverse            Slug = "veo-3.1-reverse"
	SlugVeo31FirstLastFrame     Slug = "veo-3.1-generate-firstlastframe"
	SlugVeo31FastFirstLastFrame Slug = "veo-3.1-fast-generate-firstlastframe"
	SlugVeo31Reference          Slug = "veo-3.1-generate-reference"
	SlugVeo31FastReference      Slug = "veo-3.1-fast-generate-reference"
	SlugVeo31Extend             Slug = "veo-3.1-generate-extend"
	SlugVeo31FastExtend         Slug = "veo-3.1-fast-generate-extend"
	SlugVeo31LiteT2V            Slug = "veo-3.1-lite-t2v"
	SlugVeo31LiteI2V            Slug = "veo-3.1-lite-i2v"
	SlugVeo31LiteExtend         Slug = "veo-3.1-lite-extend"
	SlugVeo31LiteFirstLastFrame Slug = "veo-3.1-lite-firstlastframe"

	// Grok Imagine Video
	SlugGrokImagineVideoT2V  Slug = "grok-imagine-video-t2v"
	SlugGrokImagineVideoI2V  Slug = "grok-imagine-video-i2v"
	SlugGrokImagineVideoEdit Slug = "grok-imagine-video-edit"

	// Heygen
	SlugHeygenVideoTranslate Slug = "heygen-video-translate"
)
